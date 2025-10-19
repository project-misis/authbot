package infra

import "github.com/redis/go-redis/v9"

func NewRedisClient(conn string) *redis.Client {
	client := redis.NewClient(&redis.Options{Addr: conn, Password: "", DB: 0})
	return client
}
