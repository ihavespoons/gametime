package game

// Game represents the main game state
type Game struct {
	Width  int
	Height int
	Title  string
}

// New creates a new game instance with the given dimensions
func New(width, height int) *Game {
	return &Game{
		Width:  width,
		Height: height,
		Title:  "Gametime",
	}
}

// IsValid checks if the game has valid dimensions
func (g *Game) IsValid() bool {
	return g.Width > 0 && g.Height > 0
}
