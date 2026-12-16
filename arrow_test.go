package main

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestArrowAlignment checks the visible marks, independent of font metrics.
func TestArrowAlignment(t *testing.T) {
	s := testShop(t)
	window := ui.NewTester(s.view, 1100, 752)
	for _, scale := range []int{1, 2} {
		window.SetScale(float32(scale))
		frame := window.Image()
		for _, label := range []string{"Previous board", "Next board"} {
			rect, ok := window.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			x := int((rect.X+rect.W/2)*float32(scale) + 0.5)
			y := int((rect.Y+rect.H/2)*float32(scale) + 0.5)
			var mark image.Rectangle
			for dy := -12 * scale; dy < 12*scale; dy++ {
				for dx := -12 * scale; dx < 12*scale; dx++ {
					if frame.RGBAAt(x+dx, y+dy).R < 120 {
						mark = mark.Union(image.Rect(dx, dy, dx+1, dy+1))
					}
				}
			}
			if mark.Empty() || mark.Min.X+mark.Max.X != 0 || mark.Min.Y+mark.Max.Y != 0 {
				t.Errorf("%s at %dx: mark relative to center = %v", label, scale, mark)
			}
		}
	}
}
