package weather

import (
	"context"
	"log"
	"sync"
	"time"
)

// retryAfterFailure keeps a flaky network from turning into a request every
// minute.
const retryAfterFailure = 5 * time.Minute

// Cache holds the latest good Report and refreshes it when it gets old. If a
// refresh fails, it keeps serving the last good Report.
type Cache struct {
	fetch  func(context.Context) (Report, error)
	maxAge time.Duration
	logger *log.Logger

	mu          sync.Mutex
	report      Report
	have        bool
	fetchedAt   time.Time
	lastAttempt time.Time
}

func NewCache(fetch func(context.Context) (Report, error), maxAge time.Duration, logger *log.Logger) *Cache {
	return &Cache{fetch: fetch, maxAge: maxAge, logger: logger}
}

// Get returns the cached report, refreshing it first if it is older than
// maxAge. The bool is false only if no fetch has ever succeeded.
func (c *Cache) Get(ctx context.Context, now time.Time) (Report, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	fresh := c.have && now.Sub(c.fetchedAt) < c.maxAge
	recentlyFailed := !c.lastAttempt.IsZero() && c.lastAttempt.After(c.fetchedAt) && now.Sub(c.lastAttempt) < retryAfterFailure
	if fresh || recentlyFailed {
		return c.report, c.have
	}

	c.lastAttempt = now
	r, err := c.fetch(ctx)
	if err != nil {
		c.logger.Printf("weather fetch failed: %v", err)
		return c.report, c.have
	}
	c.report, c.have, c.fetchedAt = r, true, now
	return c.report, true
}
