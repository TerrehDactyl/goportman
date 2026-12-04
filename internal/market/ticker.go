package market

import "github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"

type TickerData struct {
	Tickers map[string]Ticker
	Client  *marketdata.Client
}

type Ticker struct {
	Symbol    string
	Dividends Dividend
	Price     float64
}
