//go:build desktop

package main

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ai-doubao/Portis-Go/internal/approval"
	"github.com/ai-doubao/Portis-Go/internal/config"
	"github.com/ai-doubao/Portis-Go/internal/ipc"
	"github.com/ai-doubao/Portis-Go/internal/sshrun"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailWindows "github.com/wailsapp/wails/v2/pkg/options/windows"
	"golang.org/x/sys/windows"
)

//go:embed all:frontend/dist
var web embed.FS

var version = "dev"

func main() {
	if err := start(); err != nil {
		text, _ := windows.UTF16PtrFromString(err.Error())
		title, _ := windows.UTF16PtrFromString("Portis Desktop")
		windows.MessageBox(0, text, title, windows.MB_OK|windows.MB_ICONERROR)
		os.Exit(1)
	}
}

func start() error {
	dir, err := config.Directory()
	if err != nil {
		return err
	}
	store, err := config.Open(filepath.Join(dir, "settings.json"))
	if err != nil {
		return err
	}
	ssh, err := sshrun.New()
	if err != nil {
		return err
	}
	trust := filepath.Join(dir, "known_hosts")
	if info, err := os.Stat(trust); err == nil && info.Mode().IsRegular() {
		ssh, err = ssh.WithKnownHostsFile(trust)
		if err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return errors.New("could not open the Portis known_hosts file")
	}
	manager := approval.New(store, ssh)
	defer manager.Close()
	pipe, err := ipc.Listen(manager)
	if err != nil {
		return err
	}
	defer pipe.Close()
	assets, err := fs.Sub(web, "frontend/dist")
	if err != nil {
		return errors.New("could not open the desktop assets")
	}
	app := &App{store: store, manager: manager}
	if err := wails.Run(&options.App{
		Title: "Portis Desktop", Width: 1040, Height: 760, MinWidth: 740, MinHeight: 600,
		BackgroundColour: options.NewRGB(247, 247, 245),
		AssetServer:      &assetserver.Options{Assets: assets},
		DragAndDrop:      &options.DragAndDrop{DisableWebViewDrop: true},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
		Windows:          &wailWindows.Options{WebviewUserDataPath: filepath.Join(dir, "WebView")},
	}); err != nil {
		return errors.New("could not start Portis Desktop; check that Microsoft Edge WebView2 Runtime is installed")
	}
	return nil
}
