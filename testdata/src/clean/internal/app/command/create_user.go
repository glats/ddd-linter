package command

import (
	"clean/internal/adapter"
	"clean/internal/common/decorator"
	"clean/internal/domain/user"
)

type CreateUser struct{ Email string }

type CreateUserHandler decorator.CommandHandler[CreateUser]

type createUser struct{ repo adapter.UserRepository }

func NewCreateUserHandler(repo adapter.UserRepository) CreateUserHandler {
	return createUser{repo: repo}
}

func (c createUser) Handle(cmd CreateUser) error {
	_, err := user.Parse(cmd.Email)
	return err
}
