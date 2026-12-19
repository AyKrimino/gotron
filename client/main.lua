local conf = require("conf")
local renderer = require("src/renderer")
local api = require("src/api")
local game = require("src/game")

function center(width, height, parentWidth, parentHeight, parentX, parentY)
    return parentX + (parentWidth / 2) - (width / 2),
        parentY + (parentHeight / 2) - (height / 2)
end

local rows, cols = 30, 40
local arena = {}
local players = {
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
local buttonWidth, buttonHeight = 400, 60
local buttonX, buttonY = center(buttonWidth, buttonHeight, conf.windowWidth, conf.windowHeight, 0, 0)
local inputWidth, inputHeight = 400, 60
local inputX, inputY = buttonX, buttonY - 80
local username = ""
local error = ""
local focus = false

local function initArena()
    for i = 1, rows do
        arena[i] = {}
        for j = 1, cols do
            arena[i][j] = 0
        end
    end

    arena[16][6] = 1  -- player 1 spawn position
    arena[16][35] = 2 -- player 2 spawn position
end

local function handleCreateGuest()
    if username == "" then
        error = "Username is required."
        return
    end

    err = game.authenticate(username)
    if err then
        error = game.error.message
    end
end

function love.load()
    initArena(rows, cols)

    api.init(conf.serverBaseURL)
    local success, err = api.checkHealth()

    if not success then
        print("[GoTron] " .. err.code .. ": " .. err.message)
        love.event.quit()
        return
    end

    game.init()
end

function love.update(dt)
end

function love.draw()
    local state = game.currentState

    if state == "menu" then
        love.graphics.print("[DEBUG] State: menu", 10, 10)
        love.graphics.print(username, 10, 50)
        renderer.drawLabel("USERNAME", inputX, inputY - 30, { 0, 0, 1 })
        renderer.drawInputField(username, inputX, inputY, inputWidth, inputHeight, focus)
        renderer.drawButton("Create Guest", buttonX, buttonY, buttonWidth, buttonHeight)
        renderer.drawLabel(error, buttonX, buttonY + buttonHeight + 10, { 1, 0, 0 })
    elseif state == "authenticating" then
        love.graphics.print("[DEBUG] State: authenticating", 10, 10)
    elseif state == "lobby" then
        love.graphics.print("[DEBUG] State: lobby", 10, 10)
    elseif state == "waiting" then
        love.graphics.print("[DEBUG] State: waiting", 10, 10)
    elseif state == "playing" then
        love.graphics.setColor(0.012, 0, 0.071)
        love.graphics.rectangle("fill", 0, 0, conf.windowWidth, conf.windowHeight)

        renderer.drawArena(conf, arena, players)
        love.graphics.setColor(1, 1, 1)
        love.graphics.print("[DEBUG] State: playing", 10, 10)
    elseif state == "finished" then
        love.graphics.print("[DEBUG] State: finished", 10, 10)
    end
end

function love.keypressed(key, scancode, isrepeat)
    if key == "escape" then
        love.event.quit()
    end

    if key == "backspace" and focus then
        username = string.sub(username, 0, #username - 1)
    end

    -- 1	Trigger authentication
    if key == "1" then
        game.transition("next")
        -- 2	Trigger successful authentication
    elseif key == "2" then
        game.transition("success")
        -- 3	Move to waiting
    elseif key == "3" then
        game.transition("next")
        -- 4	Move to playing
    elseif key == "4" then
        game.transition("started")
        -- 5	Move to finished
    elseif key == "5" then
        game.transition("finished")
        -- 0	Return to menu
    elseif key == "0" then
        game.transition("next")
    end
end

function love.mousepressed(x, y, button)
    if button == 1 then
        if x >= buttonX and x <= buttonX + buttonWidth and
            y >= buttonY and y <= buttonY + buttonHeight
        then
            -- print("[DEBUG] create guest pressed")
            -- game.transition("next")
            handleCreateGuest()
        end

        if x >= inputX and x <= inputX + inputWidth and
            y >= inputY and y <= inputY + inputHeight
        then
            focus = true
        else
            focus = false
        end
    end
end

function love.textinput(t)
    if focus then
        username = username .. t
    end
    love.keyboard.setKeyRepeat(true)
end
