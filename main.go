// Command mygo-go-intl opens a multilingual skateboard shop.
package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// appIcon gives development builds the same mark as the packaged app.
//
//go:embed assets/kickturn.png
var appIcon []byte

// boardSheet contains three horizontal product photos, in catalog order.
//
//go:embed assets/boards.png
var boardSheet []byte

// main opens a single window drawn entirely by the MyGo UI toolkit.
func main() {
	shop, err := newShop()
	if err != nil {
		log.Fatal(err)
	}
	mygo.App.WhenReady(func() {
		if err := mygo.App.Dock.SetIcon(appIcon); err != nil {
			log.Printf("set application icon: %v", err)
		}
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Kickturn", Width: 1100, Height: 780,
			MinWidth: 680, MinHeight: 580,
			Content: ui.View(shop.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
