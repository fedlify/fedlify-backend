package config

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"time"
)

type AppConfig struct {
	ServiceName      string        `envconfig:"SERVICE_NAME" default:"fedlify-service"`
	Environment      string        `envconfig:"ENVIRONMENT" default:"development"`
	GRPCPort         int           `envconfig:"GRPC_PORT" default:"50051"`
	HTTPPort         int           `envconfig:"HTTP_PORT" default:"8080"`
	MetricsPort      int           `envconfig:"METRICS_PORT" default:"9090"`
	DatabaseURL      string        `envconfig:"DATABASE_URL" default:"postgres://postgres:postgres@localhost:5432/fedlify?sslmode=disable"`
	MongoURL         string        `envconfig:"MONGO_URL" default:"mongodb://localhost:27017"`
	RedisURL         string        `envconfig:"REDIS_URL" default:"redis://localhost:6379"`
	S3Endpoint       string        `envconfig:"S3_ENDPOINT" default:"http://localhost:9000"`
	S3Bucket         string        `envconfig:"S3_BUCKET" default:"fedlify"`
	S3Region         string        `envconfig:"S3_REGION" default:"us-east-1"`
	OIDCClientID     string        `envconfig:"OIDC_CLIENT_ID" default:"local"`
	OIDCClientSecret string        `envconfig:"OIDC_CLIENT_SECRET" default:"local"`
	OIDCIssuer       string        `envconfig:"OIDC_ISSUER" default:"https://accounts.google.com"`
	JWTSigningKey    string        `envconfig:"JWT_SIGNING_KEY" default:"changeme"`
	TraceEndpoint    string        `envconfig:"OTEL_EXPORTER_OTLP_ENDPOINT" default:"localhost:4317"`
	LogLevel         string        `envconfig:"LOG_LEVEL" default:"info"`
	TokenTTL         time.Duration `envconfig:"TOKEN_TTL" default:"15m"`
	RefreshTokenTTL  time.Duration `envconfig:"REFRESH_TOKEN_TTL" default:"720h"`
	SeedDemoData     bool          `envconfig:"SEED_DEMO_DATA" default:"true"`
}

func Load(ctx context.Context) (*AppConfig, error) {
	_ = ctx
	var cfg AppConfig
	if err := processEnv(&cfg); err != nil {
		return nil, fmt.Errorf("config: load: %w", err)
	}
	return &cfg, nil
}

func processEnv(cfg *AppConfig) error {
	v := reflect.ValueOf(cfg).Elem()
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		sf := t.Field(i)
		key := sf.Tag.Get("envconfig")
		if key == "" {
			continue
		}
		raw := os.Getenv(key)
		if raw == "" {
			raw = sf.Tag.Get("default")
		}
		if raw == "" {
			continue
		}
		if err := assignValue(field, raw); err != nil {
			return fmt.Errorf("config: parse %s: %w", key, err)
		}
	}
	return nil
}

func assignValue(field reflect.Value, raw string) error {
	switch field.Kind() {
	case reflect.String:
		field.SetString(raw)
	case reflect.Int, reflect.Int64, reflect.Int32:
		if field.Type() == reflect.TypeOf(time.Duration(0)) {
			d, err := time.ParseDuration(raw)
			if err != nil {
				return err
			}
			field.SetInt(int64(d))
			return nil
		}
		i, err := strconv.Atoi(raw)
		if err != nil {
			return err
		}
		field.SetInt(int64(i))
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return err
		}
		field.SetBool(b)
	default:
		return fmt.Errorf("unsupported kind %s", field.Kind())
	}
	return nil
}
