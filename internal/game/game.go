package game

<<<<<<< HEAD
import (
	"image/color"

	"gametime/pkg/config"

	"github.com/hajimehoshi/ebiten/v2"
)

// Game represents the main game state and implements ebiten.Game interface.
type Game struct {
	// Width and Height in tiles
	Width  int
	Height int
}

// New creates a new Game instance with default settings.
func New() *Game {
	return &Game{
		Width:  config.TilesX(),
		Height: config.TilesY(),
	}
}

// Update handles game logic updates. Called every tick (60 times per second by default).
func (g *Game) Update() error {
	return nil
}

// Draw renders the game screen. Called every frame.
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 20, G: 20, B: 30, A: 255})
}

// Layout returns the game's logical screen dimensions.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return config.ScreenWidth, config.ScreenHeight
=======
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
>>>>>>> origin/main
}
