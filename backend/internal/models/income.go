package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Income struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    bson.ObjectID `bson:"userId" json:"userId"`
	Money     float64       `bson:"money" json:"money"`
	Comment   string        `bson:"comment" json:"comment"`
	URL       string        `bson:"url" json:"url"`
	Received  bool          `bson:"received" json:"received"`
	CreatedAt time.Time     `bson:"createdAt" json:"createdAt"`
}

type IncomeResponse struct {
	ID            string    `json:"id"`
	UserID        string    `json:"userId"`
	Money         float64   `json:"money"`
	Comment       string    `json:"comment"`
	URL           string    `json:"url"`
	Received      bool      `json:"received"`
	CreatedAt     time.Time `json:"createdAt"`
	TwentyFivePct float64   `json:"twentyFivePct"`
}

func (i *Income) ToResponse() IncomeResponse {
	return IncomeResponse{
		ID:            i.ID.Hex(),
		UserID:        i.UserID.Hex(),
		Money:         i.Money,
		Comment:       i.Comment,
		URL:           i.URL,
		Received:      i.Received,
		CreatedAt:     i.CreatedAt,
		TwentyFivePct: i.Money * 0.25,
	}
}

type MonthlySummary struct {
	Month       int     `json:"month"`
	Year        int     `json:"year"`
	TotalIncome float64 `json:"totalIncome"`
}

type YearlySummary struct {
	Year        int     `json:"year"`
	TotalIncome float64 `json:"totalIncome"`
}
