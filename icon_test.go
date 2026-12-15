package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"testing"
)

// TestAppIcon ensures the runtime and packaging paths use the same square PNG.
func TestAppIcon(t *testing.T) {
	data, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		// Icon identifies the PNG read by the MyGo packager.
		Icon string `json:"icon"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	icon, err := os.ReadFile(config.Icon)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(appIcon, icon) {
		t.Fatal("embedded and packaged icons differ")
	}
	img, err := png.Decode(bytes.NewReader(appIcon))
	if err != nil {
		t.Fatal(err)
	}
	if size := img.Bounds().Size(); size.X != 1024 || size.Y != 1024 {
		t.Fatalf("icon size = %v, want 1024x1024", size)
	}
}
