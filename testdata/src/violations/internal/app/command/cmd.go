package command

import "violations/internal/common/decorator"

type Do struct{}

type DoHandler decorator.CommandHandler[Do]
