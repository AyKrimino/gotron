package match

type command struct {
	playerID  int8
	direction direction
}

func (c command) isValid() bool {
	return c.direction.isValid()
}

// type matchReq struct {
// 	playerCount uint8
// }

type inputHandler struct {
	commandCh      chan command
	// matchRequestCh chan matchReq
}

func newInputHandler() *inputHandler {
	return &inputHandler{
		commandCh:      make(chan command, 24),
		// matchRequestCh: make(chan matchReq, 32),
	}
}

func (i *inputHandler) submitCommand(cmd command) {
	i.commandCh <- cmd
}

func (i *inputHandler) receiveCommand() command {
	return <-i.commandCh
}

// func (i *inputHandler) submitMatch(req matchReq) {
// 	i.matchRequestCh <- req
// }
//
// func (i *inputHandler) receiveMatch() matchReq {
// 	return <-i.matchRequestCh
// }
