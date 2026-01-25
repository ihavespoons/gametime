package game

import (
	"image"
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ihavespoons/gametime/internal/core"
	"github.com/ihavespoons/gametime/internal/dungeon"
	"github.com/ihavespoons/gametime/pkg/config"
)

// FogOpacity defines the opacity level for explored but not visible tiles.
// A value of 0.4 means tiles are rendered at 40% brightness.
const FogOpacity = 0.4

// Renderer handles drawing the game world to the screen.
type Renderer struct {
	tileSize int

	// Sprite sheet cache
	spriteSheets   map[string]*ebiten.Image
	spriteSheetsMu sync.RWMutex

	// Pre-rendered tile images for performance
	wallTile       *ebiten.Image
	floorTile      *ebiten.Image
	corridorTile   *ebiten.Image
	doorTile       *ebiten.Image
	stairsUpTile   *ebiten.Image
	stairsDownTile *ebiten.Image

	// Unexplored tile (completely dark)
	unexploredTile *ebiten.Image
}

// NewRenderer creates a new renderer with default settings.
func NewRenderer() *Renderer {
	r := &Renderer{
		tileSize:     config.TileSize,
		spriteSheets: make(map[string]*ebiten.Image),
	}
	r.initTileImages()
	return r
}

// initTileImages creates simple colored tile images for dungeon rendering.
func (r *Renderer) initTileImages() {
	// Tile images at full brightness (fog of war uses reduced opacity via ColorScale)
	r.wallTile = r.createSolidTile(color.RGBA{R: 60, G: 60, B: 80, A: 255})
	r.floorTile = r.createSolidTile(color.RGBA{R: 40, G: 40, B: 50, A: 255})
	r.corridorTile = r.createSolidTile(color.RGBA{R: 35, G: 35, B: 45, A: 255})
	r.doorTile = r.createSolidTile(color.RGBA{R: 100, G: 70, B: 40, A: 255})
	r.stairsUpTile = r.createSolidTile(color.RGBA{R: 80, G: 120, B: 80, A: 255})
	r.stairsDownTile = r.createSolidTile(color.RGBA{R: 120, G: 80, B: 80, A: 255})

	// Unexplored tile (completely dark/black)
	r.unexploredTile = r.createSolidTile(color.RGBA{R: 5, G: 5, B: 8, A: 255})
}

// createSolidTile creates a solid colored tile image.
func (r *Renderer) createSolidTile(c color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(r.tileSize, r.tileSize)
	img.Fill(c)
	return img
}

// Draw renders the entire game screen.
func (r *Renderer) Draw(screen *ebiten.Image, g *Game) {
	// Clear screen with background color based on state
	bgColor := r.getBackgroundColor(g.State.CurrentState)
	screen.Fill(bgColor)

	// Only render game world when playing or paused
	if g.State.CurrentState == core.StatePlaying || g.State.CurrentState == core.StatePaused || g.State.CurrentState == core.StateInventory {
		r.DrawDungeon(screen, g)
		r.DrawEntities(screen, g)
	}

	// Draw inventory UI when in inventory state
	if g.State.CurrentState == core.StateInventory && g.InventoryUI != nil {
		g.InventoryUI.Draw(screen, g.Player)
	}
}

// getBackgroundColor returns the background color for a given game state.
func (r *Renderer) getBackgroundColor(state core.GameState) color.RGBA {
	switch state {
	case core.StateTitle:
		return color.RGBA{R: 30, G: 30, B: 50, A: 255}
	case core.StatePlaying:
		return color.RGBA{R: 20, G: 20, B: 30, A: 255}
	case core.StatePaused:
		return color.RGBA{R: 40, G: 40, B: 60, A: 255}
	case core.StateGameOver:
		return color.RGBA{R: 50, G: 20, B: 20, A: 255}
	case core.StateInventory:
		return color.RGBA{R: 30, G: 40, B: 30, A: 255}
	default:
		return color.RGBA{R: 20, G: 20, B: 30, A: 255}
	}
}

// DrawDungeon renders the dungeon tiles with fog of war.
// Visible tiles are rendered at full brightness.
// Explored but not visible tiles are rendered with reduced opacity (FogOpacity).
// Unexplored tiles are rendered as completely dark.
func (r *Renderer) DrawDungeon(screen *ebiten.Image, g *Game) {
	level := g.GetCurrentLevel()
	if level == nil {
		return
	}

	for y := 0; y < level.Height; y++ {
		for x := 0; x < level.Width; x++ {
			var tileImg *ebiten.Image
			var applyFog bool

			if level.IsVisible(x, y) {
				// Tile is currently visible - render at full brightness
				tile := level.GetTile(x, y)
				tileImg = r.getTileImage(tile)
				applyFog = false
			} else if level.IsExplored(x, y) {
				// Tile was explored but is not currently visible - render with reduced opacity
				tile := level.GetTile(x, y)
				tileImg = r.getTileImage(tile)
				applyFog = true
			} else {
				// Tile has never been seen - render as unexplored
				tileImg = r.unexploredTile
				applyFog = false
			}

			if tileImg != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(float64(x*r.tileSize), float64(y*r.tileSize))

				// Apply fog of war by reducing color brightness using ColorScale
				if applyFog {
					op.ColorScale.Scale(float32(FogOpacity), float32(FogOpacity), float32(FogOpacity), 1.0)
				}

				screen.DrawImage(tileImg, op)
			}
		}
	}
}

// getTileImage returns the appropriate tile image for a tile type (fully visible).
func (r *Renderer) getTileImage(tile dungeon.TileType) *ebiten.Image {
	switch tile {
	case dungeon.TileWall:
		return r.wallTile
	case dungeon.TileFloor:
		return r.floorTile
	case dungeon.TileCorridor:
		return r.corridorTile
	case dungeon.TileDoor:
		return r.doorTile
	case dungeon.TileStairsUp:
		return r.stairsUpTile
	case dungeon.TileStairsDown:
		return r.stairsDownTile
	default:
		return nil
	}
}

// DrawEntities renders all visible entities (only those in visible tiles).
func (r *Renderer) DrawEntities(screen *ebiten.Image, g *Game) {
	level := g.GetCurrentLevel()
	entities := g.Entities.GetEntities()

	for _, entity := range entities {
		if entity.Position == nil || entity.IsHidden {
			continue
		}

		// Only draw entities that are in currently visible tiles
		// Exception: always draw the player
		if level != nil && entity.Type != core.EntityTypePlayer {
			if !level.IsVisible(entity.Position.X, entity.Position.Y) {
				continue
			}
		}

		// Try sprite rendering first, then fallback to renderable (glyph)
		if entity.Sprite != nil {
			r.drawSprite(screen, entity)
		} else if entity.Renderable != nil {
			r.drawRenderable(screen, entity)
		}
	}
}

// drawSprite draws an entity using its sprite component.
func (r *Renderer) drawSprite(screen *ebiten.Image, entity *core.Entity) {
	sprite := entity.Sprite
	sheet := r.getSpriteSheet(sprite.SpriteSheet)
	if sheet == nil {
		// Fall back to renderable if sprite sheet not loaded
		if entity.Renderable != nil {
			r.drawRenderable(screen, entity)
		}
		return
	}

	// Calculate source rectangle for the sprite
	frameOffset := sprite.CurrentFrame * sprite.Width
	srcX := sprite.SpriteX*sprite.Width + frameOffset
	srcY := sprite.SpriteY * sprite.Height
	srcRect := image.Rect(srcX, srcY, srcX+sprite.Width, srcY+sprite.Height)

	// Get sub-image for this sprite frame
	subImg := sheet.SubImage(srcRect).(*ebiten.Image)

	// Draw options
	op := &ebiten.DrawImageOptions{}

	// Calculate scale to fit tile size
	scaleX := float64(r.tileSize) / float64(sprite.Width)
	scaleY := float64(r.tileSize) / float64(sprite.Height)

	// Handle flipping
	offsetX := 0.0
	offsetY := 0.0

	if sprite.FlipHorizontal {
		scaleX = -scaleX
		offsetX = float64(r.tileSize)
	}
	if sprite.FlipVertical {
		scaleY = -scaleY
		offsetY = float64(r.tileSize)
	}

	op.GeoM.Scale(scaleX, scaleY)
	op.GeoM.Translate(offsetX, offsetY)
	op.GeoM.Translate(float64(entity.Position.X*r.tileSize), float64(entity.Position.Y*r.tileSize))

	screen.DrawImage(subImg, op)
}

// drawRenderable draws an entity using its renderable component (glyph-based).
func (r *Renderer) drawRenderable(screen *ebiten.Image, entity *core.Entity) {
	rend := entity.Renderable

	// Create a colored square for the entity
	x := entity.Position.X * r.tileSize
	y := entity.Position.Y * r.tileSize

	// Draw a colored rectangle representing the entity
	entityColor := color.RGBA{R: rend.R, G: rend.G, B: rend.B, A: rend.A}
	entityImg := ebiten.NewImage(r.tileSize-2, r.tileSize-2)
	entityImg.Fill(entityColor)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x+1), float64(y+1))
	screen.DrawImage(entityImg, op)
}

// getSpriteSheet returns a cached sprite sheet or nil if not loaded.
func (r *Renderer) getSpriteSheet(name string) *ebiten.Image {
	if name == "" {
		return nil
	}

	r.spriteSheetsMu.RLock()
	sheet, ok := r.spriteSheets[name]
	r.spriteSheetsMu.RUnlock()

	if ok {
		return sheet
	}

	return nil
}

// LoadSpriteSheet loads a sprite sheet image from the given path.
func (r *Renderer) LoadSpriteSheet(name string, img *ebiten.Image) {
	r.spriteSheetsMu.Lock()
	r.spriteSheets[name] = img
	r.spriteSheetsMu.Unlock()
}

// GetTileSize returns the current tile size in pixels.
func (r *Renderer) GetTileSize() int {
	return r.tileSize
}

// ScreenToTile converts screen pixel coordinates to tile coordinates.
func (r *Renderer) ScreenToTile(screenX, screenY int) (tileX, tileY int) {
	return screenX / r.tileSize, screenY / r.tileSize
}

// TileToScreen converts tile coordinates to screen pixel coordinates.
func (r *Renderer) TileToScreen(tileX, tileY int) (screenX, screenY int) {
	return tileX * r.tileSize, tileY * r.tileSize
}
