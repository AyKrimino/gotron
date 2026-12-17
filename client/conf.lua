local config = {}

config.window_title = "GoTron"
config.window_width = 1000
config.window_height = 750
config.is_window_resizable = false

function love.conf(t)
    t.window.title = config.window_title
    t.window.width = config.window_width
    t.window.height = config.window_height
    t.window.resizable = config.is_window_resizable
end

return config
