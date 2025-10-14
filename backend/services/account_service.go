package services

import (
	"thugcorp.io/alpaca/repository"
)

type AccountService interface {
	CalculatePnL() (float64, error)
}

type accountService struct {
	acctService repository.AccountRepository

}

func NewAccountService(acctService repository.AccountRepository) AccountService {
	return &accountService{
		acctService: acctService,
	}
}

func (s *accountService) CalculatePnL() (float64, error) {
	account, err := s.acctService.GetAccountInfo()
	if err != nil {
		return 0, err
		
	}
	// Example calculation: total balance as sum of cash and portfolio value
	balanceChange := account.Equity.Sub(account.LastEquity)
	if balanceChange.IsZero() {
		return 0.0, nil // No change in balance
	}
	return balanceChange.InexactFloat64(), nil
}