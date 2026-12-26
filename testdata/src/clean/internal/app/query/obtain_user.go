package query

import (
	"clean/internal/adapter"
	"clean/internal/common/decorator"
	"clean/internal/domain/user"
)

type ObtainUser struct{}

type ObtainUserHandler decorator.QueryHandler[ObtainUser, user.User]

type obtainUser struct{ repo adapter.UserRepository }

func NewObtainUserHandler(repo adapter.UserRepository) ObtainUserHandler {
	return obtainUser{repo: repo}
}

func (q obtainUser) Handle(ObtainUser) (user.User, error) { return user.User{}, nil }
