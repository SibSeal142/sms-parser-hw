package infrastructure

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Address, Token, Version                                 string
	MaxTextBytes                                            int
	MaxBodyBytes                                            int64
	ReadTimeout, WriteTimeout, IdleTimeout, ShutdownTimeout time.Duration
}

func LoadConfig() (Config, error) {
	config := Config{
		Address: env("SMS_ADDR", "127.0.0.1:8080"),
		Token:   os.Getenv("SMS_API_TOKEN"),
		Version: env("SMS_VERSION", "dev"),
	}
	if len(config.Token) < 32 || strings.ContainsAny(config.Token, " \t\r\n") {
		return Config{}, fmt.Errorf("SMS_API_TOKEN must contain at least 32 characters without whitespace")
	}

	text, err := integer("SMS_MAX_TEXT_BYTES", "2048")
	if err != nil {
		return Config{}, err
	}
	body, err := integer("SMS_MAX_BODY_BYTES", "16384")
	if err != nil {
		return Config{}, err
	}
	if text > 2048 || body <= text {
		return Config{}, fmt.Errorf("SMS_MAX_TEXT_BYTES must be at most 2048 and below SMS_MAX_BODY_BYTES")
	}
	config.MaxTextBytes, config.MaxBodyBytes = int(text), body

	for _, setting := range []struct {
		name, fallback string
		target         *time.Duration
	}{
		{"SMS_READ_TIMEOUT", "5s", &config.ReadTimeout},
		{"SMS_WRITE_TIMEOUT", "5s", &config.WriteTimeout},
		{"SMS_IDLE_TIMEOUT", "30s", &config.IdleTimeout},
		{"SMS_SHUTDOWN_TIMEOUT", "10s", &config.ShutdownTimeout},
	} {
		value, err := time.ParseDuration(env(setting.name, setting.fallback))
		if err != nil || value <= 0 {
			return Config{}, fmt.Errorf("%s must be a positive duration", setting.name)
		}
		*setting.target = value
	}
	return config, nil
}

func env(name, fallback string) string {
	if value, ok := os.LookupEnv(name); ok {
		return value
	}
	return fallback
}

func integer(name, fallback string) (int64, error) {
	value, err := strconv.ParseInt(env(name, fallback), 10, 64)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return value, nil
}
