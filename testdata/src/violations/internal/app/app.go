package app

import (
	"net/http" // want `\[stdlib-boundaries\]`

	"violations/internal/app/command"
	"violations/internal/app/query"
	"violations/internal/common/decorator"
)

type OutboundPort interface { // want `\[app-no-outbound-ports\]`
	Do(r *http.Request) error
}

type Application struct {
	Command  *Command
	Query    *Query
	Expenses OutboundPort // want `\[app-cqrs-shape\]`
}

type Command struct {
	Do       decorator.CommandHandler[command.Do]
	DoResult decorator.CommandResultHandler[command.Do, string] // want `\[cqrs-strict-commands\]`
	Raw      string                                            // want `\[app-cqrs-shape\]`
}

type Query struct {
	Get decorator.QueryHandler[query.Get, string]
}

type Extras struct{} // want `\[app-cqrs-shape\]`

func NewExtras() *Extras { // want `\[app-cqrs-shape\]`
	return &Extras{}
}
