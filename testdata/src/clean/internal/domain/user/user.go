package user

import "net/mail"

type User struct {
	id string
}

func (u User) ID() string { return u.id }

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
