local game = {}

local states = {
    menu = {
        onEnter = function()
            print("Enter username and choose an action")
        end,
        transitions = {
            next = "authenticating"
        },
    },
    authenticating = {
        onEnter = function()
            print("Create guest session")
        end,
        transitions = {
            success = "lobby",
            failure = "menu"
        },
    },
    lobby = {
        onEnter = function()
            print("Choose create or join")
        end,
        transitions = {
            next = "waiting"
        },
    },
    waiting = {
        onEnter = function()
            print("Wait for the second player")
        end,
        transitions = {
            started = "playing",
            cancel = "lobby"
        },
    },
    playing = {
        onEnter = function()
            print("Actual gameplay")
        end,
        transitions = {
            finished = "finished"
        },
    },
    finished = {
        onEnter = function()
            print("Display match result")
        end,
        transitions = {
            next = "menu"
        },
    },
}

game.init = function()
    game.states = states
    game.currentState = "menu"

    game.username = nil
    game.matchID = nil
    game.playerID = nil
    game.userID = nil
    game.matchState = nil
    game.error = nil
    game.result = nil

    game.enterCurrentState()
end

game.enterCurrentState = function()
    game.states[game.currentState].onEnter()
end

game.next = function()
    local currentState = game.states[game.currentState]
    local nextState = currentState.transitions.next

    if not nextState or not game.states[nextState] then
        return nil, "invalid next state"
    end

    game.currentState = nextState
    game.enterCurrentState()

    return true
end

game.transition = function(event)
    local currentState = game.states[game.currentState]
    local nextState = currentState.transitions[event]

    if not nextState or not game.states[nextState] then
        return nil, "Invalid transition: " .. tostring(event)
    end

    game.currentState = nextState
    game.enterCurrentState()

    return true
end

game.setMatch = function(matchID, playerID)
    game.matchID = matchID
    game.playerID = playerID
    game.next()
end

game.setGuest = function(userID, username)
    game.userID = userID
    game.username = username
    game.transition("success")
end

game.setCurrentMatchFinished = function()
    if game.matchState.status == "draw" then
        game.result = "draw"
    elseif game.matchState.status == "won" then
        if game.matchState.winner_id == game.playerID then
            game.result = "win"
        else
            game.result = "lose"
        end
    elseif game.matchState.status == "stopped" then
        game.result = "stopped"
    end

    game.transition("finished")
end

game.reset = function()
    game.matchID = nil
    game.playerID = nil
    game.matchState = nil
    game.error = nil
    game.result = nil
end

game.authenticate = function(username)
    game.next()

    game.username = username

    return nil
end

return game
