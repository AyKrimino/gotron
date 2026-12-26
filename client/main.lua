local conf = require("conf")
local renderer = require("src/renderer")
local api = require("src/api")
local game = require("src/game")
local net = require("src/net")

local colors = {
    [0] = {
        color = { 0.012, 0, 0.071 }
    },
    [1] = {
        color = { 0.0, 0.85, 0.75 }
    },
    [2] = {
        color = { 1.0, 0.45, 0.15 }
    }
}
local username = ""
local menuErr = ""
local menuFocus = false
local matchID = ""
local lobbyErr = ""
local lobbyFocus = false
local reqID = 1
local authenticationPending = false
local matchStatePending = false
local lobbyPending = false
local waitingPending = false
local pendingMatchStateID = -1
local pendingAuthID = -1
local pendingLobbyID = -1
local pendingWaitingID = -1

local function handleCreateGuest()
    if username == "" then
        menuErr = "Username is required."
        return
    end

    if not authenticationPending then
        net.authenticate(reqID, username)
        pendingAuthID = reqID
        reqID = reqID + 1

        game.authenticate(username)

        username = ""
        menuErr = ""
        menuFocus = false
        authenticationPending = true
    end
end

local function handleCreateMatch()
    local playersCount = 2 -- TODO: support more players

    if not lobbyPending then
        net.createMatch(reqID, playersCount, api.authToken)
        pendingLobbyID = reqID
        reqID = reqID + 1
        lobbyPending = true
        lobbyErr = ""
    end
end

local function handleJoinMatch()
    if matchID == "" then
        lobbyErr = "Match ID is required."
        return
    end

    if not lobbyPending then
        net.joinMatch(reqID, matchID, api.authToken)
        pendingLobbyID = reqID
        reqID = reqID + 1
        lobbyPending = true
        lobbyErr = ""
        lobbyFocus = false
        matchID = ""
    end
end

function love.load()
    love.keyboard.setKeyRepeat(true)

    net.init(conf.serverBaseURL)

    renderer.menu.init(conf)
    renderer.lobby.init(conf)
    renderer.waiting.init(conf)
    renderer.finished.init(conf)

    game.init()
end

local t = 0.0
local delta = 0.1
function love.update(dt)
    t = t + dt
    if t >= delta then
        t = t - delta
        if game.currentState == "waiting" or game.currentState == "playing" then
            if not matchStatePending then
                net.requestMatchState(reqID, game.matchID, api.authToken)
                matchStatePending = true
                pendingMatchStateID = reqID
                reqID = reqID + 1
            end
        end
    end

    while true do
        local response = net.getResponses()
        if not response then
            return
        end

        if response.error then
            print("[GoTron] " .. response.error.message)
            game.error = response.error

            if response.name == "health_check" then
                love.event.quit()
            end

            if response.id == pendingWaitingID and response.name == "cancel_match" then
                waitingPending = false
            end

            if response.id == pendingAuthID then
                menuErr = response.error.message
                authenticationPending = false

                if response.name == "create_guest" then
                    game.transition("failure")
                end
            end

            if response.id == pendingLobbyID then
                lobbyErr = response.error.message
                lobbyPending = false
            end

            if response.id == pendingMatchStateID then
                matchStatePending = false
            end
        end

        if response.id == pendingLobbyID then
            lobbyPending = false

            -- response.name == "create_match" or response.name == "join_match"
            if response.data then
                game.setMatch(response.data.match_id, response.data.player_id)
            end
        end

        if response.id == pendingWaitingID and response.name == "cancel_match" and response.data then
            waitingPending = false

            local success, err = game.transition("cancel")
            if not success then
                print(err)
            end
        end

        if response.name == "create_guest" and response.id == pendingAuthID then
            authenticationPending = false

            if response.data then
                api.authToken = response.data.token
                game.setGuest(response.data.user_id, response.data.username)
            end
        end

        if response.name == "get_match_state" and response.id == pendingMatchStateID then
            matchStatePending = false

            if response.data then
                game.matchState = response.data

                if game.currentState == "waiting" and game.matchState.status == "ongoing" then
                    game.transition("started")
                elseif game.currentState == "playing" and (game.matchState.status == "draw" or game.matchState.status == "won" or game.matchState.status == "stopped") then
                    game.setCurrentMatchFinished()
                end
            end
        end
    end
end

function love.draw()
    local state = game.currentState

    if state == "menu" then
        renderer.menu.draw(username, menuErr, menuFocus)
    elseif state == "authenticating" then
        love.graphics.print("[DEBUG] State: authenticating", 10, 10)
    elseif state == "lobby" then
        renderer.lobby.draw(matchID, lobbyErr, lobbyFocus)
    elseif state == "waiting" then
        renderer.waiting.draw(
            game.matchID,
            game.matchState and game.matchState.curr_players_count or "",
            game.matchState and game.matchState.max_players_count or "",
            game.matchState and game.matchState.status or ""
        )
    elseif state == "playing" then
        love.graphics.setColor(0.012, 0, 0.071)
        love.graphics.rectangle("fill", 0, 0, conf.windowWidth, conf.windowHeight)

        renderer.drawArena(conf, game.matchState.arena.grid, game.matchState.players, colors)
        love.graphics.setColor(1, 1, 1)
        love.graphics.print("[DEBUG] State: playing", 10, 10)
    elseif state == "finished" then
        renderer.finished.draw(game.matchID, game.result)
    end
end

function love.keypressed(key, scancode, isrepeat)
    if key == "escape" then
        love.event.quit()
    end

    -- logic works only for ASCII strings
    if key == "backspace" then
        if game.currentState == "menu" and menuFocus then
            username = string.sub(username, 0, #username - 1)
        end
        if game.currentState == "lobby" and lobbyFocus then
            matchID = string.sub(matchID, 0, #matchID - 1)
        end
    end

    if key == "return" then
        if menuFocus then
            handleCreateGuest()
        end
        if lobbyFocus then
            handleJoinMatch()
        end
    end

    if game.currentState == "playing" then
        if scancode == "w" or key == "up" then
            net.submitCommand(reqID, game.matchID, "up", api.authToken)
            reqID = reqID + 1
        end
        if scancode == "d" or key == "right" then
            net.submitCommand(reqID, game.matchID, "right", api.authToken)
            reqID = reqID + 1
        end
        if scancode == "s" or key == "down" then
            net.submitCommand(reqID, game.matchID, "down", api.authToken)
            reqID = reqID + 1
        end
        if scancode == "a" or key == "left" then
            net.submitCommand(reqID, game.matchID, "left", api.authToken)
            reqID = reqID + 1
        end
    end
end

function love.mousepressed(x, y, button)
    if game.currentState == "menu" then
        local createGuest, inputFocus = renderer.menu.handleMousePressed(x, y, button)
        if createGuest then
            handleCreateGuest()
        end
        if inputFocus ~= nil then
            menuFocus = inputFocus
        end
    elseif game.currentState == "lobby" then
        local createMatch, joinMatch, inputFocus = renderer.lobby.handleMousePressed(x, y, button)
        if createMatch then
            handleCreateMatch()
        end
        if joinMatch then
            handleJoinMatch()
        end
        if inputFocus ~= nil then
            lobbyFocus = inputFocus
        end
    elseif game.currentState == "waiting" then
        local cancel = renderer.waiting.handleMousePressed(x, y, button)
        if cancel and not waitingPending then
            net.cancelMatch(reqID, game.matchID, api.authToken)
            pendingWaitingID = reqID
            waitingPending = true
            reqID = reqID + 1
        end
    elseif game.currentState == "finished" then
        local backToMenu = renderer.finished.handleMousePressed(x, y, button)
        if backToMenu then
            game.reset()
            matchID = ""
            lobbyErr = ""
            lobbyFocus = false
            local success, err = game.next()
            if not success then
                print(err)
            end
            -- keep the same guest session
            game.next()
            game.transition("success")
        end
    end
end

function love.textinput(t)
    if game.currentState == "menu" and menuFocus then
        username = username .. t
    end
    if game.currentState == "lobby" and lobbyFocus then
        matchID = matchID .. t
    end
end
