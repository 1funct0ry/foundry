package minivcs

import "testing"

func TestStoreDedup(t *testing.T) {
	t.Skip("TODO: two equal files give one object")
}

func TestCommitAndLog(t *testing.T) {
	t.Skip("TODO: topological order with a merge commit that has two parents")
}

func TestUnifiedDiff(t *testing.T) {
	t.Skip("TODO: hunks and context lines against testdata/merge")
}

func TestMergeBase(t *testing.T) {
	t.Skip("TODO: nearest common ancestor on a small graph")
}

func TestThreeWayMerge(t *testing.T) {
	t.Skip("TODO: testdata/merge/base.txt, ours.txt, theirs.txt give merged.txt")
}

func TestMergeConflict(t *testing.T) {
	t.Skip("TODO: testdata/merge/conflict_ours.txt and conflict_theirs.txt give conflict.txt")
}

func TestAbbreviatedID(t *testing.T) {
	t.Skip("TODO: unique, ambiguous, and unknown prefixes")
}

func TestSessionIntegration(t *testing.T) {
	t.Skip("TODO: init, add, commit, branch, change, merge, and a conflict in a temporary folder")
}
