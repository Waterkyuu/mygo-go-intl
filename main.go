// Command mygo-go-intl opens a multilingual skateboard shop.
package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/egoist/mygo"
)

// assets contains the entire storefront so the demo can run offline.
//
//go:embed web
var assets embed.FS

// appIcon gives development builds the same mark as the packaged app.
//
//go:embed assets/kickturn.png
var appIcon []byte

// main wires the local WebView to the Go rendering service.
func main() {
	shop, err := newShop()
	if err != nil {
		log.Fatal(err)
	}
	frontend, err := fs.Sub(assets, "web")
	if err != nil {
		log.Fatal(err)
	}
	mygo.SetFrontend(frontend)
	mygo.Bind(shop)
	mygo.App.WhenReady(func() {
		if err := mygo.App.Dock.SetIcon(appIcon); err != nil {
			log.Printf("set application icon: %v", err)
		}
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Kickturn", Width: 1100, Height: 780,
			MinWidth: 680, MinHeight: 580, URL: "/",
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
