package main

import (
	"auth_bot/internal/application"
	"auth_bot/internal/handler"
	"auth_bot/internal/infra"
	"auth_bot/internal/middleware"
)

func main() {
	cfg := infra.LoadConfig()
	a := application.NewApplication(&cfg)
	defer a.DB.Close()

	a.Bot.Use(middleware.ZapLogger(a.Logger.Desugar()))
	a.Bot.Handle("/start", handler.Start)
	a.Bot.Start()
}
