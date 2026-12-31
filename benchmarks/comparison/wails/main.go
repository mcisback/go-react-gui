package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed index.html
var assets embed.FS

func main() {
	app := application.New(application.Options{Name: "Counter", Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)}})
	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Counter", Width: 800, Height: 600, URL: "/"})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
