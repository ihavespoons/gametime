package game

import "testing"

func TestNew(t *testing.T) {
	g := New(800, 600)

	if g == nil {
		t.Fatal("New() returned nil")
	}

	if g.Width != 800 {
		t.Errorf("expected Width=800, got %d", g.Width)
	}

	if g.Height != 600 {
		t.Errorf("expected Height=600, got %d", g.Height)
	}

	if g.Title != "Gametime" {
		t.Errorf("expected Title='Gametime', got %q", g.Title)
	}
}

func TestGame_IsValid(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		height int
		want   bool
	}{
		{"valid dimensions", 800, 600, true},
		{"zero width", 0, 600, false},
		{"zero height", 800, 0, false},
		{"negative width", -1, 600, false},
		{"negative height", 800, -1, false},
		{"both zero", 0, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := New(tt.width, tt.height)
			if got := g.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}
