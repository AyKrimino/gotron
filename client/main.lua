local conf = require("conf")
local renderer = require("src/renderer")

local arena = {}
local rows, cols = 30, 40

function love.load()
    arena = renderer.initArena(rows, cols)
end

function love.update(dt)
end

function love.draw()
    love.graphics.setColor(0.012, 0, 0.071)
    love.graphics.rectangle("fill", 0, 0, conf.windowWidth, conf.windowHeight)
    renderer.draw(conf, arena)
end

function love.keypressed(key, scancode, isrepeat)
    if key == "escape" then
        love.event.quit()
    end
end
