package main

import (
	"violations/internal/app"
	"violations/internal/domain/alpha" // want `\[layer-deps\]`
	"violations/internal/service"
)

func main() {
	_ = alpha.A{}
	application := service.NewApp()
	_ = app.NewExtras()        // want `\[composition-root\]`
	_ = app.Extras{}           // want `\[composition-root\]`
	application.Expenses = nil // want `\[composition-root\]`
}
