package repository

import (
	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"thugcorp.io/alpaca/logger"
	"thugcorp.io/alpaca/models"
)


type AccountRepository interface {
	// Define methods for account repository
	GetAccountInfo() (models.Account, error)

}

type accountRepo struct {
	// Define fields for account repository
	alpaca.Client
	*logger.Logger
}

func NewAccountRepo(client *alpaca.Client, logger *logger.Logger) AccountRepository {
	return &accountRepo{
		Client: *client,
		Logger: logger,
	}
}

func (r *accountRepo) GetAccountInfo() (models.Account, error) {
	acct, err := r.Client.GetAccount()
	if err != nil {
		r.Logger.Error("Failed to get account information", err)
		return models.Account{}, err
	}


	// Check if account is restricted
	if acct.TradingBlocked {
		r.Logger.Error("Account is restricted from trading", nil)
		return models.Account{}, nil 
	}
	return models.Account{
		ID:                    acct.ID,
		AccountNumber:         acct.AccountNumber,
		Status:                acct.Status,
		CryptoStatus:          acct.CryptoStatus,
		Currency:              acct.Currency,
		BuyingPower:           acct.BuyingPower,
		RegTBuyingPower:       acct.RegTBuyingPower,
		DaytradingBuyingPower: acct.DaytradingBuyingPower,
		EffectiveBuyingPower:  acct.EffectiveBuyingPower,
		NonMarginBuyingPower:  acct.NonMarginBuyingPower,
		BodDtbp:               acct.BodDtbp,
		Cash:                  acct.Cash,
		AccruedFees:           acct.AccruedFees,
		PortfolioValue:        acct.PortfolioValue,
		PatternDayTrader:      acct.PatternDayTrader,
		TradingBlocked:        acct.TradingBlocked,
		TransfersBlocked:      acct.TransfersBlocked,
		AccountBlocked:        acct.AccountBlocked,
		ShortingEnabled:       acct.ShortingEnabled,
		TradeSuspendedByUser:  acct.TradeSuspendedByUser,
		CreatedAt:             acct.CreatedAt,
		Multiplier:            acct.Multiplier,
		Equity:                acct.Equity,
		LastEquity:            acct.LastEquity,
		LongMarketValue:       acct.LongMarketValue,
		ShortMarketValue:      acct.ShortMarketValue,
		PositionMarketValue:   acct.PositionMarketValue,
		InitialMargin:         acct.InitialMargin,
		MaintenanceMargin:     acct.MaintenanceMargin,
		LastMaintenanceMargin: acct.LastMaintenanceMargin,
		SMA:                   acct.SMA,
		DaytradeCount:         acct.DaytradeCount,
		CryptoTier:            acct.CryptoTier,
	}, nil
}
