// Package handler
package handler

import (
	"fmt"

	"gopkg.in/telebot.v4"
)

func Start(c telebot.Context) error {
	sender := c.Sender()
	return c.Send(fmt.Sprintf("hello, %s!", sender.FirstName))
}
