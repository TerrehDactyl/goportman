package main

import (
	"goportman/internal/database"
	"log"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/civil"
	"cogentcore.org/core/colors"
	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/styles"
	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
	"github.com/cogentcore/glfw4/v3.4/glfw"
)

var (
	mApiKey    = os.Getenv("ALPACA_API_KEY")
	mApiSecret = os.Getenv("ALPACA_API_SECRET")
)

func main() {
	// Force X11 because Wayland has resize issues.
	glfw.InitHint(glfw.PlatformHint, int(glfw.PlatformX11))

	db, err := database.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	tickers, err := db.GetTickers()
	if err != nil {
		log.Fatalf("Error getting ticker data from db: %v", err)
	}

	client := database.Alpaca{
		Market: marketdata.NewClient(marketdata.ClientOpts{
			APIKey:    mApiKey,
			APISecret: mApiSecret,
		}),
		Trading: alpaca.NewClient(alpaca.ClientOpts{
			APIKey:    mApiKey,
			APISecret: mApiSecret,
			BaseURL:   "https://paper-api.alpaca.markets",
		}),
		Assets:     tickers,
		AllSymbols: make(map[string]string),
	}

	err = client.GetAssetData()
	if err != nil {
		log.Fatalf("Error getting asset data: %v", err)
	}

	b := core.NewBody("GoPortman")

	var table *core.WidgetBase
	var rows []database.Asset

	// Add ticker button.
	bt := core.NewButton(b).SetText("+")

	bt.OnClick(func(e events.Event) {
		d := core.NewBody("Add Ticker")

		core.NewText(d).
			SetType(core.TextTitleMedium).
			SetText("Ticker")

		tf := core.NewTextField(d)

		core.NewText(d).
			SetType(core.TextTitleMedium).
			SetText("Shares")

		sf := core.NewTextField(d)

		core.NewText(d).
			SetType(core.TextTitleMedium).
			SetText("Goal")

		gf := core.NewTextField(d)

		d.AddBottomBar(func(bar *core.Frame) {
			d.AddCancel(bar)

			d.AddOK(bar).OnClick(func(e events.Event) {
				fsf, err := strconv.ParseFloat(sf.Text(), 64)
				if err != nil {
					log.Printf("ERROR: unable to parse Share Value: %v", err)
					return
				}

				fgf, err := strconv.ParseFloat(gf.Text(), 64)
				if err != nil {
					log.Printf("ERROR: unable to parse Goal Value: %v", err)
					return
				}

				t := database.Asset{
					Symbol: strings.ToUpper(tf.Text()),
					Shares: fsf,
					Goal:   fgf,
				}

				client.Assets[t.Symbol] = t

				err = client.GetAssetData()
				if err != nil {
					log.Printf("Error getting asset data: %v", err)
					return
				}

				err = db.UpdateTicker(client.Assets[t.Symbol])
				if err != nil {
					log.Printf("Error updating ticker in db: %v", err)
				}

				rows = loadRows(client.Assets)
				table.Update()
			})
		})

		d.RunDialog(bt)
	})

	rows = loadRows(client.Assets)
	dividendsCol := fieldIndex(reflect.TypeOf(database.Asset{}), "Dividends")

	table = core.NewTable(b).
		SetTableStyler(func(w core.Widget, s *styles.Style, row, col int) {
			if col != dividendsCol || row < 0 || row >= len(rows) {
				return
			}

			if hasUpcomingExDate(rows[row]) {
				s.Background = colors.Scheme.Error.Base
				s.Color = colors.Scheme.Error.On
			}
		}).
		SetSlice(&rows).
		SetReadOnly(true)

	// Refresh from the main map.
	core.NewButton(b).
		SetText("Refresh").
		OnClick(func(e events.Event) {
			err := client.GetAssetData()
			if err != nil {
				log.Printf("Error refreshing asset data: %v", err)
				return
			}

			rows = loadRows(client.Assets)
			table.Update()
		})

	b.RunMainWindow()
}

func loadRows(tickers map[string]database.Asset) []database.Asset {
	rows := make([]database.Asset, 0, len(tickers))

	for _, ticker := range tickers {
		rows = append(rows, ticker)
	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i].Symbol < rows[j].Symbol
	})

	return rows
}

func fieldIndex(t reflect.Type, name string) int {
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Name == name {
			return i
		}
	}
	return -1
}

// Returns true if either the confirmed or projected ex-date
// is between today and 30 days from today.
func hasUpcomingExDate(asset database.Asset) bool {
	today := civil.DateOf(time.Now())
	cutoff := today.AddDays(30)

	return isUpcoming(asset.Dividends.NextExDate, today, cutoff) ||
		isUpcoming(asset.Dividends.NextProjectedExDate, today, cutoff)
}

func isUpcoming(date, today, cutoff civil.Date) bool {
	return date.IsValid() &&
		date.Compare(today) >= 0 &&
		date.Compare(cutoff) <= 0
}
