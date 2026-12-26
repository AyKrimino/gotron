local http = require("socket.http")
local cjson = require("cjson")
local ltn12 = require("ltn12")

local api = {}

local REQUEST_TIMEOUT = 5

api.serverBaseURL = ""
api.authToken = ""

local function newError(code, message, statusCode, body)
    return {
        code = code,
        message = message,
        statusCode = statusCode,
        body = body
    }
end

api.init = function(baseURL)
    print("[GoTron] Client initialized")
    api.serverBaseURL = baseURL
    http.TIMEOUT = REQUEST_TIMEOUT
end

api.request = function(method, path, data, authenticated)
    local fullURL = api.serverBaseURL .. path

    local encodedData = ""
    if data then
        encodedData = cjson.encode(data)
    end

    local reqHeaders = {
        ["content-type"] = "application/json",
        ["content-length"] = #encodedData,
        ["connection"] = "keep-alive",
        ["keep-alive"] = "timeout=5, max=200"
    }

    if authenticated then
        reqHeaders["Authorization"] = "Bearer " .. api.authToken
    end

    local responseChunks = {}


    local result, statusCode, resHeaders, statusLine = http.request({
        url = fullURL,
        headers = reqHeaders,
        method = method,
        source = ltn12.source.string(encodedData),
        sink = ltn12.sink.table(responseChunks)
    })

    local body = table.concat(responseChunks)

    if not result then
        return nil, newError(
            "CONNECTION_FAILED",
            tostring(statusCode or statusLine or "Could not connect to server"),
            nil,
            body ~= "" and body or nil
        )
    end

    if statusCode < 200 or statusCode >= 300 then
        return nil, newError(
            "HTTP_ERROR",
            "Server returned HTTP status " .. tostring(statusCode),
            statusCode,
            body
        )
    end

    if body == "" then
        return true, nil
    end

    local decodedData, decodeErr = cjson.decode(body)

    if not decodedData or decodeErr then
        return nil, newError(
            "INVALID_JSON",
            decodeErr,
            statusCode,
            body
        )
    end

    return decodedData, nil
end

api.submitCommand = function(matchID, direction)
    print("[GoTron] submitting command...")

    local directionReq = { direction = direction }

    local response, err = api.request("POST", "/matches/" .. matchID .. "/commands", directionReq, true)
    if err then
        return nil, err
    end

    print("[GoTron] command: " .. direction .. " submitted successfully")

    return response, nil
end

api.getMatchState = function(matchID)
    print("[GoTron] fetching match...")

    local state, err = api.request("GET", "/matches/" .. matchID .. "/state", nil, true)
    if err then
        return nil, err
    end

    print("[GoTron] match " .. matchID .. " state fetched successfully")

    return state, nil
end

api.joinMatch = function(matchID)
    print("[GoTron] joining match...")

    local response, err = api.request("POST", "/matches/" .. matchID .. "/join", nil, true)
    if err then
        return nil, err
    end

    print("[GoTron] match " .. matchID .. " joined successfully")

    return response, nil
end

api.cancelMatch = function(matchID)
    print("[GoTron] cancelling match...")

    local _, err = api.request("POST", "/matches/" .. matchID .. "/cancel", nil, true)
    if err then
        return nil, err
    end

    print("[GoTron] match " .. matchID .. " cancelled successfully")

    return true, nil
end

api.createMatch = function(playersCount)
    print("[GoTron] creating match...")

    local matchReq = { players_count = playersCount }

    local match, err = api.request("POST", "/matches", matchReq, true)
    if err then
        return nil, err
    end

    print("[GoTron] match " .. match.match_id .. " with " .. playersCount .. " players created successfully")

    return match, nil
end

api.createGuest = function(username)
    print("[GoTron] creating guest...")

    local guestReq = {
        username = username
    }

    local guest, err = api.request("POST", "/players/guest", guestReq, false)
    if err then
        return nil, err
    end

    api.authToken = guest.token

    print("[GoTron] guest " .. username .. " created successfully")

    return guest, nil
end

api.checkHealth = function()
    print("[GoTron] Connecting to server...")

    local response, err = api.request("GET", "/health", nil, false)
    if err then
        return nil, err
    end

    print("[GoTron] Server health: OK")

    return response, nil
end

return api
