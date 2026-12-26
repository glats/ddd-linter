package web

import (
	"database/sql" // want `\[stdlib-boundaries\]`

	"violations/internal/app/mock" // want `\[layer-deps\]`
)

func Handle() error {
	_ = mock.Repo{}
	return sql.ErrNoRows
}
