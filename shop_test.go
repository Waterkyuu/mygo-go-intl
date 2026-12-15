package main

import (
	"strings"
	"testing"
)

// TestRender checks the same selection and different quantities in three languages.
func TestRender(t *testing.T) {
	shop, err := newShop()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		// lang is the selected language.
		lang string
		// count is the number of Nightfall boards.
		count int
		// summary is the expected localized bag heading.
		summary string
		// amount is the numeric part of the expected USD subtotal.
		amount string
	}{
		{"en", 0, "Your bag is empty", ""},
		{"en", 1, "1 board in your bag", "149.00"},
		{"en", 2, "2 boards in your bag", "298.00"},
		{"zh-CN", 2, "购物袋里有 2 块滑板", "298.00"},
		{"fr", 0, "Votre panier est vide", ""},
		{"fr", 1, "1 planche dans le panier", "149,00"},
		{"fr", 2, "2 planches dans le panier", "298,00"},
	} {
		page, err := shop.Render(tc.lang, 1, []int{0, tc.count, 0})
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"<h1>Nightfall</h1>", tc.summary, tc.amount} {
			if !strings.Contains(page, want) {
				t.Errorf("%s, count %d: missing %q", tc.lang, tc.count, want)
			}
		}
	}
}

// TestInvalidBag rejects invalid input from the WebView.
func TestInvalidBag(t *testing.T) {
	shop, err := newShop()
	if err != nil {
		t.Fatal(err)
	}
	for _, bag := range [][]int{nil, {1}, {-1, 0, 0}, {0, 100, 0}} {
		if _, err := shop.Render("en", 0, bag); err == nil {
			t.Errorf("accepted invalid bag %v", bag)
		}
	}
}
