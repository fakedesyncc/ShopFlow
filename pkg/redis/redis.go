package redis

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-redis/redis/v8"
)

// cache layer, xd moment
type Client struct {
	*redis.Client
}

func New(addr string) (*Client, error) {
	c := redis.NewClient(&redis.Options{Addr: addr})
	if err := c.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}
	return &Client{Client: c}, nil
}

func (c *Client) GetJSON(ctx context.Context, key string, v interface{}) error {
	bs, err := c.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(bs, v)
}

func (c *Client) SetJSON(ctx context.Context, key string, v interface{}, ttl time.Duration) error {
	bs, _ := json.Marshal(v)
	return c.Set(ctx, key, bs, ttl).Err()
}
