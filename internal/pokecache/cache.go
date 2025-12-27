package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	val       []byte
	createdAt time.Time
}

type Cache struct {
	entries map[string]cacheEntry
	mtx     *sync.RWMutex
}

func (c *Cache) Add(key string, value []byte) {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	c.entries[key] = cacheEntry{
		val:       value,
		createdAt: time.Now(),
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mtx.RLock()
	defer c.mtx.RUnlock()
	cache, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	return cache.val, true
}

func (c *Cache) ReadLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		tickTime := <-ticker.C
		c.mtx.RLock()

		for key, value := range c.entries {
			if tickTime.Sub(value.createdAt) >= interval {
				delete(c.entries, key)
			}
		}

		c.mtx.RUnlock()
	}
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		mtx:     &sync.RWMutex{},
		entries: map[string]cacheEntry{},
	}

	go cache.ReadLoop(interval)
	return cache
}
