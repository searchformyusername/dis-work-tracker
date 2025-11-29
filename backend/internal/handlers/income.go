package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"dis-work-tracker/internal/database"
	"dis-work-tracker/internal/middleware"
	"dis-work-tracker/internal/models"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type AddIncomeRequest struct {
	Money   float64 `json:"money"`
	Comment string  `json:"comment"`
	URL     string  `json:"url"`
}

type IncomeListResponse struct {
	Incomes        []models.IncomeResponse `json:"incomes"`
	MonthlySummary []models.MonthlySummary `json:"monthlySummary"`
	YearlySummary  models.YearlySummary    `json:"yearlySummary"`
	Years          []int                   `json:"years"`
	CurrentYear    int                     `json:"currentYear"`
}

func AddIncome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	claims := middleware.GetUserFromContext(r)
	if claims == nil {
		http.Error(w, `{"error": "Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var req AddIncomeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Money <= 0 {
		http.Error(w, `{"error": "Money must be greater than 0"}`, http.StatusBadRequest)
		return
	}

	userID, err := bson.ObjectIDFromHex(claims.UserID)
	if err != nil {
		http.Error(w, `{"error": "Invalid user ID"}`, http.StatusBadRequest)
		return
	}

	income := models.Income{
		UserID:    userID,
		Money:     req.Money,
		Comment:   req.Comment,
		URL:       req.URL,
		Received:  false,
		CreatedAt: time.Now(),
	}

	collection := database.GetCollection("incomes")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := collection.InsertOne(ctx, income)
	if err != nil {
		http.Error(w, `{"error": "Failed to add income"}`, http.StatusInternalServerError)
		return
	}

	income.ID = result.InsertedID.(bson.ObjectID)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(income.ToResponse())
}

func GetIncomes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	claims := middleware.GetUserFromContext(r)
	if claims == nil {
		http.Error(w, `{"error": "Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	userID, err := bson.ObjectIDFromHex(claims.UserID)
	if err != nil {
		http.Error(w, `{"error": "Invalid user ID"}`, http.StatusBadRequest)
		return
	}

	yearStr := r.URL.Query().Get("year")
	year := time.Now().Year()
	if yearStr != "" {
		parsedYear, err := strconv.Atoi(yearStr)
		if err == nil {
			year = parsedYear
		}
	}

	collection := database.GetCollection("incomes")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	startOfYear := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	endOfYear := time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)

	filter := bson.M{
		"userId": userID,
		"createdAt": bson.M{
			"$gte": startOfYear,
			"$lt":  endOfYear,
		},
	}

	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}})
	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch incomes"}`, http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var incomes []models.Income
	if err := cursor.All(ctx, &incomes); err != nil {
		http.Error(w, `{"error": "Failed to decode incomes"}`, http.StatusInternalServerError)
		return
	}

	incomeResponses := make([]models.IncomeResponse, len(incomes))
	for i, income := range incomes {
		incomeResponses[i] = income.ToResponse()
	}

	monthlySummary := calculateMonthlySummary(incomes, year)
	yearlySummary := calculateYearlySummary(incomes, year)
	years, err := getAvailableYears(ctx, userID)
	if err != nil {
		years = []int{year}
	}

	response := IncomeListResponse{
		Incomes:        incomeResponses,
		MonthlySummary: monthlySummary,
		YearlySummary:  yearlySummary,
		Years:          years,
		CurrentYear:    year,
	}

	json.NewEncoder(w).Encode(response)
}

func calculateMonthlySummary(incomes []models.Income, year int) []models.MonthlySummary {
	monthlyTotals := make(map[int]float64)

	for _, income := range incomes {
		month := int(income.CreatedAt.Month())
		monthlyTotals[month] += income.Money
	}

	var summary []models.MonthlySummary
	for month := 1; month <= 12; month++ {
		summary = append(summary, models.MonthlySummary{
			Month:       month,
			Year:        year,
			TotalIncome: monthlyTotals[month],
		})
	}

	return summary
}

func calculateYearlySummary(incomes []models.Income, year int) models.YearlySummary {
	var total float64
	for _, income := range incomes {
		total += income.Money
	}

	return models.YearlySummary{
		Year:        year,
		TotalIncome: total,
	}
}

func getAvailableYears(ctx context.Context, userID bson.ObjectID) ([]int, error) {
	collection := database.GetCollection("incomes")

	pipeline := bson.A{
		bson.M{"$match": bson.M{"userId": userID}},
		bson.M{"$group": bson.M{
			"_id": bson.M{"$year": "$createdAt"},
		}},
		bson.M{"$sort": bson.M{"_id": -1}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []struct {
		ID int `bson:"_id"`
	}
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	years := make([]int, len(results))
	for i, r := range results {
		years[i] = r.ID
	}

	if len(years) == 0 {
		years = []int{time.Now().Year()}
	}

	return years, nil
}
