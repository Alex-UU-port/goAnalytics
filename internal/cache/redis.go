package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

// Client — обёртка над Redis для хранения последних событий.
type Client struct {
	rdb      *redis.Client
	listKey  string
	maxLen   int64
	ttl      time.Duration
}

// NewClient создаёт клиента. addr — "host:port", например "localhost:6379".
func NewClient(addr, password string, db int, listKey string, maxLen int64, ttl time.Duration) *Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &Client{
		rdb:     rdb,
		listKey: listKey,
		maxLen:  maxLen,
		ttl:     ttl,
	}
}

// Ping проверяет соединение.
func (c *Client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

// SaveEvent добавляет событие в список (LPUSH + LTRIM) и обновляет TTL.
func (c *Client) SaveEvent(ctx context.Context, e model.Event) error {
	b, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	pipe := c.rdb.TxPipeline()
	pipe.LPush(ctx, c.listKey, b)
	pipe.LTrim(ctx, c.listKey, 0, c.maxLen-1)
	pipe.Expire(ctx, c.listKey, c.ttl)
	_, err = pipe.Exec(ctx)
	return err
}

// Recent возвращает до n последних событий (от новых к старым).
func (c *Client) Recent(ctx context.Context, n int64) ([]model.Event, error) {
	if n <= 0 {
		return nil, nil
	}
	items, err := c.rdb.LRange(ctx, c.listKey, 0, n-1).Result()
	if err != nil {
		return nil, err
	}
	out := make([]model.Event, 0, len(items))
	for _, s := range items {
		var e model.Event
		if err := json.Unmarshal([]byte(s), &e); err != nil {
			return nil, fmt.Errorf("unmarshal event: %w", err)
		}
		out = append(out, e)
	}
	return out, nil
}

// Close закрывает соединение.
func (c *Client) Close() error {
	return c.rdb.Close()
}

// ErrNotFound — на случай, если понадобится различать «нет данных» и «ошибка».
var ErrNotFound = errors.New("cache: not found")
