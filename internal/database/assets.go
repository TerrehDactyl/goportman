package database

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"cloud.google.com/go/civil"
	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/tree"
	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
)

type Alpaca struct {
	Assets     map[string]Asset
	Market     *marketdata.Client
	Trading    *alpaca.Client
	AllSymbols map[string]string
}

type Asset struct {
	Symbol          string
	Name            string `table:"-"`
	Price           float64
	Shares          float64
	Goal            float64
	CurrentValue    float64 `label:"Value"`
	RemainingShares float64 `label:"Remaining"`
	RemainingCost   float64 `label:"Cost"`
	Dividends       Dividend
}

type Dividend struct {
	NextPayDate             civil.Date
	LastPayDate             civil.Date
	LastExDate              civil.Date
	NextExDate              civil.Date
	NextProjectedExDate     civil.Date
	AveragePayout           float64
	AverageYieldPerDividend float64
	AnnualYield             float64
	Payouts                 []float64
	ExDates                 []civil.Date
}

type AssetEdit struct {
	Shares float64
	Goal   float64
}

type CivilDateField struct {
	core.Frame
	Date *civil.Date
}

func (d *Dividend) FieldWidget(field string) core.Value {
	var date *civil.Date

	switch field {
	case "NextPayDate":
		date = &d.NextPayDate
	case "LastPayDate":
		date = &d.LastPayDate
	case "LastExDate":
		date = &d.LastExDate
	case "NextExDate":
		date = &d.NextExDate
	case "NextProjectedExDate":
		date = &d.NextProjectedExDate
	default:
		return nil
	}

	w := tree.New[CivilDateField]()
	w.Date = date
	return w
}

func (d *CivilDateField) WidgetValue() any {
	return d.Date
}

func (d *CivilDateField) Init() {
	d.Frame.Init()

	d.Maker(func(p *tree.Plan) {
		tree.Add(p, func(tf *core.TextField) {
			tf.SetPlaceholder("YYYY-MM-DD")

			if *d.Date != (civil.Date{}) {
				tf.SetText(d.Date.String())
			}

			tf.OnChange(func(e events.Event) {
				if tf.Text() == "" {
					*d.Date = civil.Date{}
				} else {
					date, err := civil.ParseDate(tf.Text())
					if err != nil {
						return
					}
					*d.Date = date
				}

				d.SendChange(e)
			})
		})
	})
}

func init() {
	core.AddValueType[civil.Date, CivilDateField]()
}

func (d Dividend) MarshalJSON() ([]byte, error) {
	type Alias Dividend

	return json.Marshal(&struct {
		NextPayDate         string `json:"NextPayDate"`
		LastPayDate         string `json:"LastPayDate"`
		LastExDate          string `json:"LastExDate"`
		NextExDate          string `json:"NextExDate"`
		NextProjectedExDate string `json:"NextProjectedExDate"`
		*Alias
	}{
		NextPayDate:         dateString(d.NextPayDate),
		LastPayDate:         dateString(d.LastPayDate),
		LastExDate:          dateString(d.LastExDate),
		NextExDate:          dateString(d.NextExDate),
		NextProjectedExDate: dateString(d.NextProjectedExDate),
		Alias:               (*Alias)(&d),
	})
}

func (d *Dividend) UnmarshalJSON(data []byte) error {
	type Alias Dividend

	aux := struct {
		NextPayDate         string   `json:"NextPayDate"`
		LastPayDate         string   `json:"LastPayDate"`
		LastExDate          string   `json:"LastExDate"`
		NextExDate          string   `json:"NextExDate"`
		NextProjectedExDate string   `json:"NextProjectedExDate"`
		ExDates             []string `json:"ExDates"`
		*Alias
	}{
		Alias: (*Alias)(d),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	var err error

	if d.NextPayDate, err = parseDate(aux.NextPayDate); err != nil {
		return err
	}
	if d.LastPayDate, err = parseDate(aux.LastPayDate); err != nil {
		return err
	}
	if d.LastExDate, err = parseDate(aux.LastExDate); err != nil {
		return err
	}
	if d.NextExDate, err = parseDate(aux.NextExDate); err != nil {
		return err
	}
	if d.NextProjectedExDate, err = parseDate(aux.NextProjectedExDate); err != nil {
		return err
	}

	d.ExDates = make([]civil.Date, 0, len(aux.ExDates))
	for _, date := range aux.ExDates {
		parsed, err := parseDate(date)
		if err != nil {
			return err
		}
		d.ExDates = append(d.ExDates, parsed)
	}

	return nil
}

func parseDate(s string) (civil.Date, error) {
	if s == "" || s == "0000-00-00" {
		return civil.Date{}, nil
	}

	return civil.ParseDate(s)
}

func dateString(d civil.Date) string {
	if !d.IsValid() {
		return ""
	}
	return d.String()
}

func (a *Alpaca) GetAssetData() error {
	if len(a.Assets) == 0 {
		return nil
	}

	// should only have to do this once at startup
	if len(a.AllSymbols) == 0 {
		allAssets, err := a.Trading.GetAssets(alpaca.GetAssetsRequest{
			Status: "active",
		})
		if err != nil {
			return err
		}

		for _, asset := range allAssets {
			a.AllSymbols[asset.Symbol] = asset.Name
		}
	}

	// get a 1 year range around today's date, we will use this to
	// determine the frequency of dividends and estimate the next exdate
	end := civil.DateOf(time.Now().AddDate(1, 0, 0))
	start := civil.DateOf(time.Now().AddDate(-1, 0, 0))

	var symbols []string
	divs := make(map[string]Dividend, len(a.Assets))

	for _, s := range a.Assets {
		symbols = append(symbols, s.Symbol)
		divs[s.Symbol] = Dividend{}
		// if we don't have a name for the asset, get the name
		if s.Name == "" {
			ticker := a.Assets[s.Symbol]
			ticker.Name = a.AllSymbols[s.Symbol]
			a.Assets[s.Symbol] = ticker
		}
	}

	actions, err := a.Market.GetCorporateActions(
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

	for _, d := range actions.CashDividends {
		dividend := divs[d.Symbol]
		dividend.ExDates = append(dividend.ExDates, d.ExDate)
		// Store the dividend amount.
		dividend.Payouts = append(dividend.Payouts, d.Rate)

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

	// get latest trade prices
	trades, err := a.Market.GetLatestTrades(symbols,
		marketdata.GetLatestTradeRequest{})

	// write them back to the tickers
	for symbol, dividend := range divs {
		ticker := a.Assets[symbol]
		dividend.AveragePayout = Average(dividend.Payouts)
		ticker.Price = trades[symbol].Price
		ticker.RemainingShares = max(ticker.Goal-ticker.Shares, 0)
		ticker.RemainingCost = max(ticker.RemainingShares*ticker.Price, 0)
		ticker.CurrentValue = ticker.Shares * ticker.Price
		dividend.AverageYieldPerDividend = (dividend.AveragePayout / ticker.Price) * 100
		dividend.AnnualYield = Sum(dividend.Payouts) / ticker.Price * 100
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
