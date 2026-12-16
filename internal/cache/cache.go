package cache

import "time"

type entry struct {
	value     any
	expiresAt time.Time
	fetchedAt time.Time
}

type TTLCache struct {
	m map[string]entry
}

func New() *TTLCache {
	return &TTLCache{m: make(map[string]entry)}
}

func (c *TTLCache) Get(key string) (value any, fetchedAt time.Time, ok bool) {
	e, ok := c.m[key]

	if !ok {
		return nil, time.Time{}, false
	}

	if !time.Now().Before(e.expiresAt) {
		delete(c.m, key)
		return nil, time.Time{}, false
	}

	return e.value, e.fetchedAt, true
}

func (c *TTLCache) Set(key string, value any, ttl time.Duration) {
	now := time.Now()

	c.m[key] = entry{
		value:     value,
		expiresAt: now.Add(ttl),
		fetchedAt: now,
	}
}
