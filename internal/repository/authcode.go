// Package repository
package repository

import (
	"context"
	"time"

	"auth_bot/internal/models"

	"github.com/redis/go-redis/v9"
)

type AuthRepository struct {
	c *redis.Client
}

func (r *AuthRepository) StoreAuthInfo(ctx context.Context, code string, p models.User) error {
	err := r.c.HSet(ctx, code, p).Err()
	if err != nil {
		return err
	}
	if err = r.c.Expire(ctx, code, time.Second*5).Err(); err != nil {
		return err
	}
	return nil
}
