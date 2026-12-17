local conf = require("conf")
local renderer = require("src/renderer")
local api = require("src/api")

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

function love.load()
    arena = renderer.initArena(rows, cols)
    api.init(conf.serverBaseURL)
    api.checkHealth()
end

function love.update(dt)
end

function love.draw()
    love.graphics.setColor(0.012, 0, 0.071)
    love.graphics.rectangle("fill", 0, 0, conf.windowWidth, conf.windowHeight)
    renderer.draw(conf, arena, players)
end

function love.keypressed(key, scancode, isrepeat)
    if key == "escape" then
        love.event.quit()
    end
end
