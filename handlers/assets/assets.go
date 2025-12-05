package assets

import (
	"encoding/json"
	"net/http"

	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"github.com/gorilla/mux"
	"thugcorp.io/alpaca/logger"
	repository "thugcorp.io/alpaca/repository/asset"
)

type assetHandler struct {
	assetRepo repository.AssetRepository
	logger    *logger.Logger
}

func NewAssetHandler(assetRepo repository.AssetRepository, logger *logger.Logger) *assetHandler {
	return &assetHandler{
		assetRepo: assetRepo,
		logger:    logger,
	}
}

func (ah *assetHandler) GetAsset(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	symbol := vars["symbol"]
	asset, err := ah.assetRepo.GetAsset(symbol)
	if err != nil {
		ah.logger.Error("Error retrieving asset", err)
		http.Error(w, "Failed to retrieve asset", http.StatusInternalServerError)
		return
	}
	ah.logger.Info("Asset retrieved successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(asset)
}

func (ah *assetHandler) GetAssets(w http.ResponseWriter, r *http.Request) {
	assets, err := ah.assetRepo.GetAssets(alpaca.GetAssetsRequest{})
	if err != nil {
		ah.logger.Error("Error retrieving assets", err)
		http.Error(w, "Failed to retrieve assets", http.StatusInternalServerError)
		return
	}
	ah.logger.Info("Assets retrieved successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(assets)
}

func (ah *assetHandler) RegisterRoutes(mux *mux.Router) {
	mux.HandleFunc("/asset", ah.GetAsset).Methods(http.MethodGet)
	mux.HandleFunc("/assets", ah.GetAssets).Methods(http.MethodGet)
}