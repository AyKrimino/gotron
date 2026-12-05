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
	case Up:
	case Right:
	case Down:
	case Left:
		return true
	}
	return false
}
