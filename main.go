package main

import (
	"embed"
	"log"
	"os"
	_ "time/tzdata" // time zones work even without system zoneinfo

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	// Background mode: tray icon + automatic adhan, no window.
	for _, a := range os.Args[1:] {
		if a == "--daemon" {
			runDaemon()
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
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "org.malawy.qraan",
			OnSecondInstanceLaunch: func(_ options.SecondInstanceData) {
				if app.ctx != nil {
					wr.WindowUnminimise(app.ctx)
					wr.WindowShow(app.ctx)
				}
			},
		},
		Linux: &linux.Options{
			ProgramName: "malawy-qraan",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
