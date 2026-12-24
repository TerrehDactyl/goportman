package main

import (
	"goportman/internal/database"
	"log"
	"os"

	_ "embed"

	"cogentcore.org/core/core"
	"cogentcore.org/core/icons"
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
	glfw.InitHint(glfw.PlatformHint, int(glfw.PlatformX11))
	core.AppIcon = appIcon

	db, err := database.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	client, err := newAlpacaClient(db)
	if err != nil {
		log.Fatal(err)
	}

	app := NewApp(db, client)
	app.Run()
}

func newAlpacaClient(db *database.DB) (*database.Alpaca, error) {
	tickers, err := db.GetTickers()
	if err != nil {
		return nil, err
	}

	return &database.Alpaca{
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
	}, nil
}
