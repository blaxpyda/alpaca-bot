package bot

import (
	"fmt"
	"time"

	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
	"thugcorp.io/alpaca/logger"
)

type tradingBotService struct {
	alpaca marketdata.Client
	logger *logger.Logger
}

type TradingBotService interface {
	// Define methods for trading bot service here
}

func NewTradingBotService(alpaca marketdata.Client, logger *logger.Logger) *tradingBotService {
	return &tradingBotService{
		alpaca: alpaca,
		logger: logger,
	}
}

func (ts *tradingBotService) GetNews(symbol string) ([]marketdata.News, error) {
	news, err := ts.alpaca.GetNews(marketdata.GetNewsRequest{
		Symbols: []string{symbol},
		Start: time.Now(),
		End:   time.Now(),
		TotalLimit: 4,
	})
	if err != nil {
		ts.logger.Error("Failed to get news for symbol: "+symbol, err)
		return nil, err
	}
	ts.logger.Info("Successfully retrieved news for symbol: " + symbol)
	return news, nil
}

func (ts *tradingBotService) GetHistoricalPrices(symbol string, start, end time.Time) ([]marketdata.Bar, error) {
	bars, err := ts.alpaca.GetBars(symbol, marketdata.GetBarsRequest{
		TimeFrame: marketdata.OneDay,
		Start:     start,
		End:       end,
		AsOf: "2022-01-01",
	})
	must(err)
	for _, bar := range bars {
		fmt.Printf("Bar data: %v", bar)
	}
	return bars, nil
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}