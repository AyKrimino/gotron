local renderer = {}

renderer.drawLabel = function (text, x, y, color)
    love.graphics.setColor(unpack(color))
    love.graphics.print(text, x, y)
end

renderer.drawInputField = function(text, x, y, width, height, focus)
    local inputWidth, inputHeight, inputX, inputY = width, height, x, y
    love.graphics.setColor(0, 0, 0.3)
    if focus then
        love.graphics.setColor(0, 0, 1)
    end
    love.graphics.rectangle(
        "line",
        inputX,
        inputY,
        inputWidth,
        inputHeight
    )

    local font = love.graphics.getFont()
    local textWidth = font:getWidth(text)
    local textHeight = font:getHeight()
    local textX, textY = center(textWidth, textHeight, inputWidth, inputHeight, inputX, inputY)
    love.graphics.setColor(0.5, 0, 0)
    love.graphics.print(text, textX, textY)
end

renderer.drawButton = function(text, x, y, width, height)
    local buttonWidth, buttonHeight, buttonX, buttonY = width, height, x, y
    love.graphics.setColor(1, 1, 1)
    love.graphics.rectangle(
        "fill",
        buttonX,
        buttonY,
        buttonWidth,
        buttonHeight
    )

    local font = love.graphics.getFont()
    local textWidth = font:getWidth(text)
    local textHeight = font:getHeight()
    local textX, textY = center(textWidth, textHeight, buttonWidth, buttonHeight, buttonX, buttonY)

    love.graphics.setColor(0.5, 0, 0)
    love.graphics.print(text, textX, textY)
end

renderer.drawArena = function(conf, arena, players)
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
