package cache

import (
	"sync"
	"time"
)

type entry struct {
	value     any
	expiresAt int64 // unix nano; 0 means no expiry
}

// MemoryCache is a low-overhead, concurrency-safe in-memory TTL cache.
type MemoryCache struct {
	mu    sync.RWMutex
	items map[string]entry
}

// NewMemoryCache creates a MemoryCache and starts a lightweight background eviction loop.
func NewMemoryCache() *MemoryCache {
	c := &MemoryCache{
		items: make(map[string]entry, 256),
	}
	go c.evictLoop()
	return c
}

// Set stores a value with an optional TTL (0 = no expiration).
func (c *MemoryCache) Set(key string, value any, ttl time.Duration) {
	var exp int64
	if ttl > 0 {
		exp = time.Now().Add(ttl).UnixNano()
	}
	c.mu.Lock()
	c.items[key] = entry{value: value, expiresAt: exp}
	c.mu.Unlock()
}

// Get retrieves a cached value if present and not expired.
func (c *MemoryCache) Get(key string) (any, bool) {
	c.mu.RLock()
	it, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if it.expiresAt > 0 && time.Now().UnixNano() > it.expiresAt {
		c.Delete(key)
		return nil, false
	}
	return it.value, true
}

// Delete removes a key from the cache.
func (c *MemoryCache) Delete(key string) {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
}

func (c *MemoryCache) evictLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now().UnixNano()
		c.mu.Lock()
		for k, v := range c.items {
			if v.expiresAt > 0 && now > v.expiresAt {
				delete(c.items, k)
			}
		}
		c.mu.Unlock()
	}
}
