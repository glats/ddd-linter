package main

import (
	"net/http"

	"clean/internal/adapter/config"
	"clean/internal/app"
	"clean/internal/port/web"
	"clean/internal/service"
)

func main() {
	application := service.NewApp(config.Config{})
	_ = newServer(application)
}

func newServer(application *app.Application) http.Handler {
	return web.NewHandler(application)
}
