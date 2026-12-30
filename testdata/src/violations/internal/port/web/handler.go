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
	_, _ = json.Marshal(badDTO{}) // want `\[no-domain-direct-encoding\]`
	var a alpha.A
	_, _ = json.Marshal(map[string]any{"a": a}) // want `\[no-domain-direct-encoding\]`
	_ = alpha.A{}                               // want `\[port-no-domain-logic\]`
	_, _ = alpha.Encode(a)                      // want `\[port-no-domain-logic\]`
	_ = alpha.Encode                            // want `\[port-no-domain-logic\]`
	_ = a.Validate()                            // want `\[port-no-domain-logic\]`
	return sql.ErrNoRows
}
