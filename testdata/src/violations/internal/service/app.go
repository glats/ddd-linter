package service

import (
	"violations/internal/adapter/broken" // want `\[layer-deps\]`
	"violations/internal/app"
)

func NewApp() *app.Application {
	_ = broken.Impl{}
	return &app.Application{}
}
