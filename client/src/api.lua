local http = require("socket.http")

local api = {}

api.serverBaseURL = ""

api.init = function(baseURL)
    print("[GoTron] Client initialized")
    api.serverBaseURL = baseURL
end

local function newError(code, message)
    return {
        code = code,
        message = message
    }
end

api.checkHealth = function()
    print("[GoTron] Connecting to server...")

    local body, statusCode, headers, statusLine = http.request({
        url = api.serverBaseURL .. "/health"
    })

    if not body then
        return nil, newError(
            "CONNECTION_FAILED",
            statusLine or "Could not connect to server"
        )
    end

    if statusCode ~= 200 then
        return nil, newError(
            "HTTP_ERROR",
            "Server returned HTTP status " .. tostring(statusCode)
        )
    end

    print("[GoTron] Server health: OK")

    return true, nil
end

return api
