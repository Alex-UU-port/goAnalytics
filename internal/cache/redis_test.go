package cache

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

func testClient(t *testing.T) *Client {
	t.Helper()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	c := NewClient(addr, "", 0, "test:events", 5, time.Minute)
	if err := c.Ping(context.Background()); err != nil {
		t.Skipf("Redis недоступен (%s): %v", addr, err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestSaveAndRecent(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()
	_ = c.rdb.Del(ctx, c.listKey).Err()

	for i := 1; i <= 7; i++ {
		if err := c.SaveEvent(ctx, model.Event{Timestamp: int64(i), RPS: float64(i * 10)}); err != nil {
			t.Fatalf("SaveEvent: %v", err)
		}
	}

	got, err := c.Recent(ctx, 10)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(got) != 5 {
		t.Fatalf("Recent вернул %d, хотим 5 (maxLen)", len(got))
	}
	// LPUSH: новые в начале, LTRIM оставляет последние 5 — это 7,6,5,4,3
	if got[0].Timestamp != 7 || got[4].Timestamp != 3 {
		t.Fatalf("порядок неверен: %v", []int64{got[0].Timestamp, got[1].Timestamp, got[2].Timestamp, got[3].Timestamp, got[4].Timestamp})
	}
}
