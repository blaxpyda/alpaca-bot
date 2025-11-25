package asset

import (
	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"thugcorp.io/alpaca/logger"
)

type assetRepository struct {
	client *alpaca.Client
	logger *logger.Logger
}

type AssetRepository interface {
	GetAsset(symbol string) (*alpaca.Asset, error)
	GetAssets(req alpaca.GetAssetsRequest) ([]alpaca.Asset, error)
}

func NewAssetRepository(client *alpaca.Client, logger *logger.Logger) *assetRepository {
	return &assetRepository{
		client: client,
		logger: logger,
	}
}

func (ar *assetRepository) GetAsset(symbol string) (*alpaca.Asset, error) {
	asset, err := ar.client.GetAsset(symbol)
	if err != nil {
		ar.logger.Error("Failed to get asset", err)
		return nil, err
	}
	ar.logger.Info("Successfully retrieved asset information")
	return asset, nil
}

func (ar *assetRepository) GetAssets(req alpaca.GetAssetsRequest) ([]alpaca.Asset, error) {
	assets, err := ar.client.GetAssets(alpaca.GetAssetsRequest(req))
	if err != nil {
		ar.logger.Error("Failed to get assets", err)
		return nil, err
	}
	ar.logger.Info("Successfully retrieved assets information")
	return assets, nil
}
