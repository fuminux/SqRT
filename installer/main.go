package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewSetupApp()

	err := wails.Run(&options.App{
		Title:         "SqRT Setup",
		Width:         620,
		Height:        548,
		DisableResize: true,
		Frameless:     true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 16, G: 20, B: 23, A: 255},
		OnStartup:        app.startup,
		Bind: []any{
			app,
		},
		Windows: &windows.Options{
			DisableFramelessWindowDecorations: false,
			Theme:                             windows.SystemDefault,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
