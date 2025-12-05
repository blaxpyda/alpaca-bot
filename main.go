package main

import (
	"log"
	"net/http"
	"os"

	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"github.com/gorilla/mux"

	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
	"thugcorp.io/alpaca/auth"
	"thugcorp.io/alpaca/database/postgres"
	accounthandlers "thugcorp.io/alpaca/handlers/account"
	assethandlers "thugcorp.io/alpaca/handlers/assets"
	authhandlers "thugcorp.io/alpaca/handlers/auth"
	"thugcorp.io/alpaca/logger"
	middleware "thugcorp.io/alpaca/middleware"
	accountrepository "thugcorp.io/alpaca/repository/account"
	assetrepository "thugcorp.io/alpaca/repository/asset"
	userrepository "thugcorp.io/alpaca/repository/user"
)

func initialiseLogger() *logger.Logger {
	logInstance, err := logger.NewLogger("app.log")
	if err != nil {
		log.Fatal("Failed to initialise logger")
	}
	return logInstance
}

func main() {
	//Load env variables
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Initialise logger
	logInstance := initialiseLogger()
	defer logInstance.Close()

	// Initialise postgres instance
	postgresDB := postgres.NewPostgresDatabase(nil, logInstance)

	// Initialise Alpaca client
	client := alpaca.NewClient(alpaca.ClientOpts{
		APIKey:    os.Getenv("APCA_API_KEY_ID"),
		APISecret: os.Getenv("APCA_API_SECRET_KEY"),
		BaseURL:   os.Getenv("APCA_API_BASE_URL"),
	})

	// Register Auth package
	auth := auth.NewAuthService(oauth2.Config{})

	// Session store
	store := initialiseSessionStore()

	// Register respositories
	accountRepo := accountrepository.NewAccountRepository(client, logInstance)
	assetRepo := assetrepository.NewAssetRepository(client, logInstance)
	userRepo := userrepository.NewUserRepository(postgresDB, logInstance)

	// Register handlers
	authHandler := authhandlers.NewAuthHandler(auth, logInstance, store, userRepo)
	accountHandler := accounthandlers.NewAccountHandler(accountRepo, logInstance)
	assetHandler := assethandlers.NewAssetHandler(assetRepo, logInstance)

	r := mux.NewRouter()

	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.JWTAuth)
	// api.HandleFunc("/accounts", accountHandler.List).Methods("GET")

	// Register routes
	accountHandler.RegisterRoutes(api)
	assetHandler.RegisterRoutes(api)
	authHandler.RegisterRoutes(api)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	// Wrap router with CSRF protection
	csrfProtected := middleware.WrapWithCSRF(api)
	log.Fatal(http.ListenAndServe(":"+port, csrfProtected))

	log.Println("Server stopped")
}

func initialiseSessionStore() *sessions.CookieStore {
	store := sessions.NewCookieStore([]byte("super-secret-key"), []byte("another-secret-key"))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   3600, // 1 hour
		HttpOnly: true,
		Secure:   false,
	}
	return store
}

