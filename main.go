package main

import (
	"context"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"agnes-client/auth"

	"github.com/getlantern/systray"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

var logFile string

func debugLog(msg string) {
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(fmt.Sprintf("[%s] %s\n", time.Now().Format("15:04:05.000"), msg))
}

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var iconBytes []byte

var globalCtx context.Context

func main() {
	logFile = filepath.Join(os.TempDir(), "agnes-client-debug.log")
	os.Remove(logFile)
	debugLog("=== App starting ===")

	// Check if launched via agnes:// protocol
	protocolArg := ""
	if len(os.Args) > 1 {
		arg := os.Args[1]
		if strings.HasPrefix(arg, auth.ProtocolScheme+"://") {
			protocolArg = arg
			debugLog(fmt.Sprintf("Protocol callback detected: %s", auth.RedactCallbackURL(protocolArg)))
		}
	}

	// Single-instance check: try TCP first, then signal file
	lockFile := os.TempDir() + `\agnes-client.lock`
	if protocolArg != "" {
		// Try to send via TCP to existing instance
		debugLog("Attempting TCP send to running instance...")
		tcpErr := auth.SendToTCPServer(protocolArg)
		if tcpErr == nil {
			debugLog("TCP send SUCCESS - exiting second instance")
			fmt.Println("Sent callback to running instance via TCP")
			return
		}
		debugLog(fmt.Sprintf("TCP send FAILED: %v", tcpErr))
		// TCP not available, check file lock
		if _, err := os.Stat(lockFile); err == nil {
			debugLog("Lock file exists, writing signal file")
			// Fallback: write signal file
			auth.WriteCallbackSignal(protocolArg)
			debugLog("Signal file written, exiting")
			return
		}
		debugLog("No lock file - first instance, starting normally")
	}
	os.WriteFile(lockFile, []byte("1"), 0600)
	defer os.Remove(lockFile)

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

	runErr := wails.Run(&options.App{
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
			debugLog("Wails OnStartup - app fully initialized")
			app.startup(ctx)

			// Start TCP server to receive callbacks from other instances
			auth.StartTCPServer(func(url string) {
				debugLog(fmt.Sprintf("TCP callback received: %s", auth.RedactCallbackURL(url)))
				app.oauthManager.HandleCallbackURL(url)
				debugLog("HandleCallbackURL called")
			})

			// Cleanup old login profiles
			auth.CleanupOldProfiles()
			debugLog("Old profiles cleaned up")

			// Handle protocol callback from command-line argument
			if protocolArg != "" {
				debugLog(fmt.Sprintf("Processing protocol arg in OnStartup: %s", auth.RedactCallbackURL(protocolArg)))
				go func() {
					time.Sleep(500 * time.Millisecond)
					debugLog("Calling HandleCallbackURL for protocol arg")
					app.oauthManager.HandleCallbackURL(protocolArg)
					debugLog("HandleCallbackURL for protocol arg completed")
				}()
			}
			debugLog("OnStartup complete")
		},
		Bind: []interface{}{
			app,
		},
	})

	if runErr != nil {
		println("Error:", runErr.Error())
	}
}
