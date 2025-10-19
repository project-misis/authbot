// Package models
package models

type User struct {
	FirstName string `redis:"firstname"`
	Nickname  string `redis:"nickname"`
}
