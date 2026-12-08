package main

import (
	"goportman/internal/database"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"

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
		Client: marketdata.NewClient(marketdata.ClientOpts{
			APIKey:    mApiKey,
			APISecret: mApiSecret,
		}),
		Assets: tickers,
	}
	err = client.GetAssetData()
	if err != nil {
		log.Fatalf("Error getting asset data: %v", err)
	}

	b := core.NewBody("GoPortman")
	var table *core.WidgetBase
	var rows []database.Asset
	bt := core.NewButton(b).SetText("+")
	bt.OnClick(func(e events.Event) {
		d := core.NewBody("Add Ticker")
		core.NewText(d).SetType(core.TextTitleMedium).SetText("Ticker")
		tf := core.NewTextField(d)
		core.NewText(d).SetType(core.TextTitleMedium).SetText("Shares")
		sf := core.NewTextField(d)
		core.NewText(d).SetType(core.TextTitleMedium).SetText("Goal")
		gf := core.NewTextField(d)
		d.AddBottomBar(func(bar *core.Frame) {
			d.AddCancel(bar)
			d.AddOK(bar).OnClick(func(e events.Event) {
				fsf, err := strconv.ParseFloat(sf.Text(), 64)
				if err != nil {
					log.Printf("ERROR: unable to parse Share Value: %v", err)
				}
				fgf, err := strconv.ParseFloat(gf.Text(), 64)
				if err != nil {
					log.Printf("ERROR: unable to parse Goal Value: %v", err)
				}
				t := database.Asset{
					Symbol: strings.ToUpper(tf.Text()),
					Shares: fsf,
					Goal:   fgf,
				}
				client.Assets[t.Symbol] = t
				err = client.GetAssetData()
				if err != nil {
					log.Fatalf("Error getting asset data: %v", err)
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

	// Create the table.
	table = core.NewTable(b).
		SetSlice(&rows).
		SetReadOnly(true)

	// Refresh from the main map.
	core.NewButton(b).
		SetText("Refresh").
		OnClick(func(e events.Event) {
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
