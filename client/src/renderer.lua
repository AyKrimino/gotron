local renderer = {}

renderer.menu = {}

local menu = renderer.menu

menu.buttonWidth = 400
menu.buttonHeight = 60
menu.inputWidth = 400
menu.inputHeight = 60

menu.init = function(conf)
    menu.buttonX, menu.buttonY = renderer.center(
        menu.buttonWidth, menu.buttonHeight,
        conf.windowWidth, conf.windowHeight, 0, 0
    )

    menu.inputX = menu.buttonX
    menu.inputY = menu.buttonY - 80
end

menu.draw = function(username, error, focus)
    renderer.drawLabel("USERNAME", menu.inputX, menu.inputY - 30, { 0, 0, 1 })
    renderer.drawInputField(username, menu.inputX, menu.inputY, menu.inputWidth, menu.inputHeight, focus)
    renderer.drawButton("Create Guest", menu.buttonX, menu.buttonY, menu.buttonWidth, menu.buttonHeight)
    renderer.drawLabel(error, menu.buttonX, menu.buttonY + menu.buttonHeight + 10, { 1, 0, 0 })
end

menu.handleMousePressed = function(x, y, button)
    if button ~= 1 then
        return nil
    end

    local createGuest = x >= menu.buttonX and x <= menu.buttonX + menu.buttonWidth and
        y >= menu.buttonY and y <= menu.buttonY + menu.buttonHeight

    local focus = x >= menu.inputX and x <= menu.inputX + menu.inputWidth and
        y >= menu.inputY and y <= menu.inputY + menu.inputHeight

    return createGuest, focus
end

renderer.center = function(width, height, parentWidth, parentHeight, parentX, parentY)
    return parentX + (parentWidth / 2) - (width / 2),
        parentY + (parentHeight / 2) - (height / 2)
end

renderer.drawLabel = function(text, x, y, color)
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
    local textX, textY = renderer.center(textWidth, textHeight, inputWidth, inputHeight, inputX, inputY)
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
    local textX, textY = renderer.center(textWidth, textHeight, buttonWidth, buttonHeight, buttonX, buttonY)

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
