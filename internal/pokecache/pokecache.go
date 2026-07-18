package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	entries  map[string]cacheEntry
	mux      sync.Mutex
	duration time.Duration
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{
		entries:  make(map[string]cacheEntry),
		mux:      sync.Mutex{},
		duration: interval,
	}
	go cache.reapLoop()
	return &cache
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.duration)
	for tick := range ticker.C {
		cutoff := tick.Add(-c.duration)
		c.mux.Lock()
		for key, entry := range c.entries {
			if entry.createdAt.Before(cutoff) {
				delete(c.entries, key)
			}
		}
		c.mux.Unlock()
	}
}

func (c *Cache) Add(key string, value []byte) {
	entry := cacheEntry{
		createdAt: time.Now(),
		val:       value,
	}
	c.mux.Lock()
	defer c.mux.Unlock()
	c.entries[key] = entry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	defer c.mux.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	return entry.val, ok
}
