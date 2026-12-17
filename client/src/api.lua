local http = require("socket.http")
local cjson = require("cjson")
local ltn12 = require("ltn12")

local api = {}

api.serverBaseURL = ""
api.authToken = ""

local function newError(code, message)
    return {
        code = code,
        message = message
    }
end

api.init = function(baseURL)
    print("[GoTron] Client initialized")
    api.serverBaseURL = baseURL
end

api.request = function(method, path, data, authenticated)
    local fullURL = api.serverBaseURL .. path

    local encodedData = cjson.encode(data)

    local reqHeaders = {
        ["content-type"] = "application/json",
        ["content-length"] = #encodedData,
        ["connection"] = "keep-alive",
        ["keep-alive"] = "timeout=5, max=200"
    }

    if authenticated then
        reqHeaders["Authorization"] = "Bearer " .. api.authToken
    end

    local body, statusCode, resHeaders, statusLine = http.request({
        url = fullURL,
        headers = reqHeaders,
        method = method,
        source = ltn12.source.string(encodedData)
    })

    if not body then
        return nil, newError(
            "CONNECTION_FAILED",
            statusLine or "Could not connect to server"
        )
    end

    for key, value in pairs(resHeaders) do
        print(key, value)
    end

    print(body, statusCode, resHeaders, statusLine)

    return body, nil
end

api.checkHealth = function()
    print("[GoTron] Connecting to server...")

    local b, err = api.request("GET", "/health", nil, false)
    if not b or err ~= nil then
        return nil, newError(
            "CONNECTION_FAILED",
            "Could not connect to server"
        )
    end

    print("[GoTron] Server health: OK")

    return true, nil
end

return api
