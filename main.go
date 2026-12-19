package main

import (
	"context"
	"embed"
	"log"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata" // time zones work even without system zoneinfo

	"malawy-qraan/internal/adhan"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	// Headless mode for systemd: adhan + notifications only, no window.
	for _, a := range os.Args[1:] {
		if a == "--daemon" {
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			adhan.Run(ctx, nil)
			return
		}
	}

	app := NewApp()
	err := wails.Run(&options.App{
		Title:     "ملاوي قرآن",
		Width:     1180,
		Height:    800,
		MinWidth:  820,
		MinHeight: 560,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 14, G: 26, B: 53, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
		Linux: &linux.Options{
			ProgramName: "malawy-qraan",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
