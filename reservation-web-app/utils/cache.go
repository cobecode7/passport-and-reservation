package utils

import (
	"sync"
	"time"
)

// CacheItem represents a cached item with expiry
type CacheItem struct {
	Value      interface{}
	Expiration int64
}

// IsExpired checks if the cache item has expired
func (item *CacheItem) IsExpired() bool {
	return time.Now().Unix() > item.Expiration
}

// InMemoryCache represents a simple in-memory cache
type InMemoryCache struct {
	items map[string]*CacheItem
	mutex sync.RWMutex
}

// NewInMemoryCache creates a new in-memory cache
func NewInMemoryCache() *InMemoryCache {
	cache := &InMemoryCache{
		items: make(map[string]*CacheItem),
	}
	
	// Start cleanup goroutine to remove expired items periodically
	go cache.cleanup()
	
	return cache
}

// Set adds an item to the cache with a specified duration
func (c *InMemoryCache) Set(key string, value interface{}, duration time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	expiration := time.Now().Unix() + int64(duration.Seconds())
	c.items[key] = &CacheItem{
		Value:      value,
		Expiration: expiration,
	}
}

// Get retrieves an item from the cache
func (c *InMemoryCache) Get(key string) (interface{}, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	
	item, found := c.items[key]
	if !found {
		return nil, false
	}
	
	if item.IsExpired() {
		return nil, false
	}
	
	return item.Value, true
}

// Delete removes an item from the cache
func (c *InMemoryCache) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	delete(c.items, key)
}

// cleanup removes expired items from the cache
func (c *InMemoryCache) cleanup() {
	ticker := time.NewTicker(5 * time.Minute) // Clean up every 5 minutes
	defer ticker.Stop()
	
	for range ticker.C {
		c.mutex.Lock()
		for key, item := range c.items {
			if item.IsExpired() {
				delete(c.items, key)
			}
		}
		c.mutex.Unlock()
	}
}

// Clear removes all items from the cache
func (c *InMemoryCache) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	c.items = make(map[string]*CacheItem)
}

// Cache instance
var cache = NewInMemoryCache()

// GetCache returns the global cache instance
func GetCache() *InMemoryCache {
	return cache
}