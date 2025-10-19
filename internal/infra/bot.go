package infra

import (
	"time"

	tele "gopkg.in/telebot.v4"
)

func NewTeleBot(conn string) (*tele.Bot, error) {
	pref := tele.Settings{
		Token:  conn,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}
	return tele.NewBot(pref)
}
