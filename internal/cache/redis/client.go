package redis

import (
	"context"
	"time"

	redigo "github.com/redis/go-redis/v9"
)

type Client struct {
	client *redigo.Client
	ttl    time.Duration
}

func NewClient(addr, password string, db int, ttl time.Duration) *Client {
	return &Client{
		client: redigo.NewClient(&redigo.Options{
			Addr:     addr,
			Password: password,
			DB:       db,
		}),
		ttl: ttl,
	}
}

func (c *Client) Get(ctx context.Context, key string) (string, bool, error) {
	value, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redigo.Nil {
			return "", false, nil
		}

		return "", false, err
	}

	return value, true, nil
}

func (c *Client) Set(ctx context.Context, key, value string) error {
	return c.client.Set(ctx, key, value, c.ttl).Err()
}

func (c *Client) Close() error {
	return c.client.Close()
}
