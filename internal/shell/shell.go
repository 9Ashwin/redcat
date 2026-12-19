// Package shell is the only package allowed to import MyGo. It opens the
// WebView window and points it at the framework-free loopback host.
package shell

import (
	"fmt"
	"os"

	"github.com/egoist/mygo"

	"github.com/9Ashwin/redcat/internal/host"
	"github.com/9Ashwin/redcat/internal/updater"
	webdist "github.com/9Ashwin/redcat/web"
)

const (
	devHostAddr = "127.0.0.1:7788"

	windowWidth  = 1440
	windowHeight = 900
	minWidth     = 1080
	minHeight    = 720
)

func Run() error {
	// mygo.IsDev is also true for a plain `go build`, where there is no Vite
	// server. `mygo dev` is the one that sets MYGO_ENV=development, so only
	// then use the Vite dev URL; everything else serves the embedded SPA.
	if mygo.IsDev() && os.Getenv("MYGO_ENV") == "development" {
		return runDev()
	}
	return runProd()
}

func runDev() error {
	// The Vite dev server proxies /api to this fixed address, so the page can
	// load from http://127.0.0.1:5173 without a token.
	running, err := host.Start(host.StartOptions{Addr: devHostAddr})
	if err != nil {
		return fmt.Errorf("start dev host: %w", err)
	}
	defer func() { _ = running.Close() }()

	mygo.App.WhenReady(func() { openWindow("/") })
	return mygo.App.Run()
}

func runProd() error {
	running, err := host.Start(host.StartOptions{
		Addr:    "127.0.0.1:0",
		Token:   host.NewToken(),
		Static:  webdist.Dist(),
		Updates: updater.NewService(host.Version).WithQuit(mygo.App.Quit),
	})
	if err != nil {
		return err
	}
	defer func() { _ = running.Close() }()

	mygo.App.WhenReady(func() { openWindow(running.URL) })
	return mygo.App.Run()
}

func openWindow(url string) {
	mygo.NewWindow(mygo.WindowOptions{
		Title:           "redcat · 小红猫",
		URL:             url,
		Width:           windowWidth,
		Height:          windowHeight,
		MinWidth:        minWidth,
		MinHeight:       minHeight,
		StateKey:        "main",
		BackgroundColor: "light-dark(#f7f6f3, #0f1012)",
	})
}
