package match

type direction uint8

const (
	Up direction = iota
	Right
	Down
	Left
)

func (d direction) isOppositeTo(d2 direction) bool {
	switch d2 {
	case Up:
		return d == Down
	case Right:
		return d == Left
	case Down:
		return d == Up
	case Left:
		return d == Right
	default:
		return false
	}
}

func (d direction) isValid() bool {
	switch d {
	case Up, Right, Down, Left:
		return true
	}
	return false
}

func (d direction) String() string {
	switch d {
	case Up:
		return "up"
	case Right:
		return "right"
	case Down:
		return "down"
	case Left:
		return "left"
	default:
		return "unknown"
	}
}
