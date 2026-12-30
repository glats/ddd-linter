package alpha

import (
	"context"       // want `\[stdlib-boundaries\]`
	"database/sql"  // want `\[stdlib-boundaries\]`
	"encoding/json" // want `\[stdlib-boundaries\]`
	"io"            // want `\[stdlib-boundaries\]`

	"violations/internal/domain/beta" // want `\[domain-isolation\]`
)

type A struct { // want `\[domain-encapsulation\]`
	ID   string `json:"id"` // want `\[domain-no-struct-tags\]`
	Name string `db:"name"` // want `\[domain-no-struct-tags\]`
	B    beta.B
	DB   *sql.DB
	Ctx  context.Context
	Out  io.Writer
}

func (a A) Validate() error { return nil }

func Encode(a A) ([]byte, error) { return json.Marshal(a) }
