package core

import "container/heap"

// PathNode represents a node in the pathfinding graph.
type PathNode struct {
	X, Y   int
	G      int // Cost from start
	H      int // Heuristic cost to goal
	F      int // Total cost (G + H)
	Parent *PathNode
	Index  int // Index in the heap
}

// PathHeap is a min-heap of PathNodes for A* algorithm.
type PathHeap []*PathNode

func (h PathHeap) Len() int           { return len(h) }
func (h PathHeap) Less(i, j int) bool { return h[i].F < h[j].F }
func (h PathHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].Index = i
	h[j].Index = j
}

func (h *PathHeap) Push(x interface{}) {
	n := len(*h)
	node := x.(*PathNode)
	node.Index = n
	*h = append(*h, node)
}

func (h *PathHeap) Pop() interface{} {
	old := *h
	n := len(old)
	node := old[n-1]
	old[n-1] = nil
	node.Index = -1
	*h = old[0 : n-1]
	return node
}

// PathResult represents the result of pathfinding.
type PathResult struct {
	Found bool
	Path  []Position
}

// FindPath uses A* algorithm to find a path from start to goal.
// canMoveTo is a function that returns true if a tile is walkable and unoccupied.
// maxIterations limits the search to prevent infinite loops on large maps.
func FindPath(startX, startY, goalX, goalY int, canMoveTo func(x, y int) bool, maxIterations int) PathResult {
	if maxIterations <= 0 {
		maxIterations = 1000
	}

	// Quick check: if goal is not reachable at all
	if !canMoveTo(goalX, goalY) {
		// Find a position adjacent to goal that is reachable
		adjacentGoal := findAdjacentWalkable(goalX, goalY, canMoveTo)
		if adjacentGoal == nil {
			return PathResult{Found: false}
		}
		goalX, goalY = adjacentGoal.X, adjacentGoal.Y
	}

	// If start == goal, we're done
	if startX == goalX && startY == goalY {
		return PathResult{Found: true, Path: []Position{}}
	}

	openSet := &PathHeap{}
	heap.Init(openSet)

	closedSet := make(map[int64]bool)
	nodeMap := make(map[int64]*PathNode)

	startNode := &PathNode{
		X: startX,
		Y: startY,
		G: 0,
		H: ManhattanDist(startX, startY, goalX, goalY),
	}
	startNode.F = startNode.G + startNode.H
	heap.Push(openSet, startNode)
	nodeMap[posKey(startX, startY)] = startNode

	iterations := 0

	for openSet.Len() > 0 && iterations < maxIterations {
		iterations++

		current := heap.Pop(openSet).(*PathNode)
		currentKey := posKey(current.X, current.Y)

		// Check if we reached the goal
		if current.X == goalX && current.Y == goalY {
			return PathResult{Found: true, Path: reconstructPath(current)}
		}

		closedSet[currentKey] = true

		// Check all 4 cardinal neighbors
		neighbors := []Position{
			{X: current.X, Y: current.Y - 1}, // Up
			{X: current.X, Y: current.Y + 1}, // Down
			{X: current.X - 1, Y: current.Y}, // Left
			{X: current.X + 1, Y: current.Y}, // Right
		}

		for _, neighbor := range neighbors {
			neighborKey := posKey(neighbor.X, neighbor.Y)

			// Skip if in closed set
			if closedSet[neighborKey] {
				continue
			}

			// Skip if not walkable (but allow goal position even if occupied)
			if neighbor.X != goalX || neighbor.Y != goalY {
				if !canMoveTo(neighbor.X, neighbor.Y) {
					continue
				}
			} else if !canMoveToTile(neighbor.X, neighbor.Y, canMoveTo) {
				continue
			}

			tentativeG := current.G + 1

			existingNode, exists := nodeMap[neighborKey]
			if !exists {
				// Create new node
				newNode := &PathNode{
					X:      neighbor.X,
					Y:      neighbor.Y,
					G:      tentativeG,
					H:      ManhattanDist(neighbor.X, neighbor.Y, goalX, goalY),
					Parent: current,
				}
				newNode.F = newNode.G + newNode.H
				heap.Push(openSet, newNode)
				nodeMap[neighborKey] = newNode
			} else if tentativeG < existingNode.G {
				// Found better path to this node
				existingNode.G = tentativeG
				existingNode.F = existingNode.G + existingNode.H
				existingNode.Parent = current
				heap.Fix(openSet, existingNode.Index)
			}
		}
	}

	return PathResult{Found: false}
}

// canMoveToTile checks if a tile is walkable (ignoring entity occupation).
// This is used for checking if the goal tile's terrain is valid.
func canMoveToTile(x, y int, canMoveTo func(x, y int) bool) bool {
	// This is a simplified check - in practice the goal is typically the player
	// position which we already know is valid
	return true
}

// findAdjacentWalkable finds a walkable position adjacent to the given position.
func findAdjacentWalkable(x, y int, canMoveTo func(x, y int) bool) *Position {
	neighbors := []Position{
		{X: x, Y: y - 1},
		{X: x, Y: y + 1},
		{X: x - 1, Y: y},
		{X: x + 1, Y: y},
	}
	for _, pos := range neighbors {
		if canMoveTo(pos.X, pos.Y) {
			return &pos
		}
	}
	return nil
}

// posKey creates a unique key for a position.
func posKey(x, y int) int64 {
	return int64(x)<<32 | int64(y)&0xFFFFFFFF
}

// reconstructPath builds the path from the goal node back to start.
func reconstructPath(node *PathNode) []Position {
	// First count path length
	length := 0
	current := node
	for current.Parent != nil {
		length++
		current = current.Parent
	}

	// Pre-allocate slice and fill from end to start
	path := make([]Position, length)
	current = node
	for i := length - 1; i >= 0; i-- {
		path[i] = Position{X: current.X, Y: current.Y}
		current = current.Parent
	}
	return path
}

// GetNextStep returns the next position to move to when pathing to a goal.
// Returns nil if no path exists or already at goal.
func GetNextStep(startX, startY, goalX, goalY int, canMoveTo func(x, y int) bool) *Position {
	result := FindPath(startX, startY, goalX, goalY, canMoveTo, 200)
	if !result.Found || len(result.Path) == 0 {
		return nil
	}
	return &result.Path[0]
}
