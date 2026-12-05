package market

import (
	"goportman/internal/holdings"

	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
)

type TickerData struct {
	Tickers map[string]Ticker
	Client  *marketdata.Client
}

type Ticker struct {
	Symbol    string
	Dividends Dividend
	Price     float64
	Holdings  holdings.Asset
}
