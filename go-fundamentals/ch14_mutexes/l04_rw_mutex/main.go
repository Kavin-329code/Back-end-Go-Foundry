package main

import (
	"sync"
	"time"
)

// safeCounter upgrades the lock to a Reader/Writer mutex (*sync.RWMutex).
// Multiple readers can inspect counts simultaneously, while writers still get
// strict exclusive access.
type safeCounter struct {
	counts map[string]int
	mu     *sync.RWMutex
}

// val reads a single key using RLock (Read Lock).
// Unlimited goroutines can call val() and total() at the exact same time,
// while still pausing automatically whenever a writer holds Lock().
func (sc safeCounter) val(key string) int {
	sc.mu.RLock()         // Shared read lock: overlaps with other RLock() calls
	defer sc.mu.RUnlock() // Release read lock on return
	return sc.counts[key]
}

// total sums all values in the map using RLock (Read Lock).
// Prevents any writer from adding or deleting keys while we iterate over the map,
// without blocking other concurrent readers.
func (sc safeCounter) total() int {
	sc.mu.RLock()         // Shared read lock
	defer sc.mu.RUnlock() // Release read lock on return
	sum := 0
	for _, count := range sc.counts {
		sum += count
	}
	return sum
}

// reset removes a key from the map using an exclusive write Lock().
// Deleting mutates the map, so Lock() waits for all active readers to finish
// and blocks new readers/writers until delete() completes.
func (sc safeCounter) reset(key string) {
	sc.mu.Lock()         // Exclusive write lock
	defer sc.mu.Unlock() // Release write lock on return
	delete(sc.counts, key)
}

// don't touch below this line

func (sc safeCounter) inc(key string) {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	sc.slowIncrement(key)
}

func (sc safeCounter) slowIncrement(key string) {
	tempCounter := sc.counts[key]
	time.Sleep(time.Microsecond)
	tempCounter++
	sc.counts[key] = tempCounter
}
