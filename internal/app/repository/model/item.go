package model

import "time"

// Item is the example domain entity. Delete it, rename it, or copy its shape for
// the first real entity of the service.
type Item struct {
	ID          string    `db:"id"`
	Name        string    `db:"name"`
	Description string    `db:"description"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}
