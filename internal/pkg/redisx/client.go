package redisx

import (
	"context"
	"errors"
	"net/url"
)

type Client struct {
	addr string
}

func New(ctx context.Context, rawurl string) (*Client, error) {
	_ = ctx
	if rawurl == "" {
		return nil, errors.New("redisx: empty url")
	}
	if _, err := url.Parse(rawurl); err != nil {
		return nil, err
	}
	return &Client{addr: rawurl}, nil
}

func (c *Client) Addr() string {
	return c.addr
}

func (c *Client) Close() error {
	return nil
}
