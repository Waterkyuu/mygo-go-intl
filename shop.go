package main

import (
	"bytes"
	"fmt"
	"html/template"

	intl "github.com/waterkyuu/go-intl"
)

// Shop shares one read-only catalog and template across renders.
type Shop struct {
	// catalog holds the three translations of the Shop namespace.
	catalog *intl.Catalog
	// view renders escaped markup for the embedded page.
	view *template.Template
}

// board contains the localized display data for one skateboard.
type board struct {
	// Name is the model identifier shared by all languages.
	Name string
	// Tagline describes the artwork and riding style.
	Tagline string
	// Width is the deck width in inches.
	Width string
	// Wheels is the wheel diameter in millimeters.
	Wheels int
	// Price is the formatted unit price in US dollars.
	Price string
	// Quantity is the number of this model in the bag.
	Quantity int
}

// newShop validates messages and markup before opening the window.
func newShop() (*Shop, error) {
	catalog, err := messages()
	if err != nil {
		return nil, fmt.Errorf("load shop translations: %w", err)
	}
	view, err := template.ParseFS(assets, "web/shop.html")
	if err != nil {
		return nil, fmt.Errorf("parse storefront: %w", err)
	}
	return &Shop{catalog: catalog, view: view}, nil
}

// Render localizes a snapshot of the selection and bag owned by this window.
func (s *Shop) Render(lang string, selected int, bag []int) (string, error) {
	switch lang {
	case "en", "zh-CN", "fr":
	default:
		return "", fmt.Errorf("unsupported language %q", lang)
	}
	locale := s.catalog.Locale(lang)
	t := locale.Translations("Shop")
	boards := []board{
		{Name: "High Tide", Tagline: t("wave"), Width: locale.Number(8.25), Wheels: 54},
		{Name: "Nightfall", Tagline: t("dragon"), Width: locale.Number(8.5), Wheels: 56},
		{Name: "Wildflower", Tagline: t("poppy"), Width: locale.Number(8), Wheels: 52},
	}
	prices := [...]int{129, 149, 119}
	if selected < 0 || selected >= len(boards) || len(bag) != len(boards) {
		return "", fmt.Errorf("invalid board selection or bag size")
	}
	var count, total int
	for i, n := range bag {
		if n < 0 || n > 99 {
			return "", fmt.Errorf("invalid quantity for %s", boards[i].Name)
		}
		price, err := locale.Currency(float64(prices[i]), "USD")
		if err != nil {
			return "", fmt.Errorf("format price: %w", err)
		}
		boards[i].Price = price
		boards[i].Quantity = n
		count += n
		total += n * prices[i]
	}
	subtotal, err := locale.Currency(float64(total), "USD")
	if err != nil {
		return "", fmt.Errorf("format subtotal: %w", err)
	}
	var out bytes.Buffer
	err = s.view.Execute(&out, map[string]any{
		"T": t, "Lang": lang, "Boards": boards, "Index": selected, "Board": boards[selected],
		"Count": count, "Subtotal": subtotal, "Summary": t("items", intl.Values{"n": count}),
	})
	if err != nil {
		return "", fmt.Errorf("render storefront: %w", err)
	}
	return out.String(), nil
}
