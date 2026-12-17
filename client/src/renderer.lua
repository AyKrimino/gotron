local renderer = {}

renderer.draw = function(conf)
    local rows, cols = 30, 40
    local arena = {}

    -- local windowWidth, windowHeight = love.graphics.getDimensions()

    local gap = math.floor(conf.window_width / cols)
    love.graphics.setColor(0.004, 0.376, 0.533)
    for i = 1, cols - 1 do
        love.graphics.line(i * gap, 0, i * gap, conf.window_height)
    end
    for i = 1, rows - 1 do
        love.graphics.line(0, i * gap, conf.window_width, i * gap)
    end

    for i = 1, rows do
        arena[i] = {}
        for j = 1, cols do
            arena[i][j] = 0
        end
    end

    arena[15][5] = 1  -- player 1 spawn position
    arena[15][34] = 2 -- player 2 spawn position

    love.graphics.setColor(1, 1, 1)
    for i = 1, rows do
        for j = 1, cols do
            love.graphics.print(arena[i][j], (j - 1) * gap + math.floor(gap / 3), (i - 1) * gap + math.floor(gap / 5))
        end
    end
end

return renderer
