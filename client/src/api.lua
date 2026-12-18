local http = require("socket.http")
local cjson = require("cjson")
local ltn12 = require("ltn12")

local api = {}

local REQUEST_TIMEOUT = 5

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

    if not result then
        return nil, newError(
            "CONNECTION_FAILED",
            statusLine or "Could not connect to server"
        )
    end

    local body = table.concat(responseChunks)

    if statusCode < 200 or statusCode >= 300 then
        return nil, newError(
            "HTTP_ERROR",
            "Server returned HTTP status " .. tostring(statusCode) .. ": " .. body
        )
    end

    local decodedData, decodeErr = cjson.decode(body)

    if not decodedData or decodeErr then
        return nil, newError(
            "INVALID_JSON",
            decodeErr
        )
    end

    return decodedData, nil
end

api.submitCommand = function(matchID, direction)
    print("[GoTron] submitting command...")

    local directionReq = {direction = direction}

    local _, err = api.request("POST", "/matches/"..matchID.."/commands", directionReq, true)
    if err then
        return false, err
    end

    print("[GoTron] command: " .. direction .. " submitted successfully")

    return true, nil
end

api.getMatchState = function(matchID)
    print("[GoTron] fetching match...")

    local state, err = api.request("GET", "/matches/" .. matchID .. "/state", nil, true)
    if err then
        return false, err
    end

    print("[GoTron] match " .. matchID .. " state fetched successfully")

    return state, nil
end

api.joinMatch = function(matchID)
    print("[GoTron] joining match...")

    local _, err = api.request("POST", "/matches/" .. matchID .. "/join", nil, true)
    if err then
        return false, err
    end

    print("[GoTron] match " .. matchID .. " joined successfully")

    return matchID, nil
end

api.createMatch = function(playersCount)
    print("[GoTron] creating match...")

    local matchReq = { players_count = playersCount }

    local match, err = api.request("POST", "/matches", matchReq, true)
    if err then
        return false, err
    end

    print("[GoTron] match " .. match.match_id .. " with " .. playersCount .. " players created successfully")

    return match.match_id, nil
end

api.createGuest = function(username)
    print("[GoTron] creating guest...")

    local guestReq = {
        username = username
    }

    local guest, err = api.request("POST", "/players/guest", guestReq, false)
    if err then
        return false, err
    end

    api.authToken = guest.token

    print("[GoTron] guest " .. username .. " created successfully")

    return guest, nil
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
