package match

import "errors"

var (
	ErrOutOfBoundries                     = errors.New("out of boundries")
	ErrMatchNotFound                      = errors.New("match not found")
	ErrUnsupportedPlayersCount            = errors.New("unsupported players count")
	ErrCannotCreateMatchWhileShuttingDown = errors.New("cannot create match while shutting down")
	ErrCannotJoinMatchWhileShuttingDown   = errors.New("cannot join match while shutting down")
	ErrCannotCancelMatch                  = errors.New("cannot cancel match")
	ErrCannotCancelMatchWhileShuttingDown = errors.New("cannot cancel match while shutting down")
	ErrCannotCancelMatchInReadyState      = errors.New("cannot cancel match in ready state")
	ErrCannotCancelMatchInFinishedState   = errors.New("cannot cancel match in finished state")
	ErrCannotCancelMatchInRunningState    = errors.New("cannot cancel match in running state")
	ErrMatchAlreadyFull                   = errors.New("match already full")
	ErrMatchIsNotJoinable                 = errors.New("match is not joinable")
	ErrInvalidDirection                   = errors.New("invalid direction")
)
