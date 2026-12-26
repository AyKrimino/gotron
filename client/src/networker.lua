local api = require("src/api")

local function processRequests()
    while true do
        local req = love.thread.getChannel("requests"):demand()
        local resCh = love.thread.getChannel("responses")

        api.authToken = req.args.token

        if req.name == "get_match_state" then
            local state, err = api.getMatchState(req.args.matchID)
            resCh:push({ id = req.id, name = req.name, data = state, error = err })
        elseif req.name == "create_guest" then
            local guest, err = api.createGuest(req.args.username)
            resCh:push({ id = req.id, name = req.name, data = guest, error = err })
        elseif req.name == "create_match" then
            local match, err = api.createMatch(req.args.playersCount)
            resCh:push({ id = req.id, name = req.name, data = match, error = err })
        elseif req.name == "join_match" then
            local response, err = api.joinMatch(req.args.matchID)
            resCh:push({ id = req.id, name = req.name, data = response, error = err })
        elseif req.name == "cancel_match" then
            local response, err = api.cancelMatch(req.args.matchID)
            resCh:push({ id = req.id, name = req.name, data = response, error = err })
        elseif req.name == "submit_command" then
            local _, err = api.submitCommand(req.args.matchID, req.args.direction)
            if err then
                resCh:push({ id = req.id, name = req.name, data = nil, error = err })
            else
                resCh:push({ id = req.id, name = req.name, data = { message = "command submitted successfully" }, error = nil })
            end
        end
    end
end

local function start(...)
    api.init(...)

    local success, err = api.checkHealth()
    if not success then
        local resCh = love.thread.getChannel("responses")
        resCh:push({ name = "health_check", error = err })
    else
        processRequests()
    end
end

start(...)
