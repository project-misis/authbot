// Package infra
package infra

import (
	"github.com/caarlos0/env/v11"
)

type Config struct {
	RedisURL string `env:"REDIS_URL"`
	BotToken string `env:"BOT_TOKEN"`
}

func LoadConfig() Config {
	var config Config
	if err := env.Parse(&config); err != nil {
		panic(err)
	}
	return config
}
