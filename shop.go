package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"

	"github.com/egoist/mygo/ui"
	intl "github.com/waterkyuu/go-intl"
)

// maxQuantity limits each model independently.
const maxQuantity = 99

// board stores product data in the units used for calculations.
type board struct {
	// name stays the same in every language.
	name string
	// description is a translation key in the Shop namespace.
	description string
	// width is the deck width in inches.
	width float64
	// wheels is the wheel diameter in millimeters.
	wheels int
	// price is the unit price in whole US dollars.
	price int
}

// boards follows the vertical order of photos in the embedded sheet.
var boards = [...]board{
	{"High Tide", "wave", 8.25, 54, 129},
	{"Nightfall", "dragon", 8.5, 56, 149},
	{"Wildflower", "poppy", 8, 52, 119},
}

// shop owns the resources and interactive state of a single window.
type shop struct {
	// catalog holds one namespace in three languages.
	catalog *intl.Catalog
	// photos are decoded once and reused at every size.
	photos [len(boards)]*ui.Bitmap
	// lang is the locale selected by the dropdown.
	lang string
	// selected indexes the board on display.
	selected int
	// bag holds quantities in catalog order.
	bag [len(boards)]int
	// showBag opens the shopping bag dialog.
	showBag bool
	// showSpecs opens the selected board's specifications.
	showSpecs bool
	// choosing tracks the select popup so arrows stay in the menu.
	choosing bool
}

// newShop prepares all shared resources before creating the window.
func newShop() (*shop, error) {
	catalog, err := messages()
	if err != nil {
		return nil, fmt.Errorf("load shop translations: %w", err)
	}
	sheet, err := png.Decode(bytes.NewReader(boardSheet))
	if err != nil {
		return nil, fmt.Errorf("decode board photos: %w", err)
	}
	s := &shop{catalog: catalog, lang: "en"}
	photos, ok := sheet.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok {
		return nil, fmt.Errorf("cannot crop board photos from %T", sheet)
	}
	// Each product has its own baseline on the 1254 px studio sheet.
	for i, top := range [...]int{69, 460, 851} {
		crop := image.Rect(0, top, sheet.Bounds().Dx(), top+386)
		if !crop.In(sheet.Bounds()) {
			return nil, fmt.Errorf("missing photo for %s", boards[i].name)
		}
		s.photos[i] = ui.NewBitmap(photos.SubImage(crop))
	}
	return s, nil
}

// step wraps keyboard and pointer navigation at either end.
func (s *shop) step(delta int) {
	s.selected = (s.selected + delta + len(boards)) % len(boards)
}

// adjust changes one quantity without allowing negatives or overflow at the limit.
func (s *shop) adjust(index, delta int) {
	s.bag[index] = max(0, min(maxQuantity, s.bag[index]+delta))
}

// display contains the localized values used in one frame.
type display struct {
	// t translates keys relative to Shop.
	t intl.Translator
	// prices are the formatted unit prices.
	prices [len(boards)]string
	// width includes the localized decimal separator.
	width string
	// count includes every item, including duplicate models.
	count int
	// summary uses the plural rules of the selected language.
	summary string
	// subtotal is the total in USD regardless of language.
	subtotal string
}

// localize derives all display values without changing the shopper's choices.
func (s *shop) localize() (display, error) {
	locale := s.catalog.Locale(s.lang)
	t := locale.Translations("Shop")
	d := display{t: t, width: locale.Number(boards[s.selected].width) + "″"}
	var total int
	for i, b := range boards {
		price, err := locale.Currency(float64(b.price), "USD")
		if err != nil {
			return display{}, fmt.Errorf("format %s price: %w", b.name, err)
		}
		d.prices[i] = price
		d.count += s.bag[i]
		total += b.price * s.bag[i]
	}
	subtotal, err := locale.Currency(float64(total), "USD")
	if err != nil {
		return display{}, fmt.Errorf("format subtotal: %w", err)
	}
	d.subtotal = subtotal
	d.summary = t("items", intl.Values{"n": d.count})
	return d, nil
}
