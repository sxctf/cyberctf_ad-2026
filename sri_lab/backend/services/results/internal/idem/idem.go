package idem

import (
	"sync"
	"time"

	resultsv1 "nii-portal/gen/go/nii/results/v1"
)

const (
	defaultTTL = 5 * time.Minute
	maxEntries = 10_000
)

type entry struct {
	exp *resultsv1.Experiment
	at  time.Time
}

type Cache struct {
	mu     sync.Mutex
	byUser map[string]entry
	byKey  map[string]entry
	ttl    time.Duration
	now    func() time.Time
}

func New() *Cache {
	return &Cache{byUser: map[string]entry{}, byKey: map[string]entry{}, ttl: defaultTTL, now: time.Now}
}

func userKey(userID, key string) string { return userID + "\x00" + key }

func (c *Cache) Lookup(userID, key string) (*resultsv1.Experiment, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.get(c.byUser, userKey(userID, key))
}

func (c *Cache) Store(userID, key string, exp *resultsv1.Experiment) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.byKey) >= maxEntries {
		c.evict()
	}
	e := entry{exp: exp, at: c.now()}
	c.byUser[userKey(userID, key)] = e
	c.byKey[key] = e
}

func (c *Cache) Resolve(userID, key string) (*resultsv1.Experiment, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return resolve(c, userID, key)
}

func (c *Cache) get(m map[string]entry, k string) (*resultsv1.Experiment, bool) {
	e, ok := m[k]
	if !ok {
		return nil, false
	}
	if c.now().Sub(e.at) > c.ttl {
		delete(m, k)
		return nil, false
	}
	return e.exp, true
}

func (c *Cache) evict() {
	cut := c.now()
	for k, e := range c.byUser {
		if cut.Sub(e.at) > c.ttl {
			delete(c.byUser, k)
		}
	}
	for k, e := range c.byKey {
		if cut.Sub(e.at) > c.ttl {
			delete(c.byKey, k)
		}
	}
}
