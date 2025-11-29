package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"dis-work-tracker/internal/database"
	"dis-work-tracker/internal/models"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserWithStats struct {
	models.UserResponse
	TotalIncome     float64 `json:"totalIncome"`
	TwentyFivePct   float64 `json:"twentyFivePct"`
	PendingPayment  float64 `json:"pendingPayment"`
	ReceivedPayment float64 `json:"receivedPayment"`
}

type UserIncomeResponse struct {
	User           models.UserResponse     `json:"user"`
	Incomes        []models.IncomeResponse `json:"incomes"`
	TotalIncome    float64                 `json:"totalIncome"`
	TwentyFivePct  float64                 `json:"twentyFivePct"`
	PendingPayment float64                 `json:"pendingPayment"`
	PaymentTaken   float64                 `json:"paymentTaken"`
}

type MonthlyChartData struct {
	Month     int                `json:"month"`
	Year      int                `json:"year"`
	MonthName string             `json:"monthName"`
	UserData  []UserMonthlyData  `json:"userData"`
	Total     float64            `json:"total"`
}

type UserMonthlyData struct {
	UserID        string  `json:"userId"`
	UserName      string  `json:"userName"`
	TwentyFivePct float64 `json:"twentyFivePct"`
}

func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	collection := database.GetCollection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"role": "user"}
	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch users"}`, http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var users []models.User
	if err := cursor.All(ctx, &users); err != nil {
		http.Error(w, `{"error": "Failed to decode users"}`, http.StatusInternalServerError)
		return
	}

	var usersWithStats []UserWithStats
	incomeCollection := database.GetCollection("incomes")

	for _, user := range users {
		incomeCursor, err := incomeCollection.Find(ctx, bson.M{"userId": user.ID})
		if err != nil {
			continue
		}

		var incomes []models.Income
		if err := incomeCursor.All(ctx, &incomes); err != nil {
			incomeCursor.Close(ctx)
			continue
		}
		incomeCursor.Close(ctx)

		var totalIncome, pendingPayment, receivedPayment float64
		for _, income := range incomes {
			totalIncome += income.Money
			twentyFive := income.Money * 0.25
			if income.Received {
				receivedPayment += twentyFive
			} else {
				pendingPayment += twentyFive
			}
		}

		usersWithStats = append(usersWithStats, UserWithStats{
			UserResponse:    user.ToResponse(),
			TotalIncome:     totalIncome,
			TwentyFivePct:   totalIncome * 0.25,
			PendingPayment:  pendingPayment,
			ReceivedPayment: receivedPayment,
		})
	}

	json.NewEncoder(w).Encode(usersWithStats)
}

func GetUserIncome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	userIDStr := vars["id"]

	userID, err := bson.ObjectIDFromHex(userIDStr)
	if err != nil {
		http.Error(w, `{"error": "Invalid user ID"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userCollection := database.GetCollection("users")
	var user models.User
	err = userCollection.FindOne(ctx, bson.M{"_id": userID}).Decode(&user)
	if err != nil {
		http.Error(w, `{"error": "User not found"}`, http.StatusNotFound)
		return
	}

	incomeCollection := database.GetCollection("incomes")
	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}})
	cursor, err := incomeCollection.Find(ctx, bson.M{"userId": userID}, opts)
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
	var totalIncome, pendingPayment, paymentTaken float64

	for i, income := range incomes {
		incomeResponses[i] = income.ToResponse()
		totalIncome += income.Money
		twentyFive := income.Money * 0.25
		if income.Received {
			paymentTaken += twentyFive
		} else {
			pendingPayment += twentyFive
		}
	}

	response := UserIncomeResponse{
		User:           user.ToResponse(),
		Incomes:        incomeResponses,
		TotalIncome:    totalIncome,
		TwentyFivePct:  totalIncome * 0.25,
		PendingPayment: pendingPayment,
		PaymentTaken:   paymentTaken,
	}

	json.NewEncoder(w).Encode(response)
}

func ToggleReceived(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	incomeIDStr := vars["id"]

	incomeID, err := bson.ObjectIDFromHex(incomeIDStr)
	if err != nil {
		http.Error(w, `{"error": "Invalid income ID"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := database.GetCollection("incomes")

	var income models.Income
	err = collection.FindOne(ctx, bson.M{"_id": incomeID}).Decode(&income)
	if err != nil {
		http.Error(w, `{"error": "Income not found"}`, http.StatusNotFound)
		return
	}

	newReceived := !income.Received
	_, err = collection.UpdateOne(
		ctx,
		bson.M{"_id": incomeID},
		bson.M{"$set": bson.M{"received": newReceived}},
	)
	if err != nil {
		http.Error(w, `{"error": "Failed to update income"}`, http.StatusInternalServerError)
		return
	}

	income.Received = newReceived
	json.NewEncoder(w).Encode(income.ToResponse())
}

func GetDashboardData(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userCollection := database.GetCollection("users")
	userCursor, err := userCollection.Find(ctx, bson.M{"role": "user"})
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch users"}`, http.StatusInternalServerError)
		return
	}
	defer userCursor.Close(ctx)

	var users []models.User
	if err := userCursor.All(ctx, &users); err != nil {
		http.Error(w, `{"error": "Failed to decode users"}`, http.StatusInternalServerError)
		return
	}

	userMap := make(map[string]string)
	for _, user := range users {
		userMap[user.ID.Hex()] = user.Name
	}

	incomeCollection := database.GetCollection("incomes")
	incomeCursor, err := incomeCollection.Find(ctx, bson.M{})
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch incomes"}`, http.StatusInternalServerError)
		return
	}
	defer incomeCursor.Close(ctx)

	var incomes []models.Income
	if err := incomeCursor.All(ctx, &incomes); err != nil {
		http.Error(w, `{"error": "Failed to decode incomes"}`, http.StatusInternalServerError)
		return
	}

	monthlyData := make(map[string]map[string]float64)
	for _, income := range incomes {
		year := income.CreatedAt.Year()
		month := int(income.CreatedAt.Month())
		key := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
		userID := income.UserID.Hex()

		if monthlyData[key] == nil {
			monthlyData[key] = make(map[string]float64)
		}
		monthlyData[key][userID] += income.Money * 0.25
	}

	monthNames := []string{"", "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

	var chartData []MonthlyChartData
	for key, userData := range monthlyData {
		t, _ := time.Parse("2006-01", key)
		var userDataList []UserMonthlyData
		var total float64

		for userID, amount := range userData {
			userName := userMap[userID]
			if userName == "" {
				userName = "Unknown"
			}
			userDataList = append(userDataList, UserMonthlyData{
				UserID:        userID,
				UserName:      userName,
				TwentyFivePct: amount,
			})
			total += amount
		}

		chartData = append(chartData, MonthlyChartData{
			Month:     int(t.Month()),
			Year:      t.Year(),
			MonthName: monthNames[int(t.Month())],
			UserData:  userDataList,
			Total:     total,
		})
	}

	json.NewEncoder(w).Encode(chartData)
}
