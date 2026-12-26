package decorator

type CommandHandler[C any] interface {
	Handle(cmd C) error
}

type QueryHandler[Q any, R any] interface {
	Handle(q Q) (R, error)
}
