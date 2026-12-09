package routeplanner

import "testing"

func TestLoadTiny(t *testing.T) {
	t.Skip("TODO: load testdata/tiny.gr and tiny.co and check the vertex and edge counts")
}

func TestShortestPathTiny(t *testing.T) {
	t.Skip("TODO: distance 1 to 5 is 20 and 1 to 4 is 20 on the tiny graph, for all three algorithms")
}

func TestAStarAdmissible(t *testing.T) {
	t.Skip("TODO: the straight-line heuristic never exceeds the edge weight on the tiny graph")
}

func TestNoRoute(t *testing.T) {
	t.Skip("TODO: a missing route returns \"no route\" and exit code 3")
}

func TestNearest(t *testing.T) {
	t.Skip("TODO: k nearest points of interest by graph distance")
}

func TestConnect(t *testing.T) {
	t.Skip("TODO: total cost of the network for a set of points")
}

func TestHTTPRoute(t *testing.T) {
	t.Skip("TODO: GET /route returns the JSON in the spec; 400 and 404 give an error body")
}
