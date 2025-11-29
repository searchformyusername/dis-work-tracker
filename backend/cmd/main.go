package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"dis-work-tracker/internal/database"
	"dis-work-tracker/internal/handlers"
	"dis-work-tracker/internal/middleware"
	"dis-work-tracker/internal/models"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		log.Fatal("MONGODB_URI environment variable is required")
	}

	if err := database.Connect(mongoURI); err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer database.Disconnect()

	seedAdminUser()

	r := mux.NewRouter()

	r.HandleFunc("/api/auth/signup", handlers.Signup).Methods("POST")
	r.HandleFunc("/api/auth/login", handlers.Login).Methods("POST")

	userRouter := r.PathPrefix("/api").Subrouter()
	userRouter.Use(middleware.AuthMiddleware)
	userRouter.HandleFunc("/income", handlers.AddIncome).Methods("POST")
	userRouter.HandleFunc("/income", handlers.GetIncomes).Methods("GET")

	adminRouter := r.PathPrefix("/api/admin").Subrouter()
	adminRouter.Use(middleware.AuthMiddleware)
	adminRouter.Use(middleware.AdminMiddleware)
	adminRouter.HandleFunc("/users", handlers.GetAllUsers).Methods("GET")
	adminRouter.HandleFunc("/users/{id}/income", handlers.GetUserIncome).Methods("GET")
	adminRouter.HandleFunc("/income/{id}/received", handlers.ToggleReceived).Methods("PATCH")
	adminRouter.HandleFunc("/dashboard", handlers.GetDashboardData).Methods("GET")

	r.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status": "ok"}`))
	}).Methods("GET")

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handler := c.Handler(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func seedAdminUser() {
	collection := database.GetCollection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var existingAdmin models.User
	err := collection.FindOne(ctx, bson.M{"email": "admin"}).Decode(&existingAdmin)
	if err == nil {
		log.Println("Admin user already exists")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin@123"), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Failed to hash admin password: %v", err)
		return
	}

	admin := models.User{
		Email:     "admin",
		Password:  string(hashedPassword),
		Name:      "Administrator",
		Role:      "admin",
		CreatedAt: time.Now(),
	}

	_, err = collection.InsertOne(ctx, admin)
	if err != nil {
		log.Printf("Failed to create admin user: %v", err)
		return
	}

	log.Println("Admin user created successfully")
}
