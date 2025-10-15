package repository

// import (
// 	"errors"
// 	"reflect"
// 	"testing"
// 	"time"

// 	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
// 	"github.com/shopspring/decimal"
// 	"thugcorp.io/alpaca/models"
// )

// type mockAlpacaClient struct {
// 	GetAccountFunc func() (*alpaca.Account, error)
// }

// func (m *mockAlpacaClient) GetAccount() (*alpaca.Account, error) {
// 	return m.GetAccountFunc()
// }

// func Test_accountRepo_GetAccountInfo(t *testing.T) {
// 	test := []struct {
// 		name           string
// 		getAccountFunc func() (*alpaca.Account, error)
// 		want           models.Account
// 		wantErr        bool
// 	}{
// 		{	// test for a sucess respon
// 			name: "Succes: Account Information Retrieved",
// 			getAccountFunc: func() (*alpaca.Account, error) {
// 				return &alpaca.Account{
// 					ID:                    "test-id",
// 					AccountNumber:         "123456",
// 					Status:                "ACTIVE",
// 					CryptoStatus:          "ACTIVE",
// 					Currency:              "USD",
// 					BuyingPower:           decimal.RequireFromString("10000.00"),
// 					RegTBuyingPower:       decimal.RequireFromString("10000.00"),
// 					DaytradingBuyingPower: decimal.RequireFromString("10000.00"),
// 					EffectiveBuyingPower:  decimal.RequireFromString("10000.00"),
// 					NonMarginBuyingPower:  decimal.RequireFromString("10000.00"),
// 					BodDtbp:               decimal.RequireFromString("10000.00"),
// 					Cash:                  decimal.RequireFromString("5000.00"),
// 					AccruedFees:           decimal.RequireFromString("0.00"),
// 					PortfolioValue:        decimal.RequireFromString("5000.00"),
// 					PatternDayTrader:      false,
// 					TradingBlocked:        false,
// 					TransfersBlocked:      false,
// 					AccountBlocked:        false,
// 					ShortingEnabled:       true,
// 					TradeSuspendedByUser:  false,
// 					CreatedAt:             time.Time{},
// 					Multiplier:            decimal.RequireFromString("2"),
// 					Equity:                decimal.RequireFromString("10000.00"),
// 					LastEquity:            decimal.RequireFromString("9000.00"),
// 					LongMarketValue:       decimal.RequireFromString("5000.00"),
// 				}, nil
// 			},
// 			want: models.Account{
// 				ID:                    "test-id",
// 				AccountNumber:         "123456",
// 				Status:                "ACTIVE",
// 				CryptoStatus:          "ACTIVE",
// 				Currency:              "USD",
// 				BuyingPower:           decimal.RequireFromString("10000.00"),
// 				RegTBuyingPower:       decimal.RequireFromString("10000.00"),
// 				DaytradingBuyingPower: decimal.RequireFromString("10000.00"),
// 				EffectiveBuyingPower:  decimal.RequireFromString("10000.00"),
// 				NonMarginBuyingPower:  decimal.RequireFromString("10000.00"),
// 				BodDtbp:               decimal.RequireFromString("10000.00"),
// 				Cash:                  decimal.RequireFromString("5000.00"),
// 				AccruedFees:           decimal.RequireFromString("0.00"),
// 				PortfolioValue:        decimal.RequireFromString("5000.00"),
// 				PatternDayTrader:      false,
// 				TradingBlocked:        false,
// 				TransfersBlocked:      false,
// 				AccountBlocked:        false,
// 				ShortingEnabled:       true,
// 				TradeSuspendedByUser:  false,
// 				CreatedAt:             time.Time{},
// 				Multiplier:            decimal.RequireFromString("2"),
// 				Equity:                decimal.RequireFromString("10000.00"),
// 				LastEquity:            decimal.RequireFromString("9000.00"),
// 				LongMarketValue:       decimal.RequireFromString("5000.00"),
// 			},
// 			wantErr: false,
// 		},
// 		{	// test for an error response
// 			name: "Error: Alpaca Client Error",
// 			getAccountFunc: func() (*alpaca.Account, error) {
// 				return nil, errors.New("Alpaca client error")
// 			},
// 			want:    models.Account{},
// 			wantErr: true,
// 		},
// 		{	// test for a restricted account
// 			name: "Logic: Check console output for restricted account",
// 			getAccountFunc: func() (*alpaca.Account, error) {
// 				return &alpaca.Account{
// 					ID:                    "test-id",
// 					AccountNumber:         "123456",
// 					Status:                "ACTIVE",
// 					CryptoStatus:          "ACTIVE",
// 					Currency:              "USD",
// 					BuyingPower:           decimal.RequireFromString("10000.00"),
// 					RegTBuyingPower:       decimal.RequireFromString("10000.00"),
// 					DaytradingBuyingPower: decimal.RequireFromString("10000.00"),
// 					EffectiveBuyingPower:  decimal.RequireFromString("10000.00"),
// 					NonMarginBuyingPower:  decimal.RequireFromString("10000.00"),
// 					BodDtbp:               decimal.RequireFromString("10000.00"),
// 					Cash:                  decimal.RequireFromString("5000.00"),
// 					AccruedFees:           decimal.RequireFromString("0.00"),
// 					PortfolioValue:        decimal.RequireFromString("5000.00"),
// 					PatternDayTrader:      false,
// 					TradingBlocked:        true, // Account is restricted
// 					TransfersBlocked:      false,
// 					AccountBlocked:        true,
// 					ShortingEnabled:       true,
// 					TradeSuspendedByUser:  false,
// 					CreatedAt:             time.Time{},
// 					Multiplier:            decimal.RequireFromString("2"),
// 					Equity:                decimal.RequireFromString("10000.00"),
// 					LastEquity:            decimal.RequireFromString("9000.00"),
// 					LongMarketValue:       decimal.RequireFromString("5000.00"),
// 				}, nil
// 			},
// 			want: models.Account{
// 				ID:                    "test-id",
// 				AccountNumber:         "123456",
// 				Status:                "ACTIVE",
// 				CryptoStatus:          "ACTIVE",
// 				Currency:              "USD",
// 				BuyingPower:           decimal.RequireFromString("10000.00"),
// 				RegTBuyingPower:       decimal.RequireFromString("10000.00"),
// 				DaytradingBuyingPower: decimal.RequireFromString("10000.00"),
// 				EffectiveBuyingPower:  decimal.RequireFromString("10000.00"),
// 				NonMarginBuyingPower:  decimal.RequireFromString("10000.00"),
// 				BodDtbp:               decimal.RequireFromString("10000.00"),
// 				Cash:                  decimal.RequireFromString("5000.00"),
// 				AccruedFees:           decimal.RequireFromString("0.00"),
// 				PortfolioValue:        decimal.RequireFromString("5000.00"),
// 				PatternDayTrader:      false,
// 				TradingBlocked:        true, // Account is restricted
// 				TransfersBlocked:      false,
// 				AccountBlocked:        true,
// 				ShortingEnabled:       true,
// 				TradeSuspendedByUser:  false,
// 				CreatedAt:             time.Time{},
// 				Multiplier:            decimal.RequireFromString("2"),
// 				Equity:                decimal.RequireFromString("10000.00"),
// 				LastEquity:            decimal.RequireFromString("9000.00"),
// 				LongMarketValue:       decimal.RequireFromString("5000.00"),
// 			},
// 			wantErr: false,
// 		},
// 	}

// 	for _, tc := range test {
// 		t.Run(tc.name, func(t *testing.T) {
// 			mockClient := &mockAlpacaClient{
// 				GetAccountFunc: tc.getAccountFunc,
// 			}
// 			repo := &accountRepo{
// 				client: mockClient,
// 			}
// 			got, err := repo.GetAccountInfo()
// 			if (err != nil) != tc.wantErr {
// 				t.Errorf("GetAccountInfo() error = %v, wantErr %v", err, tc.wantErr)
// 				return
// 			}
// 			if !reflect.DeepEqual(got, tc.want) {
// 				t.Errorf("GetAccountInfo() = %v, want %v", got, tc.want)
// 			}
// 		})
// 	}
// }
