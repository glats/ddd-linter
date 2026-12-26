package web

import (
	"net/http"

	"clean/internal/app"
	"clean/internal/app/command"
)

type Handler struct{ app *app.Application }

func NewHandler(a *app.Application) http.Handler {
	_ = command.CreateUser{}
	return http.NewServeMux()
}
