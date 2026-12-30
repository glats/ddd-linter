package web

import (
	"encoding/json"
	"net/http"

	"clean/internal/app"
	"clean/internal/app/command"
)

type Handler struct{ app *app.Application }

type userResponse struct {
	ID string `json:"id"`
}

func NewHandler(a *app.Application) http.Handler {
	_ = command.CreateUser{}
	_, _ = json.Marshal(userResponse{ID: "1"})
	return http.NewServeMux()
}
