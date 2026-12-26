package user

import "net/mail"

type User struct {
	id string
}

func Parse(addr string) (string, error) {
	parsed, err := mail.ParseAddress(addr)
	if err != nil {
		return "", err
	}
	return parsed.Address, nil
}
