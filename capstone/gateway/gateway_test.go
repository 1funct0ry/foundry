package gateway

import "testing"

func TestConfigCheck(t *testing.T) {
	t.Skip("TODO: testdata/gateway.json is valid; each kind of bad file gives its own message")
}

func TestRouting(t *testing.T) {
	t.Skip("TODO: static, :name, and *rest patterns; 404 and 405")
}

func TestRateLimit429(t *testing.T) {
	t.Skip("TODO: 429 with Retry-After and the JSON body after the limit")
}

func TestCacheHit(t *testing.T) {
	t.Skip("TODO: the second GET has X-Cache: HIT")
}

func TestHashBalanceSticky(t *testing.T) {
	t.Skip("TODO: the same client key goes to the same upstream")
}

func TestUpstreamDown502(t *testing.T) {
	t.Skip("TODO: a dead upstream gives 502 or a retry on another upstream")
}

func TestBlocklist403(t *testing.T) {
	t.Skip("TODO: a blocked key gives 403")
}
