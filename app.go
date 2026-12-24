package main

import (
	"fmt"
	"goportman/internal/database"
	"log"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/civil"
	"cogentcore.org/core/colors"
	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/icons"
	"cogentcore.org/core/styles"
	"cogentcore.org/core/text/rich"
)

type App struct {
	DB     *database.DB // Actual type returned by database.Open()
	Client *database.Alpaca
}

type PortfolioView struct {
	App *App

	Toolbar    *core.Frame
	Table      *core.Table
	TotalLabel *core.Text

	Rows []AssetRow
}

func NewApp(db *database.DB, client *database.Alpaca) *App {
	return &App{
		DB:     db,
		Client: client,
	}
}

func (a *App) Run() {
	body := core.NewBody("GoPortman")

	NewPortfolioView(body, a)

	body.RunMainWindow()
}

func NewPortfolioView(parent core.Widget, app *App) *PortfolioView {
	v := &PortfolioView{
		App: app,
	}

	v.Toolbar = core.NewFrame(parent)
	v.Table = core.NewTable(parent)

	v.setupToolbar()
	v.setupTable()
	v.updateView()

	go v.refreshBackground()

	return v
}

func (v *PortfolioView) setupToolbar() {
	v.Toolbar.Styler(func(s *styles.Style) {
		s.Direction = styles.Row
		s.Grow.Set(1, 0) // Fill available width.
		// s.Font.Weight = rich.Bold
	})

	// Add ticker button.
	bt := core.NewButton(v.Toolbar).SetIcon(icons.Add)
	bt.OnClick(func(e events.Event) {
		v.addTickerDialog(bt)
	})

	// Refresh button.
	refresh := core.NewButton(v.Toolbar).SetIcon(icons.Refresh)
	refresh.SetTooltip("Refresh asset data")
	refresh.OnClick(func(e events.Event) {
		go v.Refresh()
	})

	// Portfolio total.
	core.NewStretch(v.Toolbar)

	v.TotalLabel = core.NewText(v.Toolbar).SetType(core.TextTitleLarge)
	v.TotalLabel.Styler(func(s *styles.Style) {
		s.Font.Weight = rich.Bold
	})
	v.TotalLabel.SetText("$0.00")
}

func (v *PortfolioView) addTickerDialog(parent core.Widget) {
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
			shares, err := strconv.ParseFloat(sf.Text(), 64)
			if err != nil {
				log.Printf("Unable to parse share value: %v", err)
				return
			}

			goal, err := strconv.ParseFloat(gf.Text(), 64)
			if err != nil {
				log.Printf("Unable to parse goal value: %v", err)
				return
			}

			asset := database.Asset{
				Symbol: strings.ToUpper(tf.Text()),
				Shares: shares,
				Goal:   goal,
			}

			v.App.Client.Assets[asset.Symbol] = asset

			if err := v.App.Client.GetAssetData(); err != nil {
				log.Printf("Error getting asset data: %v", err)
				return
			}

			if err := v.App.DB.UpdateTicker(
				v.App.Client.Assets[asset.Symbol],
			); err != nil {
				log.Printf("Error updating ticker in DB: %v", err)
				return
			}

			v.updateView()
		})
	})

	d.RunDialog(parent)
}

func (v *PortfolioView) setupTable() {
	rowType := reflect.TypeOf(AssetRow{})

	editCol := fieldIndex(rowType, "Edit")
	dividendsCol := fieldIndex(rowType, "Dividends")
	symbolCol := fieldIndex(rowType, "Symbol")

	v.Table.SetTableStyler(func(w core.Widget, s *styles.Style, row, col int) {
		if col == editCol {
			w.AsWidget().SetTooltip("Edit ticker")
			w.AsWidget().OnClick(func(e events.Event) {
				e.SetHandled()

				if row < 0 || row >= len(v.Rows) {
					return
				}

				editAssetDialog(v.Table, &v.Rows[row].Asset, func() {
					asset := v.Rows[row].Asset

					if err := v.App.DB.UpdateTicker(asset); err != nil {
						log.Printf("Error updating ticker: %v", err)
						return
					}

					v.App.Client.Assets[asset.Symbol] = asset
					v.updateView()
				})
			})
		}

		if col == symbolCol && row >= 0 && row < len(v.Rows) {
			w.AsWidget().SetTooltip(v.Rows[row].Name)
		}

		if col == dividendsCol && row >= 0 && row < len(v.Rows) {
			if hasUpcomingExDate(v.Rows[row]) {
				s.Background = colors.Scheme.Error.Base
				s.Color = colors.Scheme.Error.On
			}
		}

		w.AsWidget().Styles.Grow.X = 0
	})

	v.Table.SetSlice(&v.Rows)
	v.Table.SetReadOnly(true)

	v.Table.SetRowButton(icons.Delete, "Remove Ticker", func(item any) {
		row := item.(*AssetRow)
		asset := &row.Asset

		if err := v.App.DB.DeleteTicker(asset.Symbol); err != nil {
			log.Printf("Error deleting ticker: %v", err)
			return
		}

		delete(v.App.Client.Assets, asset.Symbol)
		v.updateView()
	})
}
func (v *PortfolioView) updateView() {
	v.Rows = loadRows(v.App.Client.Assets)

	var total float64
	for _, row := range v.Rows {
		total += row.CurrentValue
	}

	v.TotalLabel.SetText(fmt.Sprintf("$%.2f", total))
	v.TotalLabel.Update()
	v.Table.Update()
}

func (v *PortfolioView) Refresh() {
	if err := v.App.Client.GetAssetData(); err != nil {
		log.Printf("Error refreshing asset data: %v", err)
		return
	}

	for _, asset := range v.App.Client.Assets {
		if err := v.App.DB.UpdateTicker(asset); err != nil {
			log.Printf("Error saving %s: %v", asset.Symbol, err)
		}
	}

	v.Table.AsyncLock()
	defer v.Table.AsyncUnlock()

	v.updateView()
}

func (v *PortfolioView) refreshBackground() {
	v.Refresh()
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
