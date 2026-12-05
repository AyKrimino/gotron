package match

type command struct {
	playerID  int8
	direction direction
}

func (c command) isValid() bool {
	return c.direction.isValid()
}

type inputHandler struct {
    commandCh chan command
}

func newInputHandler() *inputHandler {
    return &inputHandler{
        commandCh: make(chan command, 10),
    }
}

func (i *inputHandler) submit(cmd command) {
    i.commandCh <- cmd
}
