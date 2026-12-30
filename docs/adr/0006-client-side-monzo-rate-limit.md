# Client-side rate limit for the Monzo developer API

Monzo documents only `429 Too Many Requests` and does not publish a numeric quota. Community reports show 429s after roughly 30 requests in 5 minutes, with the block lasting 10 minutes or more. Hitting that limit would stall login and later Split runs, so every API call goes through one client-side token bucket (default 1 request/second, burst 5) and retries 429 and 5xx with exponential backoff, honouring `Retry-After`. The limit is conservative on purpose: a slower client is cheaper than a 10-minute lockout.

## Considered Options

- **No client-side limiter, only retry on 429**: rejected, retries still burn the undocumented quota and can extend the lockout.
- **Match the Open Banking 100 req/s TPP limit**: rejected, that quota belongs to a different API.
