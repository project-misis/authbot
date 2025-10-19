package handler

import (
	"context"
	"fmt"

	"auth_bot/internal/models"
	"auth_bot/internal/repository"
	"auth_bot/internal/utils"

	"go.uber.org/zap"
	tele "gopkg.in/telebot.v4"
)

type AuthHandler struct {
	r *repository.AuthRepository
	l *zap.SugaredLogger
}

func NewAuthHandler(r *repository.AuthRepository, l *zap.SugaredLogger) AuthHandler {
	return AuthHandler{r: r, l: l}
}

func (h *AuthHandler) Login(c tele.Context) error {
	sender := c.Sender()
	user := models.User{FirstName: sender.FirstName, Nickname: sender.Username}
	code, err := utils.GenerateCode(8)
	h.l.Infof("%s: %s\n", sender.Username, code)
	if err != nil {
		return err
	}
	err = h.r.StoreAuthInfo(context.TODO(), code, user)
	if err != nil {
		return err
	}
	return c.Send(fmt.Sprintf("Here is code: %s", code))
}
