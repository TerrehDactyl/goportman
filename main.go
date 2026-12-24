package main

import (
	"fmt"
	"goportman/internal/database"
	"log"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "embed"

	"cloud.google.com/go/civil"
	"cogentcore.org/core/colors"
	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/icons"
	"cogentcore.org/core/styles"
	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
	"github.com/cogentcore/glfw4/v3.4/glfw"
)

var (
	mApiKey    = os.Getenv("ALPACA_API_KEY")
	mApiSecret = os.Getenv("ALPACA_API_SECRET")
	//go:embed gpm.svg
	appIcon string
)

type AssetRow struct {
	Edit icons.Icon `label:" "`
	database.Asset
}

func main() {
	// Force X11 because Wayland has resize issues.
	glfw.InitHint(glfw.PlatformHint, int(glfw.PlatformX11))
	core.AppIcon = appIcon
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

	b := core.NewBody("GoPortman")
	toolbar := core.NewFrame(b)
	toolbar.Styler(func(s *styles.Style) {
		s.Direction = styles.Row
	})
	var table *core.Table
	var rows []AssetRow

	// Add ticker button.
	bt := core.NewButton(toolbar).SetIcon(icons.Add)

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
	// Refresh from the main map.
	core.NewButton(toolbar).
		SetIcon(icons.Refresh).
		OnClick(func(e events.Event) {
			err := client.GetAssetData()
			if err != nil {
				log.Printf("Error refreshing asset data: %v", err)
				return
			}

			rows = loadRows(client.Assets)

			table.Update()
		})

	rows = loadRows(client.Assets)

	table = core.NewTable(b)
	editCol := fieldIndex(reflect.TypeOf(AssetRow{}), "Edit")
	dividendsCol := fieldIndex(reflect.TypeOf(AssetRow{}), "Dividends")
	fmt.Printf("dividends col: %d\n", dividendsCol)
	// dividendsCol := 8
	symbolCol := fieldIndex(reflect.TypeOf(AssetRow{}), "Symbol")
	fmt.Printf("symbolCol: %d\n", symbolCol)

	table.SetTableStyler(func(w core.Widget, s *styles.Style, row, col int) {
		if col == editCol {
			w.AsWidget().SetTooltip("Edit ticker")
			w.AsWidget().OnClick(func(e events.Event) {
				e.SetHandled()

				if row >= 0 && row < len(rows) {
					editAssetDialog(table, &rows[row].Asset, func() {
						// Save to SQLite.
						db.UpdateTicker(rows[row].Asset)
						client.Assets[rows[row].Asset.Symbol] = rows[row].Asset

						// Rebuild rows and refresh the table.
						rows = loadRows(client.Assets)
						// table.SetSlice(&rows)
						table.Update()
					})
				}
			})
		}

		if col == symbolCol && row >= 0 && row < len(rows) {
			w.AsWidget().SetTooltip(rows[row].Name)
		}

		wb := w.AsWidget()
		wb.Styles.Grow.X = 0

		if col == dividendsCol && row >= 0 && row < len(rows) {
			if hasUpcomingExDate(rows[row]) {
				s.Background = colors.Scheme.Error.Base
				s.Color = colors.Scheme.Error.On
			}
		}

	})

	table.SetSlice(&rows)
	table.SetReadOnly(true)
	table.SetRowButton(icons.Delete, "Remove Ticker", func(item any) {
		asset := item.(*database.Asset)
		db.DeleteTicker(asset.Symbol)
		delete(client.Assets, asset.Symbol)
		rows = loadRows(client.Assets)
		table.Update()
	})

	go func() {
		// Refresh data from Alpaca.
		err := client.GetAssetData()
		if err != nil {
			log.Printf("Error refreshing asset data: %v", err)
			return
		}

		// Save refreshed data to SQLite.
		for _, asset := range client.Assets {
			if err := db.UpdateTicker(asset); err != nil {
				log.Printf("Error updating %s: %v", asset.Symbol, err)
			}
		}

		// Update the table.
		table.AsyncLock()

		rows = loadRows(client.Assets)
		table.Update()

		table.AsyncUnlock()
	}()

	b.RunMainWindow()
}

func editAssetDialog(parent core.Widget, asset *database.Asset, onSave func()) {
	edit := database.AssetEdit{
		Shares: asset.Shares,
		Goal:   asset.Goal,
	}

	d := core.NewBody("Edit Asset")
	core.NewForm(d).SetStruct(&edit)

	d.AddBottomBar(func(bar *core.Frame) {
		d.AddCancel(bar)

		d.AddOK(bar).SetText("Save").OnClick(func(e events.Event) {
			e.SetHandled()

			asset.Shares = edit.Shares
			asset.Goal = edit.Goal

			onSave()
			d.Close()
		})
	})

	d.RunDialog(parent)
}

func loadRows(tickers map[string]database.Asset) []AssetRow {
	rows := make([]AssetRow, 0, len(tickers))

	for _, asset := range tickers {
		rows = append(rows, AssetRow{
			Edit:  icons.EditFill,
			Asset: asset,
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i].Symbol < rows[j].Symbol
	})

	return rows
}

func fieldIndex(t reflect.Type, name string) int {
	index := 0

	for _, field := range reflect.VisibleFields(t) {
		if field.Anonymous {
			continue
		}

		if field.Name == name {
			return index
		}

		if field.Tag.Get("table") != "-" {
			index++
		}
	}

	return -1
}

// Returns true if either the confirmed or projected ex-date
// is between today and 30 days from today.
func hasUpcomingExDate(asset AssetRow) bool {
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
