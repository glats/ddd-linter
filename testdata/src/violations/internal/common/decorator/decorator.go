package decorator

type CommandHandler[C any] interface {
	Handle(cmd C) error
}

type CommandResultHandler[C any, R any] interface {
	Handle(cmd C) (R, error)
}

type QueryHandler[Q any, R any] interface {
	Handle(q Q) (R, error)
}
