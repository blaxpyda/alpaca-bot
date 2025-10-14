package main

import (
	"log"

	"github.com/alpacahq/alpaca-trade-api-go/alpaca"
)

func init() {
	alpaca.SetBaseUrl("https://paper-api.alpaca.markets")
}


func main() {
	status := "active"
	assets, err := alpaca.ListAssets(&status)
	if err != nil {
		log.Fatal("Failed to list assets:", err)
	}

	for _, asset := range assets {
		log.Printf("Asset: %s, Name: %s, Exchange: %s, Class: %s\n", asset.Symbol, asset.Name, asset.Exchange, asset.Class)
	}
}
