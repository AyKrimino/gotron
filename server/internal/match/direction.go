package match

type Direction uint8

const (
	Up    Direction = iota // 0
	Right                  // 1
	Down                   // 2
	Left                   // 3
)

func (d Direction) String() string {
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

func (d Direction) isOppositeTo(d2 Direction) bool {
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

func (d Direction) isValid() bool {
	switch d {
	case Up, Right, Down, Left:
		return true
	}
	return false
}

func ParseDirection(d string) (Direction, error) {
	switch d {
	case "up":
		return Up, nil
	case "right":
		return Right, nil
	case "down":
		return Down, nil
	case "left":
		return Left, nil
	default:
		return 1, ErrInvalidDirection
	}
}
