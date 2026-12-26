package adapter

import "clean/internal/domain/user"

type UserRepository interface {
	Save(u user.User) error
}
