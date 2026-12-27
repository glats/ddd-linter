package main // want `\[composition-root\]`

import "violations/internal/adapter/cfg"

func main() {
	_ = cfg.Config{}
}
