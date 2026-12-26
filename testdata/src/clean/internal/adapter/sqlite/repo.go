package sqlite

import (
	"database/sql"

	"clean/internal/adapter"
	"clean/internal/domain/user"
)

type Repo struct {
	db *sql.DB
}

var _ adapter.UserRepository = (*Repo)(nil)

func NewRepo(db *sql.DB) *Repo { return &Repo{db: db} }

func (r *Repo) Save(user.User) error { return nil }
