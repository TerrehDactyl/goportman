package main

import (
	"goportman/internal/holdings"
	"goportman/internal/market"
	"goportman/ui"
	"log"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
)

var (
	mApiKey    = os.Getenv("ALPACA_API_KEY")
	mApiSecret = os.Getenv("ALPACA_API_SECRET")
)

func main() {
	holdings, err := holdings.LoadHoldings("data/config.yaml")
	if err != nil {
		log.Fatalf("Error loading config.yaml: %v", err)
	}
	tickerMap := make(map[string]market.Ticker, len(holdings.Assets))
	for _, holding := range holdings.Assets {
		tickerMap[holding.Symbol] = market.Ticker{
			Symbol:   holding.Symbol,
			Holdings: holding,
		}
	}

	tickers := market.TickerData{
		Client: marketdata.NewClient(marketdata.ClientOpts{
			APIKey:    mApiKey,
			APISecret: mApiSecret,
		}),
		Tickers: tickerMap,
	}

	a := app.New()
	w := a.NewWindow("GoPortman")

	w.Resize(fyne.NewSize(1200, 800))
	w.SetContent(ui.NewDashboard(tickers))

	w.ShowAndRun()
}
