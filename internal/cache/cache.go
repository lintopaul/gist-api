package cache

import (
	"sync"
	"time"
)

type item struct {
	value  interface{}
	expiry time.Time
}

type Cache struct {
	data map[string]item
	mu   sync.RWMutex
	ttl  time.Duration
}

func NewCache(ttl time.Duration) *Cache {
	return &Cache{
		data: make(map[string]item),
		ttl:  ttl,
	}
}

func (c *Cache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = item{
		value:  value,
		expiry: time.Now().Add(c.ttl),
	}
}

func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	it, found := c.data[key]
	if !found || time.Now().After(it.expiry) {
		return nil, false
	}

	return it.value, true
}
