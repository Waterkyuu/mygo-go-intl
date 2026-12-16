package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// testShop opens an independent set of window resources for each test.
func testShop(t *testing.T) *shop {
	t.Helper()
	s, err := newShop()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestLocalize covers empty, singular and plural bags and localized USD values.
func TestLocalize(t *testing.T) {
	s := testShop(t)
	s.selected = 1
	for _, tc := range []struct {
		// lang selects the catalog locale.
		lang string
		// count sets the quantity of Nightfall boards.
		count int
		// summary is the translated heading.
		summary string
		// amount is the numeric part of the formatted subtotal.
		amount string
	}{
		{"en", 0, "Your bag is empty", "0.00"},
		{"en", 1, "1 board in your bag", "149.00"},
		{"en", 2, "2 boards in your bag", "298.00"},
		{"zh-CN", 2, "购物袋里有 2 块滑板", "298.00"},
		{"fr", 0, "Votre panier est vide", "0,00"},
		{"fr", 1, "1 planche dans le panier", "149,00"},
		{"fr", 2, "2 planches dans le panier", "298,00"},
	} {
		s.lang = tc.lang
		s.bag[1] = tc.count
		d, err := s.localize()
		if err != nil {
			t.Fatal(err)
		}
		if d.summary != tc.summary || !strings.Contains(d.subtotal, tc.amount) {
			t.Errorf("%s, count %d: got %q, %q", tc.lang, tc.count, d.summary, d.subtotal)
		}
	}
}

// click drives real MyGo controls through the native UI tester.
func click(t *testing.T, window *ui.Tester, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if err := window.Click(label); err != nil {
			t.Fatalf("click %q: %v; visible %q", label, err, window.Texts())
		}
	}
}

// TestStorefront changes the language with a populated bag and checks both dialogs.
func TestStorefront(t *testing.T) {
	s := testShop(t)
	window := ui.NewTester(s.view, 1100, 752)
	click(t, window, "Nightfall", "Add to Bag", "+", "Continue shopping", "English", "Français")
	if s.lang != "fr" || s.selected != 1 || s.bag != [3]int{0, 2, 0} {
		t.Fatalf("after language switch: %s, %d, %v", s.lang, s.selected, s.bag)
	}
	click(t, window, "Caractéristiques")
	if !window.HasText("8,5″") {
		t.Fatal(window.Texts())
	}
	window.Key(0, ui.KeyEscape)
	click(t, window, "Panier (2)")
	if !window.HasText("2 planches dans le panier") || !window.HasText("298,00") {
		t.Fatal(window.Texts())
	}
	click(t, window, "−", "Continuer mes achats", "Français", "简体中文", "购物袋 (1)")
	if !window.HasText("购物袋里有 1 块滑板") {
		t.Fatal(window.Texts())
	}
	click(t, window, "−")
	if !window.HasText("购物袋是空的") {
		t.Fatal(window.Texts())
	}
}

// TestNavigation checks the compact layout and modal keyboard isolation.
func TestNavigation(t *testing.T) {
	s := testShop(t)
	window := ui.NewTester(s.view, 680, 552)
	window.Key(0, ui.KeyLeft)
	if s.selected != 2 {
		t.Fatal("left did not wrap")
	}
	click(t, window, "Next board", "Bag")
	window.Key(0, ui.KeyRight)
	if s.selected != 0 || !s.showBag {
		t.Fatal("bag did not isolate navigation")
	}
	window.Key(0, ui.KeyEscape)
	click(t, window, "Nightfall")
	if s.selected != 1 {
		t.Fatal("thumbnail did not select Nightfall")
	}
}

// TestQuantityLimits checks that each model has an independent quantity limit.
func TestQuantityLimits(t *testing.T) {
	s := testShop(t)
	s.adjust(0, -1)
	s.adjust(1, 99)
	s.adjust(1, 1)
	s.adjust(2, 1)
	if s.bag != [3]int{0, 99, 1} {
		t.Fatalf("quantities: %v", s.bag)
	}
}
