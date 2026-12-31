package user

import (
	"net/mail"
	"slices"
)

type UserID string

type Role struct {
	slug string
}

var RoleGuest = Role{slug: "guest"}

type User struct {
	id   string
	tags []string
}

func NewUser(id string, tags []string) User {
	return User{id: id, tags: slices.Clone(tags)}
}

func (u User) ID() string     { return u.id }
func (u User) Tags() []string { return slices.Clone(u.tags) }

type InvalidError struct {
	Field string
}

func (e InvalidError) Error() string {
	return e.Field
}

func Parse(addr string) (string, error) {
	parsed, err := mail.ParseAddress(addr)
	if err != nil {
		return "", err
	}
	return parsed.Address, nil
}
