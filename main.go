package main

import (
	"context"
	"embed"

	"github.com/getlantern/systray"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var iconBytes []byte

var globalCtx context.Context

func main() {
	app := NewApp()

	go func() {
		systray.Run(func() {
			systray.SetIcon(iconBytes)
			systray.SetTooltip("Agnes Client")

			mShow := systray.AddMenuItem("显示窗口", "显示主窗口")
			systray.AddSeparator()
			mQuit := systray.AddMenuItem("退出", "退出程序")

			for {
				select {
				case <-mShow.ClickedCh:
					if globalCtx != nil {
						wailsRuntime.WindowShow(globalCtx)
					}
				case <-mQuit.ClickedCh:
					if globalCtx != nil {
						wailsRuntime.Quit(globalCtx)
					} else {
						return
					}
				}
			}
		}, func() {})
	}()

	err := wails.Run(&options.App{
		Title:             "agnes-client",
		Width:             960,
		Height:            620,
		HideWindowOnClose: true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup: func(ctx context.Context) {
			globalCtx = ctx
			app.startup(ctx)
		},
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
