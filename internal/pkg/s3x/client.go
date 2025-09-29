package s3x

import (
	"context"
	"errors"
)

type Client struct {
	Endpoint string
	Region   string
}

func New(ctx context.Context, endpoint, region string) (*Client, error) {
	_ = ctx
	if endpoint == "" {
		return nil, errors.New("s3x: endpoint required")
	}
	if region == "" {
		return nil, errors.New("s3x: region required")
	}
	return &Client{Endpoint: endpoint, Region: region}, nil
}
