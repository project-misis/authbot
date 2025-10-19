// Package application
package application

import (
	"auth_bot/internal/infra"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	tele "gopkg.in/telebot.v4"
)

type Application struct {
	DB     *redis.Client
	Logger *zap.SugaredLogger
	Bot    *tele.Bot
}

func NewApplication(c *infra.Config) Application {
	db := infra.NewRedisClient(c.RedisURL)
	logger := infra.NewLogger()
	bot, err := infra.NewTeleBot(c.BotToken)
	if err != nil {
		panic(err)
	}
	return Application{DB: db, Logger: logger, Bot: bot}
}
