package dungeon

import (
	"math/rand"
)

// GeneratorConfig holds configuration for dungeon generation
type GeneratorConfig struct {
	Width        int // Map width in tiles
	Height       int // Map height in tiles
	MinRoomSize  int // Minimum room dimension
	MaxRoomSize  int // Maximum room dimension
	MaxRooms     int // Maximum number of rooms to generate
	RoomPadding  int // Minimum space between rooms
	NumLevels    int // Number of dungeon levels
}

// DefaultConfig returns a reasonable default configuration
func DefaultConfig() GeneratorConfig {
	return GeneratorConfig{
		Width:        25, // Matches config.TilesX()
		Height:       20, // Matches config.TilesY()
		MinRoomSize:  4,
		MaxRoomSize:  8,
		MaxRooms:     8,
		RoomPadding:  1,
		NumLevels:    5,
	}
}

// Generator handles procedural dungeon generation
type Generator struct {
	Config GeneratorConfig
	rng    *rand.Rand
}

// NewGenerator creates a new dungeon generator with the given config and seed
func NewGenerator(config GeneratorConfig, seed int64) *Generator {
	return &Generator{
		Config: config,
		rng:    rand.New(rand.NewSource(seed)),
	}
}

// NewGeneratorWithRNG creates a generator with a custom RNG
func NewGeneratorWithRNG(config GeneratorConfig, rng *rand.Rand) *Generator {
	return &Generator{
		Config: config,
		rng:    rng,
	}
}

// randRange returns a random number in [min, max]
func (g *Generator) randRange(min, max int) int {
	if min >= max {
		return min
	}
	return min + g.rng.Intn(max-min+1)
}

// GenerateDungeon creates a complete multi-level dungeon
func (g *Generator) GenerateDungeon() *Dungeon {
	dungeon := NewDungeon(g.Config.NumLevels)

	for depth := 0; depth < g.Config.NumLevels; depth++ {
		level := g.GenerateLevel(depth)

		// Add stairs connections between levels
		if depth > 0 {
			// Place stairs up in this level connecting to previous level
			g.placeStairsUp(level, dungeon.Levels[depth-1])
		}
		if depth < g.Config.NumLevels-1 {
			// Place stairs down for this level
			g.placeStairsDown(level)
		}

		dungeon.AddLevel(level)
	}

	return dungeon
}

// GenerateLevel creates a single dungeon level
func (g *Generator) GenerateLevel(depth int) *Level {
	level := NewLevel(g.Config.Width, g.Config.Height, depth)
	g.generateRooms(level)
	g.connectRooms(level)
	return level
}

// generateRooms creates rooms using simple random placement
func (g *Generator) generateRooms(level *Level) {
	attempts := 0
	maxAttempts := g.Config.MaxRooms * 20 // Allow many attempts to place rooms

	for len(level.Rooms) < g.Config.MaxRooms && attempts < maxAttempts {
		attempts++

		// Generate random room dimensions
		width := g.randRange(g.Config.MinRoomSize, g.Config.MaxRoomSize)
		height := g.randRange(g.Config.MinRoomSize, g.Config.MaxRoomSize)

		// Generate random position (leaving border)
		x := g.randRange(1, g.Config.Width-width-1)
		y := g.randRange(1, g.Config.Height-height-1)

		room := Room{X: x, Y: y, Width: width, Height: height}

		// Check if room overlaps with existing rooms
		overlaps := false
		for _, existing := range level.Rooms {
			if room.IntersectsWithPadding(existing, g.Config.RoomPadding) {
				overlaps = true
				break
			}
		}

		if !overlaps {
			level.CarveRoom(room)
		}
	}
}

// connectRooms creates corridors between rooms
func (g *Generator) connectRooms(level *Level) {
	if len(level.Rooms) < 2 {
		return
	}

	// Connect each room to the next room in the list
	for i := 0; i < len(level.Rooms)-1; i++ {
		startCenter := level.Rooms[i].Center()
		endCenter := level.Rooms[i+1].Center()

		// Randomly choose to go horizontal-first or vertical-first
		if g.rng.Intn(2) == 0 {
			g.carveHorizontalThenVertical(level, startCenter, endCenter)
		} else {
			g.carveVerticalThenHorizontal(level, startCenter, endCenter)
		}
	}
}

// carveHorizontalThenVertical carves an L-shaped corridor (horizontal first)
func (g *Generator) carveHorizontalThenVertical(level *Level, start, end Point) {
	corridor := Corridor{Points: make([]Point, 0)}
	x, y := start.X, start.Y

	// Horizontal segment
	for x != end.X {
		g.carveTile(level, x, y)
		corridor.Points = append(corridor.Points, Point{X: x, Y: y})
		if x < end.X {
			x++
		} else {
			x--
		}
	}

	// Vertical segment
	for y != end.Y {
		g.carveTile(level, x, y)
		corridor.Points = append(corridor.Points, Point{X: x, Y: y})
		if y < end.Y {
			y++
		} else {
			y--
		}
	}

	// Final tile
	g.carveTile(level, x, y)
	corridor.Points = append(corridor.Points, Point{X: x, Y: y})

	level.Corridors = append(level.Corridors, corridor)
}

// carveVerticalThenHorizontal carves an L-shaped corridor (vertical first)
func (g *Generator) carveVerticalThenHorizontal(level *Level, start, end Point) {
	corridor := Corridor{Points: make([]Point, 0)}
	x, y := start.X, start.Y

	// Vertical segment
	for y != end.Y {
		g.carveTile(level, x, y)
		corridor.Points = append(corridor.Points, Point{X: x, Y: y})
		if y < end.Y {
			y++
		} else {
			y--
		}
	}

	// Horizontal segment
	for x != end.X {
		g.carveTile(level, x, y)
		corridor.Points = append(corridor.Points, Point{X: x, Y: y})
		if x < end.X {
			x++
		} else {
			x--
		}
	}

	// Final tile
	g.carveTile(level, x, y)
	corridor.Points = append(corridor.Points, Point{X: x, Y: y})

	level.Corridors = append(level.Corridors, corridor)
}

// carveTile sets a tile to corridor if it's a wall, preserving floor tiles
func (g *Generator) carveTile(level *Level, x, y int) {
	current := level.GetTile(x, y)
	if current == TileWall {
		level.SetTile(x, y, TileCorridor)
	}
}

// placeStairsUp places stairs up in the level, matching stairs down from previous level
func (g *Generator) placeStairsUp(level, previousLevel *Level) {
	if previousLevel.StairsDown != nil {
		// Try to place stairs up near the same position as previous level's stairs down
		target := *previousLevel.StairsDown
		p := g.findNearestFloor(level, target)
		if p != nil {
			level.SetTile(p.X, p.Y, TileStairsUp)
			level.StairsUp = p
		}
	} else if len(level.Rooms) > 0 {
		// Fallback: place in first room
		center := level.Rooms[0].Center()
		level.SetTile(center.X, center.Y, TileStairsUp)
		level.StairsUp = &center
	}
}

// placeStairsDown places stairs down in the level
func (g *Generator) placeStairsDown(level *Level) {
	if len(level.Rooms) < 2 {
		if len(level.Rooms) == 1 {
			// Only one room, place stairs in it
			center := level.Rooms[0].Center()
			// Offset slightly from center if stairs up is there
			if level.StairsUp != nil && level.StairsUp.X == center.X && level.StairsUp.Y == center.Y {
				center.X++
			}
			level.SetTile(center.X, center.Y, TileStairsDown)
			level.StairsDown = &center
		}
		return
	}

	// Place stairs down in the last room (furthest from start)
	lastRoom := level.Rooms[len(level.Rooms)-1]
	center := lastRoom.Center()
	level.SetTile(center.X, center.Y, TileStairsDown)
	level.StairsDown = &center
}

// findNearestFloor finds the nearest floor tile to the target position
func (g *Generator) findNearestFloor(level *Level, target Point) *Point {
	// Check target position first
	if level.GetTile(target.X, target.Y) == TileFloor {
		return &target
	}

	// Spiral outward to find nearest floor
	for radius := 1; radius < level.Width+level.Height; radius++ {
		for dy := -radius; dy <= radius; dy++ {
			for dx := -radius; dx <= radius; dx++ {
				if abs(dx) != radius && abs(dy) != radius {
					continue // Only check perimeter of square
				}
				x, y := target.X+dx, target.Y+dy
				if level.InBounds(x, y) && level.GetTile(x, y) == TileFloor {
					p := Point{X: x, Y: y}
					return &p
				}
			}
		}
	}
	return nil
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// BSPNode represents a node in the binary space partition tree
type BSPNode struct {
	X, Y          int
	Width, Height int
	Left, Right   *BSPNode
	Room          *Room
}

// BSPGenerator generates dungeons using Binary Space Partitioning
type BSPGenerator struct {
	*Generator
	MinNodeSize int // Minimum size of a BSP node
}

// NewBSPGenerator creates a new BSP-based generator
func NewBSPGenerator(config GeneratorConfig, seed int64) *BSPGenerator {
	return &BSPGenerator{
		Generator:   NewGenerator(config, seed),
		MinNodeSize: config.MinRoomSize + 2, // Room + walls
	}
}

// GenerateLevel creates a level using BSP algorithm
func (b *BSPGenerator) GenerateLevel(depth int) *Level {
	level := NewLevel(b.Config.Width, b.Config.Height, depth)

	// Create root BSP node
	root := &BSPNode{
		X:      1,
		Y:      1,
		Width:  b.Config.Width - 2,
		Height: b.Config.Height - 2,
	}

	// Split the space recursively
	b.splitNode(root, 4) // 4 levels of splitting

	// Create rooms in leaf nodes
	b.createRooms(root, level)

	// Connect rooms
	b.connectBSP(root, level)

	return level
}

// splitNode recursively splits a BSP node
func (b *BSPGenerator) splitNode(node *BSPNode, depth int) {
	if depth <= 0 {
		return
	}

	// Don't split if too small
	if node.Width < b.MinNodeSize*2 && node.Height < b.MinNodeSize*2 {
		return
	}

	// Decide split direction based on aspect ratio
	splitHorizontal := b.rng.Float32() > 0.5
	if float64(node.Width) > float64(node.Height)*1.25 {
		splitHorizontal = false
	} else if float64(node.Height) > float64(node.Width)*1.25 {
		splitHorizontal = true
	}

	if splitHorizontal && node.Height >= b.MinNodeSize*2 {
		// Split horizontally
		splitY := b.randRange(b.MinNodeSize, node.Height-b.MinNodeSize)
		node.Left = &BSPNode{
			X:      node.X,
			Y:      node.Y,
			Width:  node.Width,
			Height: splitY,
		}
		node.Right = &BSPNode{
			X:      node.X,
			Y:      node.Y + splitY,
			Width:  node.Width,
			Height: node.Height - splitY,
		}
	} else if node.Width >= b.MinNodeSize*2 {
		// Split vertically
		splitX := b.randRange(b.MinNodeSize, node.Width-b.MinNodeSize)
		node.Left = &BSPNode{
			X:      node.X,
			Y:      node.Y,
			Width:  splitX,
			Height: node.Height,
		}
		node.Right = &BSPNode{
			X:      node.X + splitX,
			Y:      node.Y,
			Width:  node.Width - splitX,
			Height: node.Height,
		}
	} else {
		return // Can't split
	}

	// Recursively split children
	b.splitNode(node.Left, depth-1)
	b.splitNode(node.Right, depth-1)
}

// createRooms creates rooms in leaf nodes of the BSP tree
func (b *BSPGenerator) createRooms(node *BSPNode, level *Level) {
	if node.Left != nil && node.Right != nil {
		// Not a leaf, recurse
		b.createRooms(node.Left, level)
		b.createRooms(node.Right, level)
		return
	}

	// Leaf node - create a room
	maxWidth := min(node.Width-2, b.Config.MaxRoomSize)
	maxHeight := min(node.Height-2, b.Config.MaxRoomSize)

	if maxWidth < b.Config.MinRoomSize || maxHeight < b.Config.MinRoomSize {
		return // Too small for a room
	}

	roomWidth := b.randRange(b.Config.MinRoomSize, maxWidth)
	roomHeight := b.randRange(b.Config.MinRoomSize, maxHeight)

	roomX := node.X + b.randRange(1, node.Width-roomWidth-1)
	roomY := node.Y + b.randRange(1, node.Height-roomHeight-1)

	room := Room{
		X:      roomX,
		Y:      roomY,
		Width:  roomWidth,
		Height: roomHeight,
	}

	level.CarveRoom(room)
	node.Room = &room
}

// connectBSP connects rooms in the BSP tree
func (b *BSPGenerator) connectBSP(node *BSPNode, level *Level) {
	if node.Left == nil || node.Right == nil {
		return
	}

	// Recurse first
	b.connectBSP(node.Left, level)
	b.connectBSP(node.Right, level)

	// Connect the two subtrees
	leftRoom := b.getRoom(node.Left)
	rightRoom := b.getRoom(node.Right)

	if leftRoom != nil && rightRoom != nil {
		start := leftRoom.Center()
		end := rightRoom.Center()

		if b.rng.Intn(2) == 0 {
			b.carveHorizontalThenVertical(level, start, end)
		} else {
			b.carveVerticalThenHorizontal(level, start, end)
		}
	}
}

// getRoom finds a room in a BSP subtree
func (b *BSPGenerator) getRoom(node *BSPNode) *Room {
	if node.Room != nil {
		return node.Room
	}
	if node.Left != nil {
		if room := b.getRoom(node.Left); room != nil {
			return room
		}
	}
	if node.Right != nil {
		return b.getRoom(node.Right)
	}
	return nil
}

// GenerateDungeon creates a multi-level dungeon using BSP
func (b *BSPGenerator) GenerateDungeon() *Dungeon {
	dungeon := NewDungeon(b.Config.NumLevels)

	for depth := 0; depth < b.Config.NumLevels; depth++ {
		level := b.GenerateLevel(depth)

		if depth > 0 {
			b.placeStairsUp(level, dungeon.Levels[depth-1])
		}
		if depth < b.Config.NumLevels-1 {
			b.placeStairsDown(level)
		}

		dungeon.AddLevel(level)
	}

	return dungeon
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
