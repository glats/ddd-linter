package service

import (
	"violations/internal/app"
	"violations/internal/port/web" // want `\[layer-deps\]`
)

func NewApp() *app.Application {
	_ = web.Handle
	return &app.Application{}
}
