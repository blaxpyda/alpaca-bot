package handlers

import (
	"encoding/json"
	"net/http"
	"thugcorp.io/alpaca/repository"
	"thugcorp.io/alpaca/services"
)


type AccountHandler struct {
	acctRepo repository.AccountRepository
	acctService services.AccountService
}

func NewAccountHandler(acctRepo repository.AccountRepository, acctService services.AccountService) *AccountHandler {
	return &AccountHandler{
		acctRepo:  acctRepo,
		acctService: acctService,
	}
}

	
func (h *AccountHandler) GetAccountInfo(w http.ResponseWriter, r *http.Request) {
	account, err := h.acctRepo.GetAccountInfo()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch account info",  err)
		return
	}

	respondWithJSON(w, http.StatusOK, account)
}

func (h *AccountHandler) GetPnL(w http.ResponseWriter, r *http.Request) {
	pnl, err := h.acctService.CalculatePnL()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to calculate PnL", err)
		return
	}

	respondWithJSON(w, http.StatusOK, pnl)
}

// Helper function to respond with JSON
func respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func respondWithError(w http.ResponseWriter, statusCode int, message string, err error) {
	if err != nil {
		http.Error(w, "Failed to process request", http.StatusInternalServerError)
	}
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}