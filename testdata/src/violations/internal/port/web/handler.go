package web

import (
	"database/sql" // want `\[stdlib-boundaries\]`
	"encoding/json"

	"violations/internal/app/mock" // want `\[layer-deps\]`
	"violations/internal/domain/alpha"
)

type badDTO struct {
	A alpha.A `json:"a"` // want `\[no-domain-direct-encoding\]`
}

func Handle() error {
	_ = mock.Repo{}
	_, _ = json.Marshal(badDTO{})                        // want `\[no-domain-direct-encoding\]`
	_, _ = json.Marshal(map[string]any{"a": alpha.A{}}) // want `\[no-domain-direct-encoding\]`
	return sql.ErrNoRows
}
