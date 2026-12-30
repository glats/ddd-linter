package main

import (
	"log" // want `\[logging-single-library\]`

	"violations/internal/adapter"        // want `\[cmd-thin-entrypoint\]`
	"violations/internal/adapter/broken" // want `\[cmd-thin-entrypoint\]`
	"violations/internal/app"
	"violations/internal/domain/alpha" // want `\[layer-deps\]`
	"violations/internal/service"
)

func main() {
	log.Println("bad")
	var _ adapter.UserRepository
	_ = broken.Impl{}
	_ = alpha.A{}
	application := service.NewApp()
	_ = app.NewExtras()        // want `\[composition-root\]`
	_ = app.Extras{}           // want `\[composition-root\]`
	_ = application.Query      // want `\[composition-root\]`
	_ = application.Query.Get  // want `\[composition-root\]`
	application.Expenses = nil // want `\[composition-root\]`
}
