package minisearch

import "testing"

func TestTokenize(t *testing.T) {
	t.Skip("TODO: case, punctuation, unicode, and stop words")
}

func TestIndexRoundTrip(t *testing.T) {
	t.Skip("TODO: write and read an index of testdata/docs")
}

func TestBooleanQueries(t *testing.T) {
	t.Skip("TODO: AND, OR, and NOT")
}

func TestPhraseQuery(t *testing.T) {
	t.Skip("TODO: words next to each other, in order")
}

func TestPrefixQuery(t *testing.T) {
	t.Skip("TODO: pre* matches every term with that prefix")
}

func TestBM25Order(t *testing.T) {
	t.Skip("TODO: a hand-computed ranking on testdata/docs")
}

func TestDidYouMean(t *testing.T) {
	t.Skip("TODO: a misspelled term gives a suggestion")
}
