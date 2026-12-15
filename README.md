<div align="center">
  <img src="./assets/kickturn.svg" alt="Kickturn" width="112" />
  <h1>Kickturn</h1>
  <p><strong>Three languages. One shopping bag.</strong></p>
  <p>A desktop skateboard shop built with <a href="https://github.com/egoist/mygo">MyGo</a> and <a href="https://github.com/Waterkyuu/go-intl">go-intl</a>.</p>
  <p>English · 简体中文 · Français</p>
  <p>
    <img src="https://img.shields.io/badge/Go-1.27.3-0066cc?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.3" />
    <img src="https://img.shields.io/badge/MyGo-0.11.1-1d1d1f?style=flat-square" alt="MyGo 0.11.1" />
    <img src="https://img.shields.io/badge/go--intl-0.2.0-0066cc?style=flat-square" alt="go-intl 0.2.0" />
    <img src="https://img.shields.io/badge/License-MIT-1d1d1f?style=flat-square" alt="MIT license" />
  </p>
  <p><a href="#product-preview">Product Preview</a> · <a href="#quick-start">Quick Start</a> · <a href="#highlights">Highlights</a></p>
</div>

---

## Product Preview

<table>
  <tr>
    <td colspan="2" align="center">
      <a href="./assets/high-tide.png"><img src="./assets/high-tide.png" width="100%" alt="High Tide in the English desktop storefront" /></a>
      <br /><sub>Browse the collection with the arrow keys or pick a board below the main image.</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <a href="./assets/nightfall.png"><img src="./assets/nightfall.png" width="100%" alt="Nightfall in Simplified Chinese" /></a>
      <br /><sub>Nightfall · Simplified Chinese</sub>
    </td>
    <td width="50%" align="center">
      <a href="./assets/wildflower.png"><img src="./assets/wildflower.png" width="100%" alt="Wildflower in French" /></a>
      <br /><sub>Wildflower · French</sub>
    </td>
  </tr>
</table>

## Quick Start

Use Go 1.27.3 or newer and a desktop session with the system WebView available.
MyGo uses WKWebView on macOS, WebView2 on Windows and WebKitGTK on Linux.

```sh
git clone https://github.com/Waterkyuu/mygo-go-intl.git
cd mygo-go-intl
go run .
```

Select **Nightfall**, add it to your bag twice, then return to the shop and choose **Français**.
Open **Panier** to see the plural form and the localized subtotal. The two boards still cost 298 USD.

## Highlights

- **Live language changes.** The window keeps the current board and quantities in memory. Go renders a fresh view for the selected language.
- **One catalog.** [messages.go](./messages.go) contains all three languages. [shop.go](./shop.go) formats widths, prices and bag summaries.
- **Local assets.** [main.go](./main.go) embeds the storefront and binds it to the system WebView. The app runs offline after building.
- **Demo only.** The [shopping bag](./assets/bag.png) resets on reload. There is no checkout, payment processing or order storage.

## Development

Run `go test ./...` or use [Task](https://taskfile.dev/) to run `task fmt`, `task lint`, `task test` and `task build`.
Optional local hooks require Lefthook and `task hooks`.

Use `task run` to open Kickturn or `task package` to build the desktop package under `dist/`.
On Apple Silicon, the latter produces `dist/darwin-arm64/Kickturn.app` and a disk image.
Both commands use [the same 1024 × 1024 icon](./assets/kickturn.png).

The product artwork was generated for this fictional store. The previews show the running app on macOS.

## License

[MIT](./LICENSE)
