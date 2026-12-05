package main

import (
	"encoding/json"
	"fmt"
	"goportman/internal/holdings"
	"goportman/internal/market"
	"log"
	"os"

	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
)

var (
	mApiKey    = os.Getenv("ALPACA_API_KEY")
	mApiSecret = os.Getenv("ALPACA_API_SECRET")
)

func main() {
	holdings, err := holdings.LoadHoldings("data/config.yaml")

	tickerMap := make(map[string]market.Ticker, len(holdings.Assets))
	for _, holding := range holdings.Assets {
		tickerMap[holding.Symbol] = market.Ticker{Symbol: holding.Symbol}
	}

	tickers := market.TickerData{
		Client: marketdata.NewClient(marketdata.ClientOpts{
			APIKey:    mApiKey,
			APISecret: mApiSecret,
		}),
		Tickers: tickerMap,
	}
	err = tickers.GetDividendData()
	if err != nil {
		fmt.Printf("Error getting dividend data: %v", err)
	}
	data, err := json.MarshalIndent(tickers, "", "    ")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(data))
}
