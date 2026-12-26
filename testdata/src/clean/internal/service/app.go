package service

import (
	"clean/internal/adapter"
	"clean/internal/app"
	"clean/internal/app/command"
	"clean/internal/app/query"
)

func NewApp(repo adapter.UserRepository) *app.Application {
	return &app.Application{
		Command: &app.Command{CreateUser: command.NewCreateUserHandler(repo)},
		Query:   &app.Query{ObtainUser: query.NewObtainUserHandler(repo)},
	}
}
