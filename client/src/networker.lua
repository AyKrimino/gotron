local api = require("src/api")

local function processRequests()
    while true do
        local req = love.thread.getChannel("requests"):demand()
        local resCh = love.thread.getChannel("responses")

        api.authToken = req.args.token

        if req.name == "get_match_state" then
            local state, err = api.getMatchState(req.args.matchID)
            if err then
                resCh:push({
                    id = req.id,
                    name = req.name,
                    data = nil,
                    error = err,
                })
            else
                resCh:push({
                    id = req.id,
                    name = req.name,
                    data = state,
                    error = nil,
                })
            end
        elseif req.name == "submit_command" then
            local _, err = api.submitCommand(req.args.matchID, req.args.direction)
            if err then
                resCh:push({
                    id = req.id,
                    name = req.name,
                    response = nil,
                    error = err,
                })
            else
                resCh:push({
                    id = req.id,
                    name = req.name,
                    response = { message = "command submitted successfully" },
                    error = nil,
                })
            end
        end
    end
end

local function start(...)
    -- local baseURL = ...
    api.init(...)

    local success, err = api.checkHealth()
    if not success then
        local resCh = love.thread.getChannel("responses")
        resCh:push({ response = nil, error = err })
    else
        processRequests()
    end
end

start(...)
