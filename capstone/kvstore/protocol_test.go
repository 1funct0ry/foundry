package kvstore

import "testing"

func TestSession(t *testing.T) {
	t.Skip("TODO: replay testdata/session.in and compare with testdata/session.out")
}

func TestErrors(t *testing.T) {
	t.Skip("TODO: unknown command, wrong argument count, and wrong key type give different ERR messages")
}

func TestZSet(t *testing.T) {
	t.Skip("TODO: ZADD, ZREM, ZSCORE, ZRANK, and ZRANGE with negative indexes")
}
