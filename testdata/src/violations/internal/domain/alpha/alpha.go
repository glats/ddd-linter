package alpha

import (
	"database/sql"  // want `\[stdlib-boundaries\]`
	"encoding/json" // want `\[stdlib-boundaries\]`

	"violations/internal/domain/beta" // want `\[domain-isolation\]`
)

type A struct {
	B  beta.B
	DB *sql.DB
}

func Encode(a A) ([]byte, error) { return json.Marshal(a) }
