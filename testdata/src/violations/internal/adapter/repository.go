package adapter

import (
	"os" // want `\[stdlib-boundaries\]`

	"violations/internal/domain/alpha"
)

type UserRepository interface {
	Get() alpha.A
}

type Lease struct { // want `\[adapter-root-contracts\]`
	ID string
}

var DefaultTimeout = os.Getenv("TIMEOUT") // want `\[adapter-root-contracts\]`

func Helper() {} // want `\[adapter-root-contracts\]`
