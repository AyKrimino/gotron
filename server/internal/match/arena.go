package match

type arena struct {
	height int
	width  int
	grid   [][]int8
}

func newArena(rows, cols int, players ...*player) *arena {
	grid := make([][]int8, rows)
	for i := range grid {
		grid[i] = make([]int8, cols)
	}

	for _, player := range players {
		grid[player.currY][player.currX] = player.trailID
	}

	return &arena{
		grid:   grid,
		height: rows,
		width:  cols,
	}
}

func (a *arena) isInBoundries(x, y int) bool {
	if x >= a.width || x < 0 || y >= a.height || y < 0 {
		return false
	}
	return true
}

func (a *arena) isCellOccupied(x, y int) bool {
	return a.isInBoundries(x, y) && a.grid[y][x] != cellEmpty
}

func (a *arena) markCell(trailID int8, x, y int) error {
	if !a.isInBoundries(x, y) {
		return ErrOutOfBoundries
	}

	a.grid[y][x] = trailID
	return nil
}
