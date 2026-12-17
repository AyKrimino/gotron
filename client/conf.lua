local config = {}

config.windowTitle = "GoTron"
config.windowWidth = 1000
config.windowHeight = 750
config.isWindowResizable = false

function love.conf(t)
    t.window.title = config.windowTitle
    t.window.width = config.windowWidth
    t.window.height = config.windowHeight
    t.window.resizable = config.isWindowResizable
end

return config
