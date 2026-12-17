package pokecache

import (
	"sync"
	"time"
)

// cacheEntry stores the raw cached bytes alongside the exact timestamp
// when the item was added so reapLoop knows when it expires.
type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

// Cache holds cached entries protected by a mutex because Add, Get,
// and the background reapLoop goroutine all access the map concurrently.
type Cache struct {
	cache map[string]cacheEntry
	mu    *sync.Mutex
}

// NewCache creates a Cache and starts a background goroutine (reapLoop)
// that cleans up entries older than `interval` on every tick.
func NewCache(interval time.Duration) Cache {
	c := Cache{
		cache: make(map[string]cacheEntry),
		mu:    &sync.Mutex{},
	}

	// Run reapLoop concurrently in the background so it doesn't block the program.
	go c.reapLoop(interval)

	return c
}

// Add inserts or overwrites a cacheEntry with the current UTC timestamp.
func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = cacheEntry{
		createdAt: time.Now().UTC(),
		val:       val,
	}
}

// Get retrieves the raw byte slice for `key` if present.
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.cache[key]
	return entry.val, ok
}

// reapLoop listens on a time.Ticker channel and triggers reap() once per interval.
func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.reap(time.Now().UTC(), interval)
	}
}

// reap locks the map and deletes any entry created before (now - last).
func (c *Cache) reap(now time.Time, last time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.cache {
		if v.createdAt.Before(now.Add(-last)) {
			delete(c.cache, k)
		}
	}
}
