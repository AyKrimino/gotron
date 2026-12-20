local api = require("src/api")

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

game.authenticate = function(username)
    game.next()

    local guest, err = api.createGuest(username)
    if err then
        game.error = err
        print("[GoTron] " .. err.code .. ": " .. err.message)
        game.transition("failure")
        return err
    end

    game.username = username
    game.userID = guest.user_id
    game.transition("success")

    return nil
end

game.createMatch = function(playersCount)
    local match, err = api.createMatch(playersCount)
    if err then
        game.error = err
        print("[GoTron] " .. err.code .. ": " .. err.message)
        return err
    end

    game.matchID = match.match_id
    game.playerID = match.player_id

    game.next()

    return nil
end

game.joinMatch = function(matchID)
    local response, err = api.joinMatch(matchID)
    if err then
        game.error = err
        print("[GoTron] " .. err.code .. ": " .. err.message)
        return err
    end

    game.matchID = matchID
    game.playerID = response.player_id

    game.next()

    return nil
end

game.getMatchState = function(matchID)
    local state, err = api.getMatchState(matchID)
    if err then
        game.error = err
        print("[GoTron] " .. err.code .. ": " .. err.message)
        return err
    end

    game.matchState = state

    if game.currentState == "waiting" and state.status == "ongoing" then
        game.transition("started")
    elseif game.currentState == "playing" and (state.status == "draw" or state.status == "won" or state.status == "stopped") then
        game.transition("finished")
    end

    return nil
end

return game
