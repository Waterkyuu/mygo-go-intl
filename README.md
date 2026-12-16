<div align="center">
  <img src="./assets/kickturn.svg" alt="Kickturn" width="112" />
  <h1>Kickturn</h1>
  <p><strong>Three languages. One shopping bag.</strong></p>
  <p>A desktop skateboard shop written entirely in Go with <a href="https://github.com/egoist/mygo">MyGo</a> and <a href="https://github.com/Waterkyuu/go-intl">Go-Intl</a>.</p>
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

Use Go 1.27.3 or newer and a desktop session. Linux needs GTK 3.
MyGo draws the interface directly. No WebView, JavaScript runtime or frontend build is required.

```sh
git clone https://github.com/Waterkyuu/mygo-go-intl.git
cd mygo-go-intl
go run .
```

Select **Nightfall**, click **Add to Bag**, then click **+** once. Choose **Continue shopping** and select **Français** in the language dropdown.
Open **Panier** to see the plural form and the localized subtotal. The two boards still cost 298 USD.

## Highlights

- **Native UI in Go.** [main.go](./main.go) opens a window with `Content: ui.View(shop.view)`. [view.go](./view.go) builds the controls, dropdown and dialogs with MyGo's `ui` package.
- **Live language changes.** The dropdown updates the locale while the window retains the selected board and bag quantities.
- **One catalog.** [messages.go](./messages.go) contains all three languages. [shop.go](./shop.go) formats widths, prices and bag summaries.
- **Local assets.** The executable embeds the icon and product photography. The app runs offline after building.
- **Demo only.** The [shopping bag](./assets/bag.png) resets when the window closes. There is no checkout, payment processing or order storage.

## Development

Run `go test ./...` or use [Task](https://taskfile.dev/) to run `task fmt`, `task lint`, `task test` and `task build`.
Optional local hooks require Lefthook and `task hooks`.

Use `task run` to open Kickturn or `task package` to build the desktop package under `dist/`.
On Apple Silicon, the latter produces `dist/darwin-arm64/Kickturn.app` and a disk image.
Both commands use [the same 1024 × 1024 icon](./assets/kickturn.png). The run, build and package tasks disable cgo and set the `mygo_nowebview` build tag to omit WebView2 from Windows binaries.

The product artwork was generated for this fictional store. The previews were rendered from the native Go view with MyGo's `ui.Tester` on macOS.

Following the original WebView tutorial? Its [matching source revision](https://github.com/Waterkyuu/mygo-go-intl/tree/274df8966709c4f0061bab65967005838c149be9) is available for reference.

## License

[MIT](./LICENSE)
