package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cachedData map[string]cacheEntry
	mu         *sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) Cache {
	ncache := Cache{
		cachedData: map[string]cacheEntry{},
		mu:         &sync.Mutex{},
	}
	go ncache.reapLoop(interval)
	return ncache
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, ok := c.cachedData[key]
	return data.val, ok
}

func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cachedData[key] = cacheEntry{
		createdAt: time.Now(),
		val:       value,
	}
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		c.reap(time.Now(), interval)
	}
}

func (c *Cache) reap(now time.Time, last time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.cachedData {
		if v.createdAt.Before(now.Add(-last)) {
			delete(c.cachedData, k)
		}
	}
}
