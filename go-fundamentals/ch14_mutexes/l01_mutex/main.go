package main

import (
	"sync"
	"time"
)

// safeCounter protects a standard Go map using a standard exclusive sync.Mutex.
// Only ONE goroutine (whether reading or writing) can access counts at a time.
type safeCounter struct {
	counts map[string]int
	// Pointer receiver isn't used on methods below, so mu MUST be a pointer
	// (*sync.Mutex) so all copies of safeCounter share the exact same lock.
	mu *sync.Mutex
}

// inc acquires an exclusive lock before calling slowIncrement.
// Without this lock, concurrent goroutines would read the same stale tempCounter
// during the 1-microsecond sleep and overwrite each other's increments.
func (sc safeCounter) inc(key string) {
	sc.mu.Lock()         // Block until no other goroutine holds the lock
	defer sc.mu.Unlock() // Guarantee lock release when inc() finishes
	sc.slowIncrement(key)
}

// val acquires the SAME exclusive lock to read a key safely.
// Even though val() only reads, sync.Mutex has no separate read lock, so
// concurrent val() calls must wait in single file behind each other and inc().
func (sc safeCounter) val(key string) int {
	sc.mu.Lock()         // Block until exclusive access is granted
	defer sc.mu.Unlock() // Guarantee lock release when val() returns
	return sc.slowVal(key)
}

// don't touch below this line

// slowIncrement simulates a non-atomic read-modify-write operation.
// The 1-microsecond pause widens the window where a data race would occur without a mutex.
func (sc safeCounter) slowIncrement(key string) {
	tempCounter := sc.counts[key]
	time.Sleep(time.Microsecond)
	tempCounter++
	sc.counts[key] = tempCounter
}

// slowVal simulates a slow read operation on the shared map.
func (sc safeCounter) slowVal(key string) int {
	time.Sleep(time.Microsecond)
	return sc.counts[key]
}
