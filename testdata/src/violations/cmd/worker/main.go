package main // want `\[composition-root\]`

import "violations/internal/adapter/cfg" // want `\[cmd-thin-entrypoint\]`

func main() {
	_ = cfg.Config{}
}
