package user

import "net/mail"

type User struct {
	id string
}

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
