package kvstore

// TODO: The data store. Use ShardedMap (Module 34) for the data, a heap
// (Module 14) for expiry times, and an LRU or LFU policy (Module 9) to
// limit memory. A key that has expired must never be returned.
