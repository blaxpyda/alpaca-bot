package repository

import (
	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"thugcorp.io/alpaca/logger"
	models "thugcorp.io/alpaca/models/account"
)

type accountRepository struct {
	client *alpaca.Client
	logger *logger.Logger
}

type AccountRepository interface {
	GetAccount() (*alpaca.Account, error)
	GetAccountActivities(req *models.GetAccountActivitiesRequest) ([]alpaca.AccountActivity, error)
	GetAccountConfigurations() (*alpaca.AccountConfigurations, error)
	UpdateAccountConfigurations(req *models.UpdateAccountConfigurationsRequest) (*alpaca.AccountConfigurations, error)
}

func NewAccountRepository(client *alpaca.Client, logger *logger.Logger) *accountRepository {
	return &accountRepository{
		client: client,
		logger: logger,
	}
}

func (ar *accountRepository) GetAccount() (*alpaca.Account, error) {
	account, err := ar.client.GetAccount()
	if err != nil {
		ar.logger.Error("Failed to get account", err)
		return nil, err
	}
	ar.logger.Info("Successfully retrieved account information")
	return account, nil
}

func (ar *accountRepository) GetAccountActivities(req *models.GetAccountActivitiesRequest) ([]alpaca.AccountActivity, error) {
	activities, err := ar.client.GetAccountActivities(alpaca.GetAccountActivitiesRequest(*req))
	if err != nil {
		ar.logger.Error("Failed to get account activities", err)
		return nil, err
	}
	ar.logger.Info("Successfully retrieved account activities")
	return activities, nil
}

func (ar *accountRepository) GetAccountConfigurations() (*alpaca.AccountConfigurations, error) {
	configs, err := ar.client.GetAccountConfigurations()
	if err != nil {
		ar.logger.Error("Failed to get account configurations", err)
		return nil, err
	}
	ar.logger.Info("Successfully retrieved account configurations")
	return configs, nil
}

func (ar *accountRepository) UpdateAccountConfigurations(req *models.UpdateAccountConfigurationsRequest) (*alpaca.AccountConfigurations, error) {
	updatedConfigs, err := ar.client.UpdateAccountConfigurations(alpaca.UpdateAccountConfigurationsRequest(*req))
	if err != nil {
		ar.logger.Error("Failed to update account configurations", err)
		return nil, err
	}
	ar.logger.Info("Successfully updated account configurations")
	return updatedConfigs, nil
}
