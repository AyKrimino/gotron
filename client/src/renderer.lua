local renderer = {}

renderer.initArena = function(rows, cols)
    local arena = {}

    for i = 1, rows do
        arena[i] = {}
        for j = 1, cols do
            arena[i][j] = 0
        end
    end

    arena[15][5] = 1  -- player 1 spawn position
    arena[15][34] = 2 -- player 2 spawn position

    return arena
end

renderer.draw = function(conf, arena, players)
    local rows, cols = #arena, #arena[1]

    -- local windowWidth, windowHeight = love.graphics.getDimensions()

    local gap = math.floor(conf.windowWidth / cols)
    love.graphics.setColor(0.004, 0.376, 0.533)
    for i = 1, cols - 1 do
        love.graphics.line(i * gap, 0, i * gap, conf.windowHeight)
    end
    for i = 1, rows - 1 do
        love.graphics.line(0, i * gap, conf.windowWidth, i * gap)
    end

    love.graphics.setColor(1, 1, 1)
    for i = 1, rows do
        for j = 1, cols do
            local currCell = arena[i][j]

            love.graphics.setColor(unpack(players[currCell].color))
            love.graphics.rectangle(
                "fill",
                (j - 1) * gap + 4,
                (i - 1) * gap + 4,
                gap - 8,
                gap - 8
            )
        end
    end
end

return renderer
