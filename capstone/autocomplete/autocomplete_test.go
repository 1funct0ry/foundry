package autocomplete

import "testing"

func TestLoadWordList(t *testing.T) {
	t.Skip("TODO: testdata/words.tsv: sums, skipped lines, and a bad line with its number")
}

func TestTopKPrefix(t *testing.T) {
	t.Skip("TODO: the k most frequent words for a prefix, with ties in a fixed order")
}

func TestFuzzyOneEdit(t *testing.T) {
	t.Skip("TODO: a prefix with one spelling error finds words; exact matches come first")
}

func TestSelectionChangesRanking(t *testing.T) {
	t.Skip("TODO: POST /select raises the rank of a word without a rebuild")
}

func TestCache(t *testing.T) {
	t.Skip("TODO: a repeated prefix is a cache hit")
}

func TestHTTPSuggest(t *testing.T) {
	t.Skip("TODO: the JSON in the spec; k out of range gives 400")
}
