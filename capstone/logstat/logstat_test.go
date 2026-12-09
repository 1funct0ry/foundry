package logstat

import "testing"

func TestParseLine(t *testing.T) {
	t.Skip("TODO: a normal line, a quoted value, and malformed lines")
}

func TestTopExact(t *testing.T) {
	t.Skip("TODO: testdata/sample.log: top paths and counts")
}

func TestTopApproxClose(t *testing.T) {
	t.Skip("TODO: approximate counts are within the stated error bound")
}

func TestUniqExactAndApprox(t *testing.T) {
	t.Skip("TODO: distinct users, exact and approximate")
}

func TestWindowMetrics(t *testing.T) {
	t.Skip("TODO: count, max, p95, and p99 on a hand-checked window")
}

func TestRangeCount(t *testing.T) {
	t.Skip("TODO: minute-resolution counts with a level filter")
}

func TestExternalSortStable(t *testing.T) {
	t.Skip("TODO: output is sorted by time and equal times keep input order, with a tiny memory limit")
}
