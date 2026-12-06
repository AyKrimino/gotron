package match

import "errors"

var (
	ErrOutOfBoundries          = errors.New("out of boundries")
	ErrMatchNotFound           = errors.New("match not found")
	ErrUnsupportedPlayersCount = errors.New("unsupported players count")
)
