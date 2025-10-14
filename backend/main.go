package main

import (
	"log"
	"net/http"
	"os"

	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	appHandlers "thugcorp.io/alpaca/handlers"
	"thugcorp.io/alpaca/logger"
	"thugcorp.io/alpaca/repository"
	"thugcorp.io/alpaca/services"
)

func initialiseLogger() *logger.Logger {
	logInstance, err := logger.NewLogger("app.log")
	if err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	return logInstance
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialise logger
	logInstance := initialiseLogger()
	defer logInstance.Close()

	// Create Alpaca client
	client := alpaca.NewClient(alpaca.ClientOpts{
		APIKey:    os.Getenv("ALPACA_API_KEY"),
		APISecret: os.Getenv("ALPACA_SECRET"),
		BaseURL:   "https://paper-api.alpaca.markets",
	})

	// Initialise repositories, services, and handlers here
	accountRepo := repository.NewAccountRepo(client)
	accountService := services.NewAccountService(accountRepo)
	accountHandler := appHandlers.NewAccountHandler(accountRepo, accountService)

	// Set up routes
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()

	// Account routes
	api.HandleFunc("/account", accountHandler.GetAccountInfo).Methods("GET")
	api.HandleFunc("/balances", accountHandler.GetPnL).Methods("GET")

	// Setup CORS
	corsHandler := handlers.CORS(
		handlers.AllowedOrigins([]string{"http://localhost:3000", "http://127.0.0.1:3000"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		handlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
		handlers.AllowCredentials(),
	)(r)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, corsHandler))
	log.Println("Server stopped")
}
