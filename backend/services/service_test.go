package services

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"
	"thugcorp.io/alpaca/models"
)

type mockServiceRepository struct {
	getAccountPnL models.Account
	getAccountError  error
}


func (m *mockServiceRepository) GetAccountInfo() (models.Account, error) {
	return m.getAccountPnL, m.getAccountError
}




func Test_accountService_CalculatePnL(t *testing.T) {
	tests := []struct {
		name string
		mockAccount models.Account
		mockError   error
		wantPnL     float64
		wantErr     bool
	}{
		{
			name: "Success: Positive PnL",
			mockAccount: models.Account{
				Equity:     decimal.NewFromFloat(15000.00),
				LastEquity: decimal.NewFromFloat(10000.00),
			},
			wantPnL: 5000.00,
			wantErr: false,

		},
		{
			name: "Success: Negative PnL",
			mockAccount: models.Account{
				Equity:     decimal.NewFromFloat(8000.00),
				LastEquity: decimal.NewFromFloat(10000.00),
			},
			wantPnL: -2000.00,
			wantErr: false,
		},
		{
			name: "Success Zero PnL",
			mockAccount: models.Account{
				Equity:     decimal.NewFromFloat(10000.00),
				LastEquity: decimal.NewFromFloat(10000.00),
			},
			wantPnL: 0.00,
			wantErr: false,
		},
		{
			name:        "Error: Repository Failure",
			mockError:  errors.New("mock repository error"),
			wantPnL:    0.00,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockServiceRepository{
				getAccountPnL: tt.mockAccount,
				getAccountError:  tt.mockError,
			}
			service := &accountService{
				acctService: mockRepo,
			}

			gotPnL, err := service.CalculatePnL()
			if (err != nil) != tt.wantErr {
				t.Errorf("CalculatePnL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotPnL != tt.wantPnL {
				t.Errorf("CalculatePnL() = %v, want %v", gotPnL, tt.wantPnL)
			}
		})
	}	
}

