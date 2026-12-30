package query

import "violations/internal/common/decorator"

type Get struct{}

type GetHandler decorator.QueryHandler[Get, string]

func runAsync() {
	go func() {}() // want `\[app-no-untracked-goroutines\]`
}
