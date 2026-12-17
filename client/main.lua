local conf = require("conf")
local renderer = require("src/renderer")

function love.load()
end

function love.update(dt)
end

function love.draw()
    love.graphics.setColor(0.012, 0, 0.071)
    love.graphics.rectangle("fill", 0, 0, conf.window_width, conf.window_height)
    renderer.draw(conf)
end

function love.keypressed(key, scancode, isrepeat)
    if key == "escape" then
        love.event.quit()
    end
end
