package gateway

// TODO: The handler that connects everything. Order: blocklist, route,
// method, rate limit, cache, balancer, upstream. Set the headers
// X-Upstream, X-Cache, X-RateLimit-Limit, X-RateLimit-Remaining, and Retry-
// After.
