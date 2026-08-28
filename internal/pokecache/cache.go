package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cacheStored map[string]cacheEntry
	mu          sync.RWMutex
}

type cacheEntry struct {
	createAt time.Time
	valList  []byte
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := (*c).cacheStored[key]
	if ok {
		return
	}
	(*c).cacheStored[key] = cacheEntry{createAt: time.Now(), valList: val}

}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := (*c).cacheStored[key]
	if !ok {
		return nil, false
	}
	return val.valList, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for t := range ticker.C {
		c.mu.Lock()
		for key, entry := range c.cacheStored {
			if t.Sub(entry.createAt) > interval {
				delete(c.cacheStored, key)
			}
		}
		c.mu.Unlock()
	}
}

func NewCache(interval time.Duration) *Cache {
	c := Cache{
		cacheStored: make(map[string]cacheEntry),
		mu:          sync.RWMutex{},
	}
	go c.reapLoop(interval)
	return &c
}
