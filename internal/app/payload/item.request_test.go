package payload_test

import (
	"strings"
	"testing"

	"github.com/naufalhakim23/go-service-template/internal/app/payload"
)

func TestCreateItemRequestValidate(t *testing.T) {
	tests := map[string]struct {
		req      payload.CreateItemRequest
		wantErrs int
	}{
		"valid":              {payload.CreateItemRequest{Name: "widget", Description: "a widget"}, 0},
		"empty name":         {payload.CreateItemRequest{Name: "   "}, 1},
		"name too long":      {payload.CreateItemRequest{Name: strings.Repeat("a", 121)}, 1},
		"description length": {payload.CreateItemRequest{Name: "widget", Description: strings.Repeat("a", 1001)}, 1},
		"both invalid":       {payload.CreateItemRequest{Name: "", Description: strings.Repeat("a", 1001)}, 2},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := tc.req.Validate(); len(got) != tc.wantErrs {
				t.Fatalf("got %d errors %v, want %d", len(got), got, tc.wantErrs)
			}
		})
	}
}

func TestListItemsQueryNormalize(t *testing.T) {
	tests := map[string]struct {
		query      payload.ListItemsQuery
		wantLimit  int
		wantOffset int
	}{
		"defaults":        {payload.ListItemsQuery{}, payload.DefaultPageSize, 0},
		"clamps limit":    {payload.ListItemsQuery{Limit: 5000}, payload.MaxPageSize, 0},
		"negative offset": {payload.ListItemsQuery{Limit: 10, Offset: -3}, 10, 0},
		"passes through":  {payload.ListItemsQuery{Limit: 10, Offset: 20}, 10, 20},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			tc.query.Normalize()
			if tc.query.Limit != tc.wantLimit || tc.query.Offset != tc.wantOffset {
				t.Fatalf("got limit=%d offset=%d, want limit=%d offset=%d",
					tc.query.Limit, tc.query.Offset, tc.wantLimit, tc.wantOffset)
			}
		})
	}
}
