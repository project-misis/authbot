// Package middleware
package middleware

import (
	"encoding/json"

	"go.uber.org/zap"
	tele "gopkg.in/telebot.v4"
)

func ZapLogger(logger *zap.Logger) tele.MiddlewareFunc {
	return func(next tele.HandlerFunc) tele.HandlerFunc {
		return func(c tele.Context) error {
			data, _ := json.MarshalIndent(c.Update(), "", "  ")
			logger.Info(string(data))
			return next(c)
		}
	}
}
