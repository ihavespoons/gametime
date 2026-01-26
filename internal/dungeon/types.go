package dungeon

import "github.com/ihavespoons/gametime/internal/core"

// TileType represents the type of a map tile
type TileType int

const (
	TileWall TileType = iota
	TileFloor
	TileCorridor
	TileDoor
	TileStairsUp
	TileStairsDown
)

// IsWalkable returns true if the tile can be walked on
func (t TileType) IsWalkable() bool {
	switch t {
	case TileFloor, TileCorridor, TileDoor, TileStairsUp, TileStairsDown:
		return true
	default:
		return false
	}
}

// IsTransparent returns true if the tile can be seen through
func (t TileType) IsTransparent() bool {
	switch t {
	case TileFloor, TileCorridor, TileStairsUp, TileStairsDown:
		return true
	default:
		return false
	}
}

// Glyph returns the character representation of the tile
func (t TileType) Glyph() rune {
	switch t {
	case TileWall:
		return '#'
	case TileFloor:
		return '.'
	case TileCorridor:
		return '.'
	case TileDoor:
		return '+'
	case TileStairsUp:
		return '<'
	case TileStairsDown:
		return '>'
	default:
		return ' '
	}
}

// Point represents a 2D coordinate
type Point struct {
	X, Y int
}

// Room represents a rectangular room in the dungeon
type Room struct {
	X, Y          int // Top-left corner
	Width, Height int
}

// Center returns the center point of the room
func (r Room) Center() Point {
	return Point{
		X: r.X + r.Width/2,
		Y: r.Y + r.Height/2,
	}
}

// Contains returns true if the point is inside the room (excluding walls)
func (r Room) Contains(x, y int) bool {
	return x > r.X && x < r.X+r.Width-1 &&
		y > r.Y && y < r.Y+r.Height-1
}

// ContainsInclusive returns true if the point is inside the room (including walls)
func (r Room) ContainsInclusive(x, y int) bool {
	return x >= r.X && x < r.X+r.Width &&
		y >= r.Y && y < r.Y+r.Height
}

// Intersects returns true if this room overlaps with another room
func (r Room) Intersects(other Room) bool {
	return r.X < other.X+other.Width &&
		r.X+r.Width > other.X &&
		r.Y < other.Y+other.Height &&
		r.Y+r.Height > other.Y
}

// IntersectsWithPadding returns true if rooms overlap including padding
func (r Room) IntersectsWithPadding(other Room, padding int) bool {
	return r.X-padding < other.X+other.Width &&
		r.X+r.Width+padding > other.X &&
		r.Y-padding < other.Y+other.Height &&
		r.Y+r.Height+padding > other.Y
}

// Corridor represents a connection between two points
type Corridor struct {
	Points []Point
}

// Level represents a single dungeon level
type Level struct {
	Width, Height int
	Tiles         [][]TileType
	Rooms         []Room
	Corridors     []Corridor
	StairsUp      *Point   // nil if no upstairs (first level)
	StairsDown    *Point   // nil if no downstairs (last level)
	Depth         int      // 0-indexed level number
	Visible       [][]bool // Currently visible tiles
	Explored      [][]bool // Previously seen tiles (for fog of war)
}

// NewLevel creates a new empty level filled with walls
func NewLevel(width, height, depth int) *Level {
	tiles := make([][]TileType, height)
	visible := make([][]bool, height)
	explored := make([][]bool, height)
	for y := range tiles {
		tiles[y] = make([]TileType, width)
		visible[y] = make([]bool, width)
		explored[y] = make([]bool, width)
		for x := range tiles[y] {
			tiles[y][x] = TileWall
		}
	}

	return &Level{
		Width:     width,
		Height:    height,
		Tiles:     tiles,
		Rooms:     make([]Room, 0),
		Corridors: make([]Corridor, 0),
		Depth:     depth,
		Visible:   visible,
		Explored:  explored,
	}
}

// GetTile returns the tile at the given position
func (l *Level) GetTile(x, y int) TileType {
	if !l.InBounds(x, y) {
		return TileWall
	}
	return l.Tiles[y][x]
}

// SetTile sets the tile at the given position
func (l *Level) SetTile(x, y int, tile TileType) {
	if l.InBounds(x, y) {
		l.Tiles[y][x] = tile
	}
}

// InBounds returns true if the position is within the level
func (l *Level) InBounds(x, y int) bool {
	return x >= 0 && x < l.Width && y >= 0 && y < l.Height
}

// IsWalkable returns true if the position can be walked on
func (l *Level) IsWalkable(x, y int) bool {
	return l.InBounds(x, y) && l.GetTile(x, y).IsWalkable()
}

// CarveRoom adds a room to the level by setting floor tiles
func (l *Level) CarveRoom(room Room) {
	// Set floor tiles for the interior
	for y := room.Y + 1; y < room.Y+room.Height-1; y++ {
		for x := room.X + 1; x < room.X+room.Width-1; x++ {
			l.SetTile(x, y, TileFloor)
		}
	}
	l.Rooms = append(l.Rooms, room)
}

// CarveCorridor creates a corridor between two points using L-shaped paths
func (l *Level) CarveCorridor(start, end Point) Corridor {
	corridor := Corridor{Points: make([]Point, 0)}

	x, y := start.X, start.Y

	// Horizontal first, then vertical
	for x != end.X {
		l.SetTile(x, y, TileCorridor)
		corridor.Points = append(corridor.Points, Point{X: x, Y: y})
		if x < end.X {
			x++
		} else {
			x--
		}
	}

	for y != end.Y {
		l.SetTile(x, y, TileCorridor)
		corridor.Points = append(corridor.Points, Point{X: x, Y: y})
		if y < end.Y {
			y++
		} else {
			y--
		}
	}

	// Set the final tile
	l.SetTile(x, y, TileCorridor)
	corridor.Points = append(corridor.Points, Point{X: x, Y: y})

	l.Corridors = append(l.Corridors, corridor)
	return corridor
}

// GetRandomFloorTile returns a random walkable floor tile
func (l *Level) GetRandomFloorTile(rng RandomSource) *Point {
	walkable := make([]Point, 0)
	for y := 0; y < l.Height; y++ {
		for x := 0; x < l.Width; x++ {
			if l.GetTile(x, y) == TileFloor {
				walkable = append(walkable, Point{X: x, Y: y})
			}
		}
	}
	if len(walkable) == 0 {
		return nil
	}
	p := walkable[rng.Intn(len(walkable))]
	return &p
}

// GetSpawnPoint returns a suitable spawn point for the player
func (l *Level) GetSpawnPoint() *Point {
	// Prefer stairs up location if it exists
	if l.StairsUp != nil {
		return l.StairsUp
	}
	// Otherwise use the center of the first room
	if len(l.Rooms) > 0 {
		center := l.Rooms[0].Center()
		return &center
	}
	return nil
}

// ClearVisible resets the visible map while preserving explored state.
func (l *Level) ClearVisible() {
	for y := 0; y < l.Height; y++ {
		for x := 0; x < l.Width; x++ {
			l.Visible[y][x] = false
		}
	}
}

// SetVisible marks a tile as visible and explored.
func (l *Level) SetVisible(x, y int) {
	if l.InBounds(x, y) {
		l.Visible[y][x] = true
		l.Explored[y][x] = true
	}
}

// IsVisible returns true if the tile is currently visible.
func (l *Level) IsVisible(x, y int) bool {
	if !l.InBounds(x, y) {
		return false
	}
	return l.Visible[y][x]
}

// IsExplored returns true if the tile has been seen before.
func (l *Level) IsExplored(x, y int) bool {
	if !l.InBounds(x, y) {
		return false
	}
	return l.Explored[y][x]
}

// GetVisibilityState returns the visibility state of a tile.
func (l *Level) GetVisibilityState(x, y int) core.VisibilityState {
	if !l.InBounds(x, y) {
		return core.VisibilityUnseen
	}
	if l.Visible[y][x] {
		return core.VisibilityVisible
	}
	if l.Explored[y][x] {
		return core.VisibilitySeen
	}
	return core.VisibilityUnseen
}

// IsOpaque returns true if the tile blocks line of sight.
func (l *Level) IsOpaque(x, y int) bool {
	if !l.InBounds(x, y) {
		return true
	}
	return !l.GetTile(x, y).IsTransparent()
}

// ComputeFOV calculates the field of view from a position using recursive shadowcasting.
func (l *Level) ComputeFOV(originX, originY, visionRadius int) {
	l.ClearVisible()

	// The origin is always visible
	l.SetVisible(originX, originY)

	// Cast light in all 8 octants using the standard shadowcasting algorithm
	for i := 0; i < 8; i++ {
		l.castLight(originX, originY, 1, 1.0, 0.0, i, visionRadius)
	}
}

// Multipliers for transforming coordinates to other octants
var octantMultipliers = [8][4]int{
	{1, 0, 0, 1},   // 0
	{0, 1, 1, 0},   // 1
	{0, -1, 1, 0},  // 2
	{-1, 0, 0, 1},  // 3
	{-1, 0, 0, -1}, // 4
	{0, -1, -1, 0}, // 5
	{0, 1, -1, 0},  // 6
	{1, 0, 0, -1},  // 7
}

// castLight performs recursive shadowcasting for a single octant.
func (l *Level) castLight(
	ox, oy int,
	row int,
	startSlope, endSlope float64,
	octant int,
	radius int,
) {
	if startSlope < endSlope {
		return
	}

	mult := octantMultipliers[octant]
	nextStartSlope := startSlope

	for j := row; j <= radius; j++ {
		blocked := false
		dy := -j

		for dx := -j; dx <= 0; dx++ {
			// Calculate slopes
			lSlope := (float64(dx) - 0.5) / (float64(dy) + 0.5)
			rSlope := (float64(dx) + 0.5) / (float64(dy) - 0.5)

			if startSlope < rSlope {
				continue
			}
			if endSlope > lSlope {
				break
			}

			// Translate to map coordinates
			ax := ox + dx*mult[0] + dy*mult[1]
			ay := oy + dx*mult[2] + dy*mult[3]

			// Check distance
			if dx*dx+dy*dy <= radius*radius {
				l.SetVisible(ax, ay)
			}

			if blocked {
				if l.IsOpaque(ax, ay) {
					nextStartSlope = rSlope
				} else {
					blocked = false
					startSlope = nextStartSlope
				}
			} else {
				if l.IsOpaque(ax, ay) && j < radius {
					blocked = true
					l.castLight(ox, oy, j+1, startSlope, lSlope, octant, radius)
					nextStartSlope = rSlope
				}
			}
		}
		if blocked {
			break
		}
	}
}

// HasLineOfSight checks if there's a clear line of sight between two points.
func (l *Level) HasLineOfSight(x1, y1, x2, y2 int) bool {
	dx := x2 - x1
	if dx < 0 {
		dx = -dx
	}
	dy := y2 - y1
	if dy < 0 {
		dy = -dy
	}

	sx := 1
	sy := 1
	if x1 > x2 {
		sx = -1
	}
	if y1 > y2 {
		sy = -1
	}

	err := dx - dy
	x, y := x1, y1

	for {
		if (x != x1 || y != y1) && (x != x2 || y != y2) {
			if l.IsOpaque(x, y) {
				return false
			}
		}

		if x == x2 && y == y2 {
			return true
		}

		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x += sx
		}
		if e2 < dx {
			err += dx
			y += sy
		}
	}
}

// Dungeon represents a complete multi-level dungeon
type Dungeon struct {
	Levels       []*Level
	CurrentLevel int
}

// NewDungeon creates a new dungeon with the specified number of levels
func NewDungeon(numLevels int) *Dungeon {
	return &Dungeon{
		Levels:       make([]*Level, 0, numLevels),
		CurrentLevel: 0,
	}
}

// AddLevel adds a level to the dungeon
func (d *Dungeon) AddLevel(level *Level) {
	d.Levels = append(d.Levels, level)
}

// GetCurrentLevel returns the current level
func (d *Dungeon) GetCurrentLevel() *Level {
	if d.CurrentLevel >= 0 && d.CurrentLevel < len(d.Levels) {
		return d.Levels[d.CurrentLevel]
	}
	return nil
}

// GoDown moves to the next level down
func (d *Dungeon) GoDown() bool {
	if d.CurrentLevel+1 < len(d.Levels) {
		d.CurrentLevel++
		return true
	}
	return false
}

// GoUp moves to the previous level up
func (d *Dungeon) GoUp() bool {
	if d.CurrentLevel > 0 {
		d.CurrentLevel--
		return true
	}
	return false
}

// RandomSource is an interface for random number generation
type RandomSource interface {
	Intn(n int) int
}
