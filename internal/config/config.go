package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	Token string
}

func Load() (Config, error) {
	token, exists := os.LookupEnv("SPACETRADERS_TOKEN")

	if !exists {
		return Config{}, errors.New("SPACETRADERS_TOKEN is not set")
	}

	if strings.TrimSpace(token) == "" {
		return Config{}, errors.New("SPACETRADERS_TOKEN must not be empty")
	}

	return Config{
		Token: token,
	}, nil
}
