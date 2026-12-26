local net = {}

net.thread = nil
net.reqCh = nil
net.resCh = nil


net.init = function(baseURL)
    net.reqCh = love.thread.getChannel("requests")
    net.resCh = love.thread.getChannel("responses")

    net.thread = love.thread.newThread("src/networker.lua")
    net.thread:start(baseURL)
end

net.submitCommand = function(reqID, matchID, direction, token)
    net.reqCh:push({
        id = reqID,
        name = "submit_command",
        args = {
            matchID = matchID,
            direction = direction,
            token = token,
        },
    })
end

net.authenticate = function(reqID, username)
    net.reqCh:push({ id = reqID, name = "create_guest", args = { username = username } })
end

net.createMatch = function(reqID, playersCount, token)
    net.reqCh:push({ id = reqID, name = "create_match", args = { playersCount = playersCount, token = token } })
end

net.joinMatch = function(reqID, matchID, token)
    net.reqCh:push({ id = reqID, name = "join_match", args = { matchID = matchID, token = token } })
end

net.cancelMatch = function(reqID, matchID, token)
    net.reqCh:push({ id = reqID, name = "cancel_match", args = { matchID = matchID, token = token } })
end

net.requestMatchState = function(reqID, matchID, token)
    net.reqCh:push({
        id = reqID,
        name = "get_match_state",
        args = {
            matchID = matchID,
            token = token,
        }
    })
end

net.getResponses = function()
    return net.resCh:pop()
end

return net
