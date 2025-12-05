package account

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"thugcorp.io/alpaca/logger"
	repository "thugcorp.io/alpaca/repository/account"
)

type accountHandler struct {
	accountRepo repository.AccountRepository
	logger      *logger.Logger
}

func NewAccountHandler(accountRepo repository.AccountRepository, logger *logger.Logger) *accountHandler {
	return &accountHandler{
		accountRepo: accountRepo,
		logger:      logger,
	}
}

func (ah *accountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	account, err := ah.accountRepo.GetAccount()
	if err != nil {
		ah.logger.Error("Error retrieving account", err)
		http.Error(w, "Failed to retrieve account", http.StatusInternalServerError)
		return
	}
	ah.logger.Info("Account retrieved successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(account)
}

func (ah *accountHandler) GetAccountActivities(w http.ResponseWriter, r *http.Request) {
	activities, err := ah.accountRepo.GetAccountActivities(nil)
	if err != nil {
		ah.logger.Error("Error retrieving account activities", err)
		http.Error(w, "Failed to retrieve account activities", http.StatusInternalServerError)
		return
	}
	ah.logger.Info("Account activities retrieved successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(activities)
}

func (ah *accountHandler) GetAccountConfigurations(w http.ResponseWriter, r *http.Request) {
	configs, err := ah.accountRepo.GetAccountConfigurations()
	if err != nil {
		ah.logger.Error("Error retrieving account configurations", err)
		http.Error(w, "Failed to retrieve account configurations", http.StatusInternalServerError)
		return
	}
	ah.logger.Info("Account configurations retrieved successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(configs)
}

func (ah *accountHandler) UpdateAccountConfigurations(w http.ResponseWriter, r *http.Request) {
	updatedConfigs, err := ah.accountRepo.UpdateAccountConfigurations(nil)
	if err != nil {
		ah.logger.Error("Error updating account configurations", err)
		http.Error(w, "Failed to update account configurations", http.StatusInternalServerError)
		return
	}
	ah.logger.Info("Account configurations updated successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedConfigs)
}

func (ah *accountHandler) RegisterRoutes(mux *mux.Router){
	mux.HandleFunc("/account", ah.GetAccount).Methods(http.MethodGet)
	mux.HandleFunc("/account/activities", ah.GetAccountActivities).Methods(http.MethodGet)
	mux.HandleFunc("/account/configurations", ah.GetAccountConfigurations).Methods(http.MethodGet)
	mux.HandleFunc("/account/configurations/update", ah.UpdateAccountConfigurations).Methods(http.MethodPost)
}
