package broken // want `\[adapter-interface-guards\]`

import (
	"violations/internal/adapter/cfg" // want `\[adapter-isolation\]`
	"violations/internal/app"         // want `\[layer-deps\]`
)

type Impl struct {
	Cfg cfg.Config
	App *app.Application
}

func MustInit() {
	panic("boom") // want `\[no-panic-in-adapters\]`
}
