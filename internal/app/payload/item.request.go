package payload

import (
	"fmt"
	"strings"
)

const (
	maxNameLength        = 120
	maxDescriptionLength = 1000

	DefaultPageSize = 20
	MaxPageSize     = 100
)

type CreateItemRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Validate returns every problem at once so the caller fixes one round trip's worth
// of input instead of discovering the next error after each retry.
func (r *CreateItemRequest) Validate() []string {
	var errs []string

	switch name := strings.TrimSpace(r.Name); {
	case name == "":
		errs = append(errs, "name is required")
	case len(name) > maxNameLength:
		errs = append(errs, fmt.Sprintf("name must be at most %d characters", maxNameLength))
	}

	if len(r.Description) > maxDescriptionLength {
		errs = append(errs, fmt.Sprintf("description must be at most %d characters", maxDescriptionLength))
	}

	return errs
}

type ListItemsQuery struct {
	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

// Normalize clamps paging into a range the database is happy to serve, so a caller
// asking for limit=100000 cannot turn one request into a full table scan.
func (q *ListItemsQuery) Normalize() {
	if q.Limit <= 0 {
		q.Limit = DefaultPageSize
	}
	if q.Limit > MaxPageSize {
		q.Limit = MaxPageSize
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
}
