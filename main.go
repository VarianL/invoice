package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Create an instance of the app structure
	app := NewApp()

	// Create application with options
	err := wails.Run(&options.App{
			Title:  "全电发票明细提取工具",
			Width:  1100,
			Height: 720,
			AssetServer: &assetserver.Options{
				Assets: assets,
			},
			// 开启原生文件拖拽支持
			DragAndDrop: &options.DragAndDrop{
				EnableFileDrop:     true,
				DisableWebViewDrop: true, // 防止浏览器直接打开拖入的 PDF/XML
				CSSDropProperty:    "--wails-drop-target",
				CSSDropValue:       "drop",
			},
			OnStartup: app.startup,
			Bind: []interface{}{
				app,
			},
		})

	if err != nil {
		println("Error:", err.Error())
	}
}
