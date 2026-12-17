local http = require("socket.http")

local api = {}

api.serverBaseURL = ""

api.init = function(baseURL)
    print("[GoTron] Client initialized")
    api.serverBaseURL = baseURL
end

api.checkHealth = function()
    print("[GoTron] Connecting to server...")

    local b, c, h = http.request({
        url = api.serverBaseURL .. "/health"
    })

    if c ~= 200 then
        print("[GoTron] Server connection failed: ...")
        return
    end

    print("[GoTron] Server health: OK")
end

return api
