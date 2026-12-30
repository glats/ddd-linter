package command

import "violations/internal/common/decorator"

type Do struct{}

type DoHandler decorator.CommandHandler[Do]

type DoWithResultHandler decorator.CommandResultHandler[Do, string] // want `\[cqrs-strict-commands\]`

type doWithResult struct{}

func (doWithResult) Handle(Do) (string, error) { return "", nil } // want `\[cqrs-strict-commands\]`

func (Do) runAsync() {
	go func() {}() // want `\[app-no-untracked-goroutines\]`
}
