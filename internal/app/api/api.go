// Package api is the wire contract. openapi.gen.go is generated from api/openapi.yaml; do not edit it.
package api

// Via make because the paths in api/oapi-codegen.yaml only resolve from the repo root.
//go:generate make -C ../../.. generate

import (
	"fmt"
	"strings"

	"github.com/naufalhakim23/go-service-template/internal/app/repository/model"
)

const (
	maxNameLength        = 120
	maxDescriptionLength = 1000

	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Validate reports every problem at once. The spec's maxLength keywords are documentation, these constants enforce them.
func (r CreateItemRequest) Validate() []string {
	var errs []string

	switch name := strings.TrimSpace(r.Name); {
	case name == "":
		errs = append(errs, "name is required")
	case len(name) > maxNameLength:
		errs = append(errs, fmt.Sprintf("name must be at most %d characters", maxNameLength))
	}

	if r.Description != nil && len(*r.Description) > maxDescriptionLength {
		errs = append(errs, fmt.Sprintf("description must be at most %d characters", maxDescriptionLength))
	}

	return errs
}

// DescriptionValue flattens the optional field: absent and empty mean the same thing here.
func (r CreateItemRequest) DescriptionValue() string {
	if r.Description == nil {
		return ""
	}
	return *r.Description
}

// Normalize clamps paging so limit=100000 cannot turn one request into a full table scan.
func (p ListItemsParams) Normalize() (limit, offset int) {
	limit = DefaultPageSize
	if p.Limit != nil && *p.Limit > 0 {
		limit = *p.Limit
	}
	if limit > MaxPageSize {
		limit = MaxPageSize
	}

	if p.Offset != nil && *p.Offset > 0 {
		offset = *p.Offset
	}

	return limit, offset
}

func ItemFromModel(item model.Item) Item {
	return Item{
		Id:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

func ItemsFromModel(items []model.Item) []Item {
	out := make([]Item, 0, len(items))
	for _, item := range items {
		out = append(out, ItemFromModel(item))
	}
	return out
}
