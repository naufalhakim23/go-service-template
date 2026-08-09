package server_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/naufalhakim23/go-service-template/config"
	"github.com/naufalhakim23/go-service-template/internal/app/api"
	"github.com/naufalhakim23/go-service-template/internal/app/repository/model"
	"github.com/naufalhakim23/go-service-template/internal/app/server"
	"github.com/naufalhakim23/go-service-template/internal/app/service"
	"github.com/naufalhakim23/go-service-template/internal/pkg"
)

// stubItemService stands in for the real service so the HTTP surface can be tested
// without a database. Swap it for the real one once the service has a test database.
type stubItemService struct {
	item model.Item
	err  error
}

func (s stubItemService) CreateItem(context.Context, api.CreateItemRequest) (model.Item, error) {
	return s.item, s.err
}

func (s stubItemService) GetItem(context.Context, string) (model.Item, error) {
	return s.item, s.err
}

func (s stubItemService) ListItems(context.Context, api.ListItemsParams) ([]model.Item, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []model.Item{s.item}, nil
}

func newTestHandler(stub stubItemService) http.Handler {
	options := pkg.OptionsApplication{
		Config: &config.Config{Application: config.Application{Name: "test", Env: "test", Port: "0"}},
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}

	return server.NewServer(options, &service.Service{Item: stub}).Handler()
}

func TestItemRoutes(t *testing.T) {
	item := model.Item{ID: "11111111-1111-1111-1111-111111111111", Name: "widget"}

	tests := map[string]struct {
		method     string
		target     string
		body       string
		stub       stubItemService
		wantStatus int
		wantCode   string
	}{
		"create":           {http.MethodPost, "/api/v1/items", `{"name":"widget"}`, stubItemService{item: item}, http.StatusCreated, ""},
		"create invalid":   {http.MethodPost, "/api/v1/items", `{"name":""}`, stubItemService{item: item}, http.StatusUnprocessableEntity, pkg.CodeValidationError},
		"create malformed": {http.MethodPost, "/api/v1/items", `{`, stubItemService{item: item}, http.StatusBadRequest, pkg.CodeBadRequest},
		"create conflict":  {http.MethodPost, "/api/v1/items", `{"name":"widget"}`, stubItemService{err: pkg.NewConflictError(pkg.MsgItemExists, nil)}, http.StatusConflict, pkg.CodeConflict},
		"get":              {http.MethodGet, "/api/v1/items/" + item.ID, "", stubItemService{item: item}, http.StatusOK, ""},
		"get not found":    {http.MethodGet, "/api/v1/items/missing", "", stubItemService{err: pkg.NewNotFoundError(pkg.MsgItemNotFound, nil)}, http.StatusNotFound, pkg.CodeNotFound},
		"list":             {http.MethodGet, "/api/v1/items?limit=1", "", stubItemService{item: item}, http.StatusOK, ""},
		"list bad limit":   {http.MethodGet, "/api/v1/items?limit=abc", "", stubItemService{item: item}, http.StatusBadRequest, pkg.CodeBadRequest},
		"unknown route":    {http.MethodGet, "/api/v1/nope", "", stubItemService{}, http.StatusNotFound, pkg.CodeNotFound},
		"unexpected error": {http.MethodGet, "/api/v1/items/" + item.ID, "", stubItemService{err: io.ErrUnexpectedEOF}, http.StatusInternalServerError, pkg.CodeInternalError},
		"health":           {http.MethodGet, "/healthz", "", stubItemService{}, http.StatusOK, ""},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			newTestHandler(tc.stub).ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d (body %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}

			if tc.wantCode == "" {
				return
			}

			var resp struct {
				Error api.ErrorDetail `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if resp.Error.Code != tc.wantCode {
				t.Fatalf("got error code %q, want %q", resp.Error.Code, tc.wantCode)
			}
		})
	}
}
