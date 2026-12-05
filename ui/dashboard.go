package ui

import (
	"fmt"
	"goportman/internal/market"
	"log"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func NewDashboard(tickers market.TickerData) fyne.CanvasObject {
	err := tickers.GetDividendData()
	if err != nil {
		log.Fatalf("Error getting dividend data: %v", err)
	}
	headers := []string{
		"Symbol",
		"Shares",
		"Goal",
		"Remaining",
		"Current Value",
		"Price",
		"Annual Yield",
		"Average Payout",
		"Yield Per Period",
		"Last Pay Date",
		"Next Pay Date",
		"Last Ex Date",
		"Next Ex Date",
		"Next Projected Ex Date",
	}
	symbols := make([]string, 0, len(tickers.Tickers))
	for symbol := range tickers.Tickers {
		symbols = append(symbols, symbol)
	}

	slices.Sort(symbols)

	table := widget.NewTable(
		func() (int, int) {
			return len(tickers.Tickers) + 1, len(headers)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("Template")
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)

			if id.Row == 0 {
				label.TextStyle = fyne.TextStyle{Bold: true}
				label.SetText(headers[id.Col])
				return
			}

			ticker := tickers.Tickers[symbols[id.Row-1]]

			switch id.Col {
			case 0:
				label.SetText(ticker.Symbol)
			case 1:
				label.SetText(fmt.Sprintf("%.2f", ticker.Holdings.Shares))
			case 2:
				label.SetText(fmt.Sprintf("%.2f", ticker.Holdings.Goal))
			case 3:
				label.SetText(fmt.Sprintf("%.2f",
					ticker.Holdings.Goal-ticker.Holdings.Shares))
			case 4:
				label.SetText(fmt.Sprintf("$%.2f",
					ticker.Holdings.Shares*ticker.Price))
			case 5:
				label.SetText(fmt.Sprintf("$%.2f", ticker.Price))
			case 6:
				label.SetText(fmt.Sprintf("%.2f%%", ticker.Dividends.AvgAnnualYield))
			case 7:
				label.SetText(fmt.Sprintf("$%.2f", ticker.Dividends.AvgPayout))
			case 8:
				label.SetText(fmt.Sprintf("%.2f%%", ticker.Dividends.AvgYieldPerDiv))
			case 9:
				label.SetText(fmt.Sprintf("%s", ticker.Dividends.LastPayDate))
			case 10:
				label.SetText(fmt.Sprintf("%s", ticker.Dividends.NextPayDate))
			case 11:
				label.SetText(fmt.Sprintf("%s", ticker.Dividends.LastExDate))
			case 12:
				label.SetText(fmt.Sprintf("%s", ticker.Dividends.NextExDate))
			case 13:
				label.SetText(fmt.Sprintf("%s", ticker.Dividends.NextProjectedExDate))
			}
			label.Alignment = fyne.TextAlignCenter
		},
	)

	for col, header := range headers {
		width := fyne.MeasureText(
			header,
			theme.TextSize(),
			fyne.TextStyle{Bold: true},
		).Width

		table.SetColumnWidth(col, width+16)
	}

	return container.NewBorder(
		widget.NewLabel("Portfolio"),
		nil,
		nil,
		nil,
		table,
	)
}
