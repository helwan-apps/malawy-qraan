package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	_ "time/tzdata" // time zones work even without system zoneinfo

	"malawy-qraan/internal/config"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend
var assets embed.FS

// setupLog sends the standard logger to a file in the config folder (kept under about 1 MB).
func setupLog() {
	p := filepath.Join(config.Dir(), "malawy-qraan.log")
	if st, err := os.Stat(p); err == nil && st.Size() > 1<<20 {
		_ = os.Rename(p, p+".old")
	}
	if f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
		log.SetOutput(f)
	}
}

func main() {
	setupLog()
	log.Printf("start %s args=%v", appVersion, os.Args[1:])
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
