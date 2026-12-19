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
    love.graphics.setColor(0.012, 0, 0.071)
    love.graphics.rectangle("fill", 0, 0, conf.windowWidth, conf.windowHeight)
    -- renderer.drawArena(conf, arena, players)
    renderer.drawButton("myBtfdslmkj qn", buttonX, buttonY, buttonWidth, buttonHeight)
end

function love.keypressed(key, scancode, isrepeat)
    if key == "escape" then
        love.event.quit()
    end
end

function love.mousepressed(x, y, button)
    if button == 1
        and x >= buttonX and x <= buttonX + buttonWidth
        and y >= buttonY and y <= buttonY + buttonHeight
    then
        print("button pressed")
    end
end
