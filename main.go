package main

import (
	"goportman/internal/holdings"
	"goportman/internal/market"
	"log"
	"os"
	"sort"

	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
	"github.com/cogentcore/glfw4/v3.4/glfw"
)

var (
	mApiKey    = os.Getenv("ALPACA_API_KEY")
	mApiSecret = os.Getenv("ALPACA_API_SECRET")
)

func main() {
	// force x11 because wayland shits the bed
	glfw.InitHint(glfw.PlatformHint, int(glfw.PlatformX11))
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
	err = tickers.GetDividendData()
	if err != nil {
		log.Fatalf("Error getting dividend data: %v", err)
	}
	b := core.NewBody("GoPortman")

	// Create a slice for the table.
	rows := make([]market.Ticker, 0, len(tickers.Tickers))

	loadRows(tickers.Tickers)

	// Create the table.
	table := core.NewTable(b).
		SetSlice(&rows).
		SetReadOnly(true)

	// Refresh from the main map.
	core.NewButton(b).
		SetText("Refresh").
		OnClick(func(e events.Event) {
			rows = loadRows(tickers.Tickers)
			table.Update()
		})

	// Start the application.
	b.RunMainWindow()

}

func loadRows(tickers map[string]market.Ticker) []market.Ticker {
	rows := make([]market.Ticker, 0, len(tickers))

	for _, ticker := range tickers {
		rows = append(rows, ticker)
	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i].Symbol < rows[j].Symbol
	})

	return rows
}
