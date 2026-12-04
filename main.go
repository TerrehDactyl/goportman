package main

import (
	"encoding/json"
	"fmt"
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
	tickers := market.TickerData{
		Client: marketdata.NewClient(marketdata.ClientOpts{
			APIKey:    mApiKey,
			APISecret: mApiSecret,
		}),
		Tickers: map[string]market.Ticker{
			"F": {
				Symbol: "F",
			},
			"PEP": {
				Symbol: "PEP",
			},
			"PG": {
				Symbol: "PG",
			},
			"VYM": {
				Symbol: "VYM",
			},
			"VYMI": {
				Symbol: "VYMI",
			},
			"SCHD": {
				Symbol: "SCHD",
			},
		},
	}
	err := tickers.GetDividendData()
	if err != nil {
		fmt.Printf("Error getting dividend data: %v", err)
	}
	data, err := json.MarshalIndent(tickers, "", "    ")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(data))
}
