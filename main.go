package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:  "Pumptronics",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent:              false,
			WindowIsTranslucent:               false,
			WebviewGpuIsDisabled:              true,
			Theme:                             windows.SystemDefault,
			WebviewUserDataPath:               "",
			ZoomFactor:                        1.0,
			IsZoomControlEnabled:              false,
			DisableFramelessWindowDecorations: false,
		},
	})

	if err != nil {
		logPath := filepath.Join(os.TempDir(), "pumptronics_error.log")
		os.WriteFile(logPath, []byte(fmt.Sprintf("Pumptronics failed to start:\n%v\n", err)), 0644)
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	}
}
