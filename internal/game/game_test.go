package game

import (
	"testing"

	"github.com/ihavespoons/gametime/pkg/config"
)

func TestNew(t *testing.T) {
	g := New()

	if g == nil {
		t.Fatal("New() returned nil")
	}

	expectedWidth := config.TilesX()
	expectedHeight := config.TilesY()

	if g.Width != expectedWidth {
		t.Errorf("expected Width=%d, got %d", expectedWidth, g.Width)
	}

	if g.Height != expectedHeight {
		t.Errorf("expected Height=%d, got %d", expectedHeight, g.Height)
	}
}

func TestGame_Update(t *testing.T) {
	g := New()

	err := g.Update()
	if err != nil {
		t.Errorf("Update() returned error: %v", err)
	}
}

func TestGame_Layout(t *testing.T) {
	g := New()

	w, h := g.Layout(1920, 1080)

	if w != config.ScreenWidth {
		t.Errorf("Layout() width = %d, want %d", w, config.ScreenWidth)
	}

	if h != config.ScreenHeight {
		t.Errorf("Layout() height = %d, want %d", h, config.ScreenHeight)
	}
}
