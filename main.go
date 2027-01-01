package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	settings := NewSettingsService()
	downloads := NewDownloadService(settings.cfg)
	libraries := NewLibraryService(settings.cfg)
	rules := NewRulesService()

	app := application.New(application.Options{
		Name:        "Q2MFetch",
		Description: "Bilibili downloader and music library",
		Services: []application.Service{
			application.NewService(&AppService{}),
			application.NewService(settings),
			application.NewService(&ParseService{cfg: settings.cfg}),
			application.NewService(downloads),
			application.NewService(libraries),
			application.NewService(rules),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	settings.setApp(app)
	downloads.setApp(app)
	libraries.setApp(app)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Q2MFetch",
		Width:            1180,
		Height:           760,
		MinWidth:         980,
		MinHeight:        640,
		BackgroundColour: application.NewRGB(15, 17, 23),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
