package domain

import (
	"time"
)

type Document struct {
	ID        string    `db:"id"`
	Filename  string    `db:"filename"`
	Status    string    `db:"status"`
	Summary   string    `db:"summary"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
