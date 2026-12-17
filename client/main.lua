local conf = require("conf")

function love.load()
    Counter = 0
end

function love.update(dt)
    Counter = Counter + 1
end

function love.draw()
    love.graphics.setColor(0, 0.4, 0.4)
    love.graphics.rectangle("fill", 12, 34, conf.window_width, conf.window_height)
    -- love.graphics.print(conf.window_title, 400, 300)
    love.graphics.setColor(0, 0, 0)
    love.graphics.print(tostring(Counter), 400, 300)
end

function love.keypressed(key, scancode, isrepeat)
    if key == "escape" then
        love.event.quit()
    end
end
