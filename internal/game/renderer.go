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

	// Fog of war tile images (explored but not visible)
	wallTileFog       *ebiten.Image
	floorTileFog      *ebiten.Image
	corridorTileFog   *ebiten.Image
	doorTileFog       *ebiten.Image
	stairsUpTileFog   *ebiten.Image
	stairsDownTileFog *ebiten.Image

	// Unexplored tile (completely dark)
	unexploredTile *ebiten.Image

	// Cached images for text rendering (avoid per-frame allocation)
	charImages   map[color.RGBA]*ebiten.Image
	charImagesMu sync.RWMutex

	// Cached entity image for renderable fallback
	entityImage *ebiten.Image

	// Cached FPS background box
	fpsBox *ebiten.Image
}

// NewRenderer creates a new renderer with default settings.
func NewRenderer() *Renderer {
	r := &Renderer{
		tileSize:     config.TileSize,
		spriteSheets: make(map[string]*ebiten.Image),
		charImages:   make(map[color.RGBA]*ebiten.Image),
	}
	r.initTileImages()
	r.initCachedImages()
	return r
}

// initCachedImages creates cached images for frequently used rendering.
func (r *Renderer) initCachedImages() {
	// Entity image for renderable fallback
	r.entityImage = ebiten.NewImage(r.tileSize-2, r.tileSize-2)

	// FPS box (will be resized if needed)
	r.fpsBox = ebiten.NewImage(80, 18)
	r.fpsBox.Fill(color.RGBA{R: 0, G: 0, B: 0, A: 150})
}

// initTileImages creates simple colored tile images for dungeon rendering.
func (r *Renderer) initTileImages() {
	// Visible tiles (full brightness)
	r.wallTile = r.createSolidTile(color.RGBA{R: 60, G: 60, B: 80, A: 255})
	r.floorTile = r.createSolidTile(color.RGBA{R: 40, G: 40, B: 50, A: 255})
	r.corridorTile = r.createSolidTile(color.RGBA{R: 35, G: 35, B: 45, A: 255})
	r.doorTile = r.createSolidTile(color.RGBA{R: 100, G: 70, B: 40, A: 255})
	r.stairsUpTile = r.createSolidTile(color.RGBA{R: 80, G: 120, B: 80, A: 255})
	r.stairsDownTile = r.createSolidTile(color.RGBA{R: 120, G: 80, B: 80, A: 255})

	// Fog of war tiles (explored but not currently visible - darker)
	r.wallTileFog = r.createSolidTile(color.RGBA{R: 25, G: 25, B: 35, A: 255})
	r.floorTileFog = r.createSolidTile(color.RGBA{R: 18, G: 18, B: 25, A: 255})
	r.corridorTileFog = r.createSolidTile(color.RGBA{R: 15, G: 15, B: 22, A: 255})
	r.doorTileFog = r.createSolidTile(color.RGBA{R: 45, G: 30, B: 18, A: 255})
	r.stairsUpTileFog = r.createSolidTile(color.RGBA{R: 35, G: 55, B: 35, A: 255})
	r.stairsDownTileFog = r.createSolidTile(color.RGBA{R: 55, G: 35, B: 35, A: 255})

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

	// Get screen shake offset
	shakeX, shakeY := 0.0, 0.0
	if g.Effects != nil {
		shakeX, shakeY = g.Effects.GetShakeOffset()
	}

	// Handle different game states
	switch g.State.CurrentState {
	case core.StateTitle:
		if g.Menu != nil {
			g.Menu.DrawTitleScreen(screen)
		}
		return

	case core.StateMainMenu:
		if g.MainMenu != nil {
			g.MainMenu.Draw(screen)
		}
		return

	case core.StateGameOver:
		if g.Menu != nil {
			g.Menu.DrawGameOverScreen(screen, g.Player, g.State.TurnNumber)
		}
		return

	case core.StateSettings:
		// Draw game background if coming from pause, otherwise dark background
		if g.State.PreviousState == core.StatePaused && g.Dungeon != nil {
			r.DrawDungeon(screen, g)
			r.DrawEntities(screen, g)
		}
		if g.SettingsUI != nil {
			g.SettingsUI.Draw(screen)
		}
		return

	case core.StatePlaying:
		r.DrawDungeonWithOffset(screen, g, shakeX, shakeY)
		r.DrawEntitiesWithOffset(screen, g, shakeX, shakeY)
		// Draw effects (damage numbers, etc.)
		if g.Effects != nil {
			g.Effects.Draw(screen)
		}
		// Draw HUD
		if g.HUD != nil {
			g.HUD.Draw(screen, g.Player, g.State, g.GetCurrentDepth())
			g.HUD.DrawMessageLog(screen, g.State)
		}
		// Draw controls help
		if g.Menu != nil {
			g.Menu.DrawControlsHelp(screen)
		}
		// Draw FPS if enabled
		if g.SettingsUI != nil && g.SettingsUI.Settings.ShowFPS {
			r.DrawFPS(screen)
		}

	case core.StatePaused:
		r.DrawDungeonWithOffset(screen, g, shakeX, shakeY)
		r.DrawEntitiesWithOffset(screen, g, shakeX, shakeY)
		// Draw pause overlay
		if g.Menu != nil {
			g.Menu.DrawPauseScreen(screen)
		}

	case core.StateInventory:
		r.DrawDungeonWithOffset(screen, g, shakeX, shakeY)
		r.DrawEntitiesWithOffset(screen, g, shakeX, shakeY)
		// Draw inventory UI
		if g.InventoryUI != nil {
			g.InventoryUI.Draw(screen, g.Player)
		}

	case core.StateCombat:
		r.DrawDungeonWithOffset(screen, g, shakeX, shakeY)
		r.DrawEntitiesWithOffset(screen, g, shakeX, shakeY)
		// Draw effects (damage numbers, etc.)
		if g.Effects != nil {
			g.Effects.Draw(screen)
		}
		// Draw HUD during combat
		if g.HUD != nil {
			g.HUD.Draw(screen, g.Player, g.State, g.GetCurrentDepth())
		}
		// Draw combat UI
		if g.CombatUI != nil && g.State.Combat != nil {
			g.CombatUI.Draw(screen, g.Player, g.State.Combat)
		}
		// Draw FPS if enabled
		if g.SettingsUI != nil && g.SettingsUI.Settings.ShowFPS {
			r.DrawFPS(screen)
		}
	}
}

// getBackgroundColor returns the background color for a given game state.
func (r *Renderer) getBackgroundColor(state core.GameState) color.RGBA {
	switch state {
	case core.StateTitle:
		return color.RGBA{R: 30, G: 30, B: 50, A: 255}
	case core.StateMainMenu:
		return color.RGBA{R: 20, G: 20, B: 35, A: 255}
	case core.StatePlaying:
		return color.RGBA{R: 20, G: 20, B: 30, A: 255}
	case core.StatePaused:
		return color.RGBA{R: 40, G: 40, B: 60, A: 255}
	case core.StateSettings:
		return color.RGBA{R: 20, G: 20, B: 35, A: 255}
	case core.StateGameOver:
		return color.RGBA{R: 50, G: 20, B: 20, A: 255}
	case core.StateInventory:
		return color.RGBA{R: 30, G: 40, B: 30, A: 255}
	case core.StateCombat:
		return color.RGBA{R: 35, G: 20, B: 30, A: 255}
	default:
		return color.RGBA{R: 20, G: 20, B: 30, A: 255}
	}
}

// DrawFPS draws the current FPS in the top-left corner.
func (r *Renderer) DrawFPS(screen *ebiten.Image) {
	fps := int(ebiten.ActualFPS())
	fpsText := "FPS: " + r.intToString(fps)

	// Draw background box (use cached image)
	screen.DrawImage(r.fpsBox, nil)

	// Draw FPS text
	r.drawText(screen, fpsText, 5, 4, color.RGBA{R: 200, G: 200, B: 200, A: 255})
}

// drawText draws text at the specified position.
func (r *Renderer) drawText(screen *ebiten.Image, str string, x, y int, clr color.Color) {
	rgba, ok := clr.(color.RGBA)
	if !ok {
		// Convert to RGBA
		r1, g1, b1, a1 := clr.RGBA()
		rgba = color.RGBA{R: uint8(r1 >> 8), G: uint8(g1 >> 8), B: uint8(b1 >> 8), A: uint8(a1 >> 8)}
	}

	charImg := r.getCharImage(rgba)

	for i, ch := range str {
		if ch != ' ' {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x+i*7), float64(y))
			screen.DrawImage(charImg, op)
		}
	}
}

// getCharImage returns a cached character image for the given color.
func (r *Renderer) getCharImage(clr color.RGBA) *ebiten.Image {
	r.charImagesMu.RLock()
	img, ok := r.charImages[clr]
	r.charImagesMu.RUnlock()

	if ok {
		return img
	}

	// Create new image for this color
	r.charImagesMu.Lock()
	defer r.charImagesMu.Unlock()

	// Double-check after acquiring write lock
	if img, ok := r.charImages[clr]; ok {
		return img
	}

	img = ebiten.NewImage(6, 10)
	img.Fill(clr)
	r.charImages[clr] = img
	return img
}

// intToString converts an int to string.
func (r *Renderer) intToString(n int) string {
	if n == 0 {
		return "0"
	}
	negative := n < 0
	if negative {
		n = -n
	}
	digits := make([]byte, 0, 10)
	for n > 0 {
		digits = append(digits, byte('0'+n%10))
		n /= 10
	}
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}
	if negative {
		return "-" + string(digits)
	}
	return string(digits)
}

// DrawDungeon renders the dungeon tiles with fog of war.
func (r *Renderer) DrawDungeon(screen *ebiten.Image, g *Game) {
	r.DrawDungeonWithOffset(screen, g, 0, 0)
}

// DrawDungeonWithOffset renders the dungeon tiles with an optional screen shake offset.
func (r *Renderer) DrawDungeonWithOffset(screen *ebiten.Image, g *Game, offsetX, offsetY float64) {
	level := g.GetCurrentLevel()
	if level == nil {
		return
	}

	for y := 0; y < level.Height; y++ {
		for x := 0; x < level.Width; x++ {
			var tileImg *ebiten.Image

			if level.IsVisible(x, y) {
				// Tile is currently visible - render at full brightness
				tile := level.GetTile(x, y)
				tileImg = r.getTileImage(tile)
			} else if level.IsExplored(x, y) {
				// Tile was explored but is not currently visible - render in fog
				tile := level.GetTile(x, y)
				tileImg = r.getTileImageFog(tile)
			} else {
				// Tile has never been seen - render as unexplored
				tileImg = r.unexploredTile
			}

			if tileImg != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(float64(x*r.tileSize)+offsetX, float64(y*r.tileSize)+offsetY)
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

// getTileImageFog returns the fog of war version of a tile image.
func (r *Renderer) getTileImageFog(tile dungeon.TileType) *ebiten.Image {
	switch tile {
	case dungeon.TileWall:
		return r.wallTileFog
	case dungeon.TileFloor:
		return r.floorTileFog
	case dungeon.TileCorridor:
		return r.corridorTileFog
	case dungeon.TileDoor:
		return r.doorTileFog
	case dungeon.TileStairsUp:
		return r.stairsUpTileFog
	case dungeon.TileStairsDown:
		return r.stairsDownTileFog
	default:
		return r.unexploredTile
	}
}

// DrawEntities renders all visible entities (only those in visible tiles).
func (r *Renderer) DrawEntities(screen *ebiten.Image, g *Game) {
	r.DrawEntitiesWithOffset(screen, g, 0, 0)
}

// DrawEntitiesWithOffset renders all visible entities with an optional screen shake offset.
func (r *Renderer) DrawEntitiesWithOffset(screen *ebiten.Image, g *Game, offsetX, offsetY float64) {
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
			r.drawSpriteWithOffset(screen, entity, offsetX, offsetY)
		} else if entity.Renderable != nil {
			r.drawRenderableWithOffset(screen, entity, offsetX, offsetY)
		}
	}
}

// drawSprite draws an entity using its sprite component.
func (r *Renderer) drawSprite(screen *ebiten.Image, entity *core.Entity) {
	r.drawSpriteWithOffset(screen, entity, 0, 0)
}

// drawSpriteWithOffset draws an entity using its sprite component with an offset.
func (r *Renderer) drawSpriteWithOffset(screen *ebiten.Image, entity *core.Entity, shakeOffsetX, shakeOffsetY float64) {
	sprite := entity.Sprite
	sheet := r.getSpriteSheet(sprite.SpriteSheet)
	if sheet == nil {
		// Fall back to renderable if sprite sheet not loaded
		if entity.Renderable != nil {
			r.drawRenderableWithOffset(screen, entity, shakeOffsetX, shakeOffsetY)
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
	op.GeoM.Translate(float64(entity.Position.X*r.tileSize)+shakeOffsetX, float64(entity.Position.Y*r.tileSize)+shakeOffsetY)

	screen.DrawImage(subImg, op)
}

// drawRenderable draws an entity using its renderable component (glyph-based).
func (r *Renderer) drawRenderable(screen *ebiten.Image, entity *core.Entity) {
	r.drawRenderableWithOffset(screen, entity, 0, 0)
}

// drawRenderableWithOffset draws an entity using its renderable component with an offset.
func (r *Renderer) drawRenderableWithOffset(screen *ebiten.Image, entity *core.Entity, shakeOffsetX, shakeOffsetY float64) {
	rend := entity.Renderable

	// Position in pixels
	x := entity.Position.X * r.tileSize
	y := entity.Position.Y * r.tileSize

	// Use cached entity image with color modulation
	entityColor := color.RGBA{R: rend.R, G: rend.G, B: rend.B, A: rend.A}
	r.entityImage.Fill(entityColor)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x+1)+shakeOffsetX, float64(y+1)+shakeOffsetY)
	screen.DrawImage(r.entityImage, op)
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
