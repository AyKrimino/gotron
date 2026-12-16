package match

type player struct {
	trailID       int8
	currDirection Direction
	currX         int
	currY         int
	alive         bool
	joined        bool
}

func newPlayer(trailID int8, initialDirection Direction, initialX, initialY int) *player {
	return &player{
		trailID:       trailID,
		currDirection: initialDirection,
		currX:         initialX,
		currY:         initialY,
		alive:         true,
		joined:        false,
	}
}

func (p *player) getNextPosition(dir Direction) (int, int) {
	x, y := p.currX, p.currY

	if dir.isOppositeTo(p.currDirection) {
		// if new direction is opposite to player's direction, we keep the currDirection
		dir = p.currDirection
	}

	switch dir {
	case Up:
		y -= 1
	case Right:
		x += 1
	case Down:
		y += 1
	case Left:
		x -= 1
	}
	return x, y
}

func (p *player) moveTo(newDir Direction, newX, newY int) {
	p.currDirection = newDir
	p.currX, p.currY = newX, newY
}

func (p *player) setPlayerJoined() {
	p.joined = true
}
