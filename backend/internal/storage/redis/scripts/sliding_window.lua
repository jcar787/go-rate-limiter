-- KEYS[1] = Redis key (e.g. "sliding:user123")
-- ARGV[1] = current timestamp (ms)
-- ARGV[2] = window size (ms)
-- ARGV[3] = limit (int)

local key       = KEYS[1]
local now       = tonumber(ARGV[1])
local window    = tonumber(ARGV[2])
local limit     = tonumber(ARGV[3])
local minScore  = now - window

-- remove old entries
redis.call("ZREMRANGEBYSCORE", key, 0, minScore)

-- count current entries
local count = redis.call("ZCARD", key)

if count < limit then
  -- add new entry
  redis.call("ZADD", key, now, now)
  redis.call("PEXPIRE", key, window)
  return {1, count + 1}
else
  return {0, count}
end
