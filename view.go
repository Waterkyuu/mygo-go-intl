package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// The storefront uses a light canvas even when the system menu is dark.
var (
	light = ui.LightTheme()
	white = ui.Hex("#ffffff")
	ink   = ui.Hex("#1d1d1f")
	blue  = ui.Hex("#0066cc")
	paper = ui.Hex("#f5f5f7")
	line  = ui.Hex("#e0e0e0")
	chip  = ui.Hex("#d2d2d7")
	brand = ui.MustParseSVG([]byte(`<svg viewBox="0 0 32 24" fill="currentColor">
	<path d="M2 12q3 5 8 4l13-3q5-1 6-6" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round"/>
	<circle cx="10" cy="21" r="2.4"/><circle cx="24" cy="18" r="2.4"/></svg>`))
	bagIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
	<path d="M4 8h16l1 13H3zM8 8V6a4 4 0 0 1 8 0v2"/></svg>`))
	globe = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
	<circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18"/></svg>`))
	chevron = ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6">
	<path d="m4 6 4 4 4-4"/></svg>`))
	boardArrow = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="currentColor">
	<path d="M7.5 5H11L16.5 12 11 19H7.5L13 12Z"/></svg>`))
)

// view builds one native frame. Only the window owns the selection and bag.
func (s *shop) view(c *ui.Context) {
	c.SetTheme(light)
	if !s.showBag && !s.showSpecs && !s.choosing {
		if c.Shortcut(0, ui.KeyLeft) {
			s.step(-1)
		}
		if c.Shortcut(0, ui.KeyRight) {
			s.step(1)
		}
	}
	d, err := s.localize()
	if err != nil {
		ui.Text(c, err.Error())
		return
	}
	w, h := c.Size()
	ui.Column(c).Fill().Background(white).TextColor(ink).Children(func() {
		s.header(c, d, w)
		s.hero(c, d, w, h)
		s.choices(c, d, w, h)
	})
	if s.showBag {
		dialog(c, &s.showBag, d.summary, d, func() { s.bagContents(c, d) })
	}
	if s.showSpecs {
		dialog(c, &s.showSpecs, boards[s.selected].name, d, func() {
			spec(c, d.t("width"), d.width)
			spec(c, d.t("wheels"), fmt.Sprintf("%d mm", boards[s.selected].wheels))
			spec(c, d.t("material"), d.t("deck"))
		})
	}
}

// header keeps the model navigation centered independently of the bag count.
func (s *shop) header(c *ui.Context, d display, w float32) {
	inset := max(w*0.05, (w-1200)/2)
	ui.Row(c).
		FillWidth().
		Height(44).
		PaddingX(inset).
		Background(ui.Hex("#000000")).
		AlignItems(ui.Center).
		Children(func() {
			ui.Row(c).Width(148).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, brand).Size(30, 23).TextColor(white)
				ui.Text(c, "Kickturn").FontSize(17).FontWeight(600).TextColor(white)
			})
			ui.Spacer(c)
			if w >= 800 {
				for i, b := range boards {
					btn := button(c.Key(i), b.name).Height(40).PaddingX(13)
					btn.Children(func() {
						label := ui.Text(c, b.name).FontSize(13).TextColor(chip)
						if i == s.selected || btn.Hovered() {
							label.TextColor(white).FontWeight(600)
						}
					}).OnClick(func() { s.selected = i })
				}
			}
			ui.Spacer(c)
			label := d.t("bag")
			if d.count > 0 {
				label += fmt.Sprintf(" (%d)", d.count)
			}
			button(c.Key("bag"), label).Width(148).Height(40).Justify(ui.End).Gap(6).Children(func() {
				ui.Icon(c, bagIcon).Size(18, 18).TextColor(white)
				ui.Text(c, label).FontSize(14).TextColor(white)
			}).OnClick(func() { s.showBag = true })
		})
	ui.Row(c).FillWidth().Height(52).PaddingX(inset).Background(paper).AlignItems(ui.Center).Gap(24).Children(func() {
		ui.Text(c, d.t("boards")).FontSize(21).FontWeight(600)
		ui.Spacer(c)
		button(c, d.t("details")).Height(36).Children(func() {
			ui.Text(c, d.t("details")).FontSize(14).TextColor(blue)
		}).OnClick(func() { s.showSpecs = true })
		s.languageSelect(c, d)
	})
}

// languageSelect binds the popup directly to a locale tag, independent of its label.
func (s *shop) languageSelect(c *ui.Context, d display) {
	names := map[string]string{"en": "English", "zh-CN": "简体中文", "fr": "Français"}
	sel := ui.SelectBaseOpen(c, &s.lang, &s.choosing)
	sel.Trigger.Label(d.t("language")).Size(146, 34).PaddingX(12).Gap(7).Radius(17).
		Cursor(ui.CursorPointer).Border(1, line).Background(white).Children(func() {
		ui.Icon(c, globe).Size(17, 17).TextColor(ink)
		ui.Text(c, names[s.lang]).FontSize(14)
		ui.Spacer(c)
		ui.Icon(c, chevron).Size(14, 14).TextColor(ink)
	})
	sel.Popup(func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(5).Radius(13).Background(white).Border(1, line)
		for _, lang := range []string{"en", "zh-CN", "fr"} {
			item := sel.Item(lang).Label(names[lang]).Height(34).PaddingX(10).Radius(8).AlignItems(ui.Center)
			fg := ink
			if item.Highlighted() {
				item.Background(blue)
				fg = white
			}
			item.Children(func() {
				ui.Text(c, names[lang]).FontSize(14).TextColor(fg)
				ui.Spacer(c)
				if lang == s.lang {
					ui.Text(c, "✓").TextColor(fg)
				}
			})
		}
	})
}

// hero gives the studio photo the available space between the controls and thumbnails.
func (s *shop) hero(c *ui.Context, d display, w, h float32) {
	b := boards[s.selected]
	title := min(float32(56), h*0.075)
	lead := min(float32(24), w/33, h/30)
	photo := min(float32(920), w*0.73, (h-408)*2.8, h)
	ui.Column(c).FillWidth().Grow(1).Center().Gap(10).Children(func() {
		ui.Text(c, b.name).FontSize(title).FontWeight(600).LetterSpacing(-0.28)
		ui.Text(c, d.t(b.description)).FontSize(lead).TextAlign(ui.Center)
		ui.Row(c).Gap(24).Center().Height(58).Children(func() {
			ui.Text(c, d.prices[s.selected]).FontSize(21)
			primary(c, d.t("add")).Disabled(s.bag[s.selected] >= maxQuantity).OnClick(func() {
				s.adjust(s.selected, 1)
				s.showBag = true
			})
		})
		ui.Row(c).Width(min(1200, w*0.92)).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			boardButton(c, d.t("previous"), 180).OnClick(func() { s.step(-1) })
			ui.Image(c, s.photos[s.selected]).Size(photo, photo/3.25).Label(b.name)
			boardButton(c, d.t("next"), 0).OnClick(func() { s.step(1) })
		})
	})
}

// choices shows every model and price with an outline on the current board.
func (s *shop) choices(c *ui.Context, d display, w, h float32) {
	width := min(float32(216), w*0.27)
	height := min(float32(138), h*0.185)
	ui.Row(c).FillWidth().Center().PaddingY(min(17, h*0.022)).Background(paper).Gap(17).Children(func() {
		for i, b := range boards {
			card := button(c.Key(i), b.name).Column().Size(width, height).Gap(5).Radius(18).Background(white)
			if i == s.selected {
				card.Border(2, blue)
			} else if card.Hovered() {
				card.Border(2, line)
			}
			card.Children(func() {
				thumb := min(width-36, (height-66)*3.25)
				ui.Image(c, s.photos[i]).Size(thumb, thumb/3.25)
				ui.Text(c, b.name).FontSize(17).FontWeight(600)
				ui.Text(c, d.prices[i]).FontSize(14)
			}).OnClick(func() { s.selected = i })
		}
	})
}

// button keeps keyboard and accessibility support for custom controls.
func button(c *ui.Context, label string) ui.Element {
	return ui.ButtonBase(c).Label(label).Cursor(ui.CursorPointer)
}

// primary draws the main action of a view.
func primary(c *ui.Context, label string) ui.Element {
	b := button(c, label).Height(46).PaddingX(28).Radius(23).Background(blue)
	if b.Hovered() {
		b.Background(ui.Hex("#0071e3"))
	}
	return b.Children(func() { ui.Text(c, label).FontSize(18).TextColor(white) })
}

// circle provides the shared hit area and hover treatment for round controls.
func circle(c *ui.Context, label string, size float32) ui.Element {
	b := button(c, label).Size(size, size).Radius(size / 2).Background(chip)
	if b.Hovered() {
		b.Background(line)
	}
	return b
}

// boardButton centers the arrow's visible outline without relying on a font baseline.
func boardButton(c *ui.Context, label string, degrees float32) ui.Element {
	return circle(c, label, 44).Children(func() {
		ui.Icon(c, boardArrow).Size(24, 24).TextColor(ink).Rotate(degrees)
	})
}

// roundButton uses a spoken label for a symbol-only control.
func roundButton(c *ui.Context, symbol, label string, size float32) ui.Element {
	b := circle(c, label, size)
	return b.Children(func() { ui.Text(c, symbol).FontSize(size * 0.68).TextColor(ink) })
}

// dialog traps focus in the panel and dismisses on Escape or a backdrop click.
func dialog(c *ui.Context, open *bool, title string, d display, contents func()) {
	ui.DialogBase(c, open, func(back, panel ui.Element) {
		back.Background(ui.RGBA(0, 0, 0, 0.40))
		panel.Label(title).Width(540).Padding(26).Gap(14).Background(white).Radius(20).TextColor(ink)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(26).FontWeight(600)
			ui.Spacer(c)
			roundButton(c, "×", d.t("close"), 32).OnClick(func() { *open = false })
		})
		contents()
		primary(c, d.t("back")).FillWidth().OnClick(func() { *open = false })
	})
}

// spec displays a single label and value.
func spec(c *ui.Context, name, value string) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Text(c, name).FontSize(17)
		ui.Spacer(c)
		ui.Text(c, value).FontSize(19).FontWeight(600)
	})
}

// bagContents lists only models with a positive quantity.
func (s *shop) bagContents(c *ui.Context, d display) {
	for i, n := range s.bag {
		if n == 0 {
			continue
		}
		b := boards[i]
		ui.Box(c).FillWidth().Height(1).Background(line)
		ui.Row(c.Key(i)).FillWidth().AlignItems(ui.Center).Gap(14).Children(func() {
			ui.Image(c, s.photos[i]).Size(128, 40)
			ui.Column(c).Gap(4).Children(func() {
				ui.Text(c, b.name).FontSize(17).FontWeight(600)
				ui.Text(c, d.prices[i]).FontSize(15)
			})
			ui.Spacer(c)
			roundButton(c, "−", d.t("less")+" · "+b.name, 32).OnClick(func() { s.adjust(i, -1) })
			ui.Textf(c, "%d", n).Width(24).TextAlign(ui.Center).FontSize(17)
			roundButton(
				c,
				"+",
				d.t("more")+" · "+b.name,
				32,
			).Disabled(n >= maxQuantity).
				OnClick(func() { s.adjust(i, 1) })
		})
	}
	if d.count > 0 {
		ui.Box(c).FillWidth().Height(1).Background(line)
		spec(c, d.t("total"), d.subtotal)
	}
	ui.Text(c, d.t("demo")).FontSize(14)
}
