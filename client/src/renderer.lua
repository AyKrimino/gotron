local renderer = {}

renderer.menu = {}

local menu = renderer.menu

menu.init = function(conf)
    menu.buttonWidth = 400
    menu.buttonHeight = 60
    menu.inputWidth = 400
    menu.inputHeight = 60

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

renderer.lobby = {}

local lobby = renderer.lobby

lobby.init = function(conf)
    lobby.buttonWidth = 400
    lobby.buttonHeight = 60
    lobby.inputWidth = 400
    lobby.inputHeight = 60

    lobby.createMatchButtonX, lobby.createMatchButtonY = renderer.center(
        lobby.buttonWidth, lobby.buttonHeight,
        conf.windowWidth, conf.windowHeight, 0, 0
    )
    lobby.createMatchButtonY = lobby.createMatchButtonY - 200
    lobby.inputX = lobby.createMatchButtonX
    lobby.inputY = lobby.createMatchButtonY + lobby.buttonHeight + 20

    lobby.joinMatchButtonX = lobby.createMatchButtonX
    lobby.joinMatchButtonY = lobby.inputY + lobby.buttonHeight + 20
end

lobby.draw = function(matchID, error, focus)
    renderer.drawLabel("GoTron Game", 0, 0, { 0, 0, 1 })

    renderer.drawLabel(
        "Create a match",
        lobby.createMatchButtonX,
        lobby.createMatchButtonY - 30,
        { 0, 0, 1 }
    )
    renderer.drawButton(
        "Create Match",
        lobby.createMatchButtonX,
        lobby.createMatchButtonY,
        lobby.buttonWidth,
        lobby.buttonHeight
    )

    renderer.drawLabel(
        "Join a match",
        lobby.inputX,
        lobby.inputY - 20,
        { 0, 0, 1 }
    )
    renderer.drawInputField(
        matchID,
        lobby.inputX,
        lobby.inputY,
        lobby.inputWidth,
        lobby.inputHeight,
        focus
    )
    renderer.drawButton(
        "Join Match",
        lobby.joinMatchButtonX,
        lobby.joinMatchButtonY,
        lobby.buttonWidth,
        lobby.buttonHeight
    )

    renderer.drawLabel(
        error,
        lobby.joinMatchButtonX,
        lobby.joinMatchButtonY + lobby.buttonHeight + 10,
        { 1, 0, 0 }
    )
end

lobby.handleMousePressed = function(x, y, button)
    if button ~= 1 then
        return nil
    end

    local createMatch = x >= lobby.createMatchButtonX and x <= lobby.createMatchButtonX + lobby.buttonWidth and
        y >= lobby.createMatchButtonY and y <= lobby.createMatchButtonY + lobby.buttonHeight

    local joinMatch = x >= lobby.joinMatchButtonX and x <= lobby.joinMatchButtonX + lobby.buttonWidth and
        y >= lobby.joinMatchButtonY and y <= lobby.joinMatchButtonY + lobby.buttonHeight

    local focus = x >= lobby.inputX and x <= lobby.inputX + lobby.inputWidth and
        y >= lobby.inputY and y <= lobby.inputY + lobby.inputHeight

    return createMatch, joinMatch, focus
end

renderer.waiting = {}

local waiting = renderer.waiting

waiting.init = function(conf)
    waiting.buttonWidth = 400
    waiting.buttonHeight = 60
    waiting.buttonX, waiting.buttonY = renderer.center(
        waiting.buttonWidth, waiting.buttonHeight,
        conf.windowWidth, conf.windowHeight, 0, 0
    )
end

waiting.draw = function(matchID, currPlayersCount, maxPlayersCount, status)
    renderer.drawLabel("GoTron Game", 10, 0, { 0, 0, 1 })

    renderer.drawLabel("waiting for opponent...", 10, 30, { 0, 0, 1 })

    renderer.drawLabel("Match ID", 10, 50, { 0, 1, 1 })
    renderer.drawLabel("Match-" .. matchID, 10, 70, { 0, 0, 1 })

    renderer.drawLabel(
        "Players " .. currPlayersCount .. "/" .. maxPlayersCount,
        10,
        90,
        { 0, 1, 1 }
    )

    renderer.drawLabel("Status " .. status, 10, 110, { 0, 0, 1 })

    renderer.drawButton(
        "CANCEL",
        waiting.buttonX,
        waiting.buttonY,
        waiting.buttonWidth,
        waiting.buttonHeight
    )
end

waiting.handleMousePressed = function(x, y, button)
    if button ~= 1 then
        return nil
    end

    local btn = x >= waiting.buttonX and x <= waiting.buttonX + waiting.buttonWidth and
        y >= waiting.buttonY and y <= waiting.buttonY + waiting.buttonHeight

    return btn
end

renderer.finished = {}

local finished = renderer.finished

finished.init = function(conf)
    finished.buttonWidth = 400
    finished.buttonHeight = 60
    finished.buttonX, finished.buttonY = renderer.center(
        finished.buttonWidth, finished.buttonHeight,
        conf.windowWidth, conf.windowHeight, 0, 0
    )
end

finished.draw = function(matchID, result)
    renderer.drawLabel("Match " .. matchID, 10, 0, { 0, 0, 1 })

    if result == "win" then
        renderer.drawLabel("You Win", 10, 30, { 0, 1, 0 })
    elseif result == "lose" then
        renderer.drawLabel("You Lose", 10, 30, { 1, 0, 0 })
    elseif result == "draw" then
        renderer.drawLabel("Draw Match", 10, 30, { 0.1, 0.1, 0.1 })
    elseif result == "stopped" then
        renderer.drawLabel("Match Stopped", 10, 30, { 0.5, 0, 0.5 })
    end

    renderer.drawButton(
        "Back To Menu",
        finished.buttonX,
        finished.buttonY,
        finished.buttonWidth,
        finished.buttonHeight
    )
end

finished.handleMousePressed = function(x, y, button)
    if button ~= 1 then
        return nil
    end

    local btn = x >= finished.buttonX and x <= finished.buttonX + finished.buttonWidth and
        y >= finished.buttonY and y <= finished.buttonY + finished.buttonHeight

    return btn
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

renderer.drawArena = function(conf, arena, players, colors)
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

            love.graphics.setColor(unpack(colors[currCell].color))
            love.graphics.rectangle(
                "fill",
                (j - 1) * gap + 4,
                (i - 1) * gap + 4,
                gap - 8,
                gap - 8
            )

            if currCell ~= 0 then
                for k = 1, #players do
                    if players[k].x + 1 == j and players[k].y + 1 == i then
                        love.graphics.setColor(1, 1, 1)
                        love.graphics.polygon(
                            "fill",
                            (j - 1) * gap + 5,
                            (i - 1) * gap + 5,
                            (j - 1) * gap + 14,
                            (i - 1) * gap + 5,
                            (j - 1) * gap + 5,
                            (i - 1) * gap + 14
                        )
                    end
                end
            end
        end
    end
end

return renderer
