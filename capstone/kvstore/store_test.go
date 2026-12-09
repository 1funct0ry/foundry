package kvstore

import "testing"

func TestSetGetDel(t *testing.T) {
	t.Skip("TODO: SET, GET, and DEL on one key and on many keys")
}

func TestExpireAndTTL(t *testing.T) {
	t.Skip("TODO: EXPIRE, TTL values 1, -1, -2, and no read of an expired key")
}

func TestKeysPrefix(t *testing.T) {
	t.Skip("TODO: KEYS prefix* and KEYS * in sorted order")
}

func TestEvictionLRU(t *testing.T) {
	t.Skip("TODO: the memory limit evicts the least recently used key")
}

func TestEvictionLFU(t *testing.T) {
	t.Skip("TODO: the memory limit evicts the least frequently used key")
}

func TestSnapshotRoundTrip(t *testing.T) {
	t.Skip("TODO: save, load, and skip expired keys")
}
