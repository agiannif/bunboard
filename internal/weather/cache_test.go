package weather

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"
	"time"
)

func TestCacheRefreshAndKeepLastGood(t *testing.T) {
	var logs bytes.Buffer
	calls := 0
	fail := false
	fetch := func(context.Context) (Report, error) {
		calls++
		if fail {
			return Report{}, errors.New("network down")
		}
		return Report{AQI: calls}, nil
	}
	c := NewCache(fetch, 30*time.Minute, log.New(&logs, "", 0))
	ctx := context.Background()
	t0 := time.Date(2026, 12, 5, 7, 0, 0, 0, time.UTC)

	r, ok := c.Get(ctx, t0)
	if !ok || r.AQI != 1 {
		t.Fatalf("first Get = %+v, %v", r, ok)
	}
	if r, _ = c.Get(ctx, t0.Add(29*time.Minute)); calls != 1 || r.AQI != 1 {
		t.Errorf("refetched within maxAge: calls=%d", calls)
	}
	if r, _ = c.Get(ctx, t0.Add(30*time.Minute)); calls != 2 || r.AQI != 2 {
		t.Errorf("no refetch after maxAge: calls=%d aqi=%d", calls, r.AQI)
	}

	fail = true
	t1 := t0.Add(61 * time.Minute)
	r, ok = c.Get(ctx, t1)
	if !ok || r.AQI != 2 {
		t.Errorf("failed refetch should return last good: %+v, %v", r, ok)
	}
	if n := strings.Count(logs.String(), "\n"); n != 1 || !strings.Contains(logs.String(), "network down") {
		t.Errorf("logs = %q", logs.String())
	}

	// Failures are retried at most every 5 minutes.
	c.Get(ctx, t1.Add(4*time.Minute))
	if calls != 3 {
		t.Errorf("retried too soon: calls=%d", calls)
	}
	c.Get(ctx, t1.Add(5*time.Minute))
	if calls != 4 {
		t.Errorf("did not retry after 5m: calls=%d", calls)
	}
}

func TestCacheNeverSucceeded(t *testing.T) {
	var logs bytes.Buffer
	c := NewCache(func(context.Context) (Report, error) {
		return Report{}, errors.New("nope")
	}, 30*time.Minute, log.New(&logs, "", 0))
	if _, ok := c.Get(context.Background(), time.Now()); ok {
		t.Error("Get should report no data")
	}
	if !strings.Contains(logs.String(), "nope") {
		t.Errorf("logs = %q", logs.String())
	}
}
