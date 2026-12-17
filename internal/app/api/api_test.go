package api_test

import (
	"strings"
	"testing"

	"github.com/naufalhakim23/go-service-template/internal/app/api"
)

func ptr[T any](v T) *T { return new(v) }

func TestCreateItemRequestValidate(t *testing.T) {
	tests := map[string]struct {
		req      api.CreateItemRequest
		wantErrs int
	}{
		"valid":              {api.CreateItemRequest{Name: "widget", Description: ptr("a widget")}, 0},
		"no description":     {api.CreateItemRequest{Name: "widget"}, 0},
		"empty name":         {api.CreateItemRequest{Name: "   "}, 1},
		"name too long":      {api.CreateItemRequest{Name: strings.Repeat("a", 121)}, 1},
		"description length": {api.CreateItemRequest{Name: "widget", Description: ptr(strings.Repeat("a", 1001))}, 1},
		"both invalid":       {api.CreateItemRequest{Name: "", Description: ptr(strings.Repeat("a", 1001))}, 2},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := tc.req.Validate(); len(got) != tc.wantErrs {
				t.Fatalf("got %d errors %v, want %d", len(got), got, tc.wantErrs)
			}
		})
	}
}

func TestListItemsParamsNormalize(t *testing.T) {
	tests := map[string]struct {
		params     api.ListItemsParams
		wantLimit  int
		wantOffset int
	}{
		"defaults":        {api.ListItemsParams{}, api.DefaultPageSize, 0},
		"clamps limit":    {api.ListItemsParams{Limit: ptr(5000)}, api.MaxPageSize, 0},
		"negative offset": {api.ListItemsParams{Limit: ptr(10), Offset: ptr(-3)}, 10, 0},
		"passes through":  {api.ListItemsParams{Limit: ptr(10), Offset: ptr(20)}, 10, 20},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			limit, offset := tc.params.Normalize()
			if limit != tc.wantLimit || offset != tc.wantOffset {
				t.Fatalf("got limit=%d offset=%d, want limit=%d offset=%d",
					limit, offset, tc.wantLimit, tc.wantOffset)
			}
		})
	}
}
