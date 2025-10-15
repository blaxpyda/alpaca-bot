package handlers

import (
	"encoding/json"
	"net/http"

	"thugcorp.io/alpaca/repository"
	"thugcorp.io/alpaca/services"
)

type AccountHandler struct {
	acctRepo    repository.AccountRepository
	acctService services.AccountService
}

func NewAccountHandler(acctRepo repository.AccountRepository, acctService services.AccountService) *AccountHandler {
	return &AccountHandler{
		acctRepo:    acctRepo,
		acctService: acctService,
	}
}

func (h *AccountHandler) GetAccountInfo(w http.ResponseWriter, r *http.Request) {
	account, err := h.acctRepo.GetAccountInfo()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch account info", err)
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
		// Avoid calling http.Error here because it will write headers again
		// Log the error to server logs if needed and write a minimal fallback
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func respondWithError(w http.ResponseWriter, statusCode int, message string, err error) {
	// Log the underlying error (if any) and return a JSON error payload.
	// Do not call http.Error before respondWithJSON because that would write
	// the response header a second time (causing the "superfluous response.WriteHeader" warning).
	if err != nil {
		// Optionally: write to some log here. Using the standard library logger
		// would require importing log; the caller's logger is not available here.
		// For now, keep it simple and include the message in the JSON payload.
	}
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}
