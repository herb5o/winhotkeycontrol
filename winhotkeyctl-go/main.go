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
	app := newApp()
	err := wails.Run(&options.App{
		Title: "winhotkeyctl · Windows 快捷键禁用工具",
		Width: 1050, Height: 760, MinWidth: 700, MinHeight: 560,
		AssetServer: &assetserver.Options{Assets: assets},
		Windows:     &windows.Options{DisablePinchZoom: true},
		OnStartup:   app.startup,
		Bind:        []interface{}{app},
	})
	if err != nil {
		log.Print(err)
	}
}
