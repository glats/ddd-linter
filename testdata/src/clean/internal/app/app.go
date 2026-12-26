package app

import (
	"clean/internal/app/command"
	"clean/internal/app/query"
	"clean/internal/common/decorator"
	"clean/internal/domain/user"
)

type Application struct {
	Command *Command
	Query   *Query
}

type Command struct {
	CreateUser decorator.CommandHandler[command.CreateUser]
}

type Query struct {
	ObtainUser decorator.QueryHandler[query.ObtainUser, user.User]
}
