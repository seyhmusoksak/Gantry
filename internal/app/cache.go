package app

import (
	"strings"
	"sync"
	"time"
)

type cached[T any] struct {
	value T
	at    time.Time
}

// cache keeps answers that rarely change for a short time. Errors are not kept.
type cache[T any] struct {
	mu    sync.Mutex
	items map[string]cached[T]
}

// get returns an entry newer than maxAge if there is one, otherwise the result of load. If maxAge is zero, it
// always loads again.
func (c *cache[T]) get(key string, maxAge time.Duration, load func() (T, error)) (T, error) {
	c.mu.Lock()
	item, ok := c.items[key]
	c.mu.Unlock()
	if ok && time.Since(item.at) < maxAge {
		return item.value, nil
	}
	value, err := load()
	if err != nil {
		return value, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.items == nil {
		c.items = map[string]cached[T]{}
	}
	c.items[key] = cached[T]{value, time.Now()}
	return value, nil
}

// forget deletes the entries whose key starts with the given prefix.
func (c *cache[T]) forget(prefix string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key := range c.items {
		if strings.HasPrefix(key, prefix) {
			delete(c.items, key)
		}
	}
}
