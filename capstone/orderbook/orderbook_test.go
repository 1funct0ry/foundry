package orderbook

import "testing"

func TestSession1(t *testing.T) {
	t.Skip("TODO: replay testdata/session1.in with depth 2 and compare with testdata/session1.out")
}

func TestPriceTimePriority(t *testing.T) {
	t.Skip("TODO: two orders at one price match in arrival order")
}

func TestTradeAtMakerPrice(t *testing.T) {
	t.Skip("TODO: the trade price is the price of the waiting order")
}

func TestMarketOrderRemainder(t *testing.T) {
	t.Skip("TODO: the rest of a market order is canceled")
}

func TestAmendPriority(t *testing.T) {
	t.Skip("TODO: a lower quantity keeps the place; a higher quantity goes to the end")
}

func TestRejects(t *testing.T) {
	t.Skip("TODO: duplicate_id, unknown_id, bad_qty, and bad_price")
}

func TestPropertyRandomStream(t *testing.T) {
	t.Skip("TODO: level totals equal the sum of orders, best bid < best ask, and no duplicate ids")
}
