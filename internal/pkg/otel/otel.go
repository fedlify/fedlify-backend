package otel

import (
	"context"
)

type TracerProvider struct{}

func InitTracer(_ context.Context, _ string, _ string) (*TracerProvider, error) {
	return &TracerProvider{}, nil
}

func (t *TracerProvider) Shutdown(context.Context) error {
	return nil
}
