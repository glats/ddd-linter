package web

import (
	"encoding/json"
	"errors"
	"net/http"

	"clean/internal/app"
	"clean/internal/app/command"
	"clean/internal/domain/user"
)

type Handler struct{ app *app.Application }

type pageView struct {
	Title string
}

type userResponse struct {
	ID string `json:"id"`
}

func NewHandler(a *app.Application) http.Handler {
	_ = command.CreateUser{}
	_ = pageView{Title: "ok"}
	var u user.User
	_, _ = json.Marshal(userResponse{ID: u.ID()})
	var invalid user.InvalidError
	_ = errors.As(nil, &invalid)
	return http.NewServeMux()
}
