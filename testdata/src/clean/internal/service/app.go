package service

import (
	"clean/internal/adapter/config"
	"clean/internal/adapter/sqlite"
	"clean/internal/app"
	"clean/internal/app/command"
	"clean/internal/app/query"
)

func NewApp(_ config.Config) *app.Application {
	repo := sqlite.NewRepo(nil)
	return &app.Application{
		Command: &app.Command{CreateUser: command.NewCreateUserHandler(repo)},
		Query:   &app.Query{ObtainUser: query.NewObtainUserHandler(repo)},
	}
}
