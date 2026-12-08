package database

import (
	"fmt"
	"slices"
	"time"

	"cloud.google.com/go/civil"
	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
)

type Alpaca struct {
	Assets map[string]Asset
	Client *marketdata.Client
}

type Asset struct {
	Symbol    string
	Name      string
	Price     float64
	Shares    float64
	Goal      float64
	Dividends Dividend
}

type Dividend struct {
	NextPayDate         civil.Date
	LastPayDate         civil.Date
	LastExDate          civil.Date
	NextExDate          civil.Date
	NextProjectedExDate civil.Date
	AvgPayout           float64
	AvgYieldPerDiv      float64
	AvgAnnualYield      float64
	payouts             []float64
	ExDates             []civil.Date
}

func (a *Alpaca) GetAssetData() error {
	if len(a.Assets) == 0 {
		return nil
	}
	// get a 1 year range around today's date, we will use this to
	// determine the frequency of dividends and estimate the next exdate
	end := civil.DateOf(time.Now().AddDate(1, 0, 0))
	start := civil.DateOf(time.Now().AddDate(-1, 0, 0))

	var symbols []string
	for _, s := range a.Assets {
		symbols = append(symbols, s.Symbol)
	}

	actions, err := a.Client.GetCorporateActions(
		marketdata.GetCorporateActionsRequest{
			Symbols: symbols,
			Types:   []string{"cash_dividend"},
			Start:   start,
			End:     end,
		},
	)
	if err != nil {
		return err
	}

	if len(actions.CashDividends) < 1 {
		return fmt.Errorf("No dividends found for for any tickers")
	}

	today := civil.DateOf(time.Now())

	divs := make(map[string]Dividend, len(symbols))

	for _, d := range actions.CashDividends {
		dividend := divs[d.Symbol]
		dividend.ExDates = append(dividend.ExDates, d.ExDate)
		// Store the dividend amount.
		dividend.payouts = append(dividend.payouts, d.Rate)

		// Track the most recent actual ex-date.
		if d.ExDate == today || d.ExDate.Before(today) {
			if dividend.LastExDate.IsZero() || d.ExDate.After(dividend.LastExDate) {
				dividend.LastExDate = d.ExDate
			}
		}

		// Track the next announced ex-date.
		if d.ExDate.After(today) {
			dividend.NextExDate = d.ExDate
		}

		if d.PayableDate != nil {
			payDate := *d.PayableDate

			// Track the most recent actual payment date.
			if payDate == today || payDate.Before(today) {
				if dividend.LastPayDate.IsZero() || payDate.After(dividend.LastPayDate) {
					dividend.LastPayDate = payDate
				}
			}

			// Track the next announced payment date.
			if payDate.After(today) {
				if dividend.NextPayDate.IsZero() || payDate.Before(dividend.NextPayDate) {
					dividend.NextPayDate = payDate
				}
			}
		}

		divs[d.Symbol] = dividend
	}

	// add any tickers without dividends
	for _, s := range symbols {
		if _, ok := divs[s]; !ok {
			divs[s] = Dividend{}
		}
	}
	// get latest trade prices
	trades, err := a.Client.GetLatestTrades(symbols,
		marketdata.GetLatestTradeRequest{})

	// write them back to the tickers
	for symbol, dividend := range divs {
		ticker := a.Assets[symbol]
		dividend.AvgPayout = Average(dividend.payouts)
		ticker.Price = trades[symbol].Price
		dividend.AvgYieldPerDiv = (dividend.AvgPayout / ticker.Price) * 100
		// dividend.AvgAnnualYield = dividend.AvgYieldPerDiv * float64(
		// 	len(dividend.Payouts))
		dividend.AvgAnnualYield = Sum(dividend.payouts) / ticker.Price * 100
		dividend.NextProjectedExDate = ProjectNextExDate(dividend.ExDates)
		ticker.Dividends = dividend
		a.Assets[symbol] = ticker
	}
	return nil
}

func Sum(values []float64) float64 {
	var total float64
	for _, v := range values {
		total += v
	}
	return total
}

func ProjectNextExDate(dates []civil.Date) civil.Date {
	if len(dates) < 2 {
		return civil.Date{}
	}

	slices.SortFunc(dates, func(a, b civil.Date) int {
		if a.Before(b) {
			return -1
		}
		if a.After(b) {
			return 1
		}
		return 0
	})

	var intervals []int

	for i := 1; i < len(dates); i++ {
		days := dates[i].DaysSince(dates[i-1])

		intervals = append(intervals, int(days))
	}

	slices.Sort(intervals)

	median := intervals[len(intervals)/2]

	lastDate := dates[len(dates)-1]

	return lastDate.AddDays(median)
}

func Average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	var total float64
	for _, v := range values {
		total += v
	}

	return total / float64(len(values))
}
