package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/naufalhakim23/go-service-template/internal/app/api"
	"github.com/naufalhakim23/go-service-template/internal/app/service"
	"github.com/naufalhakim23/go-service-template/internal/pkg"
)

type HandlerOptions struct {
	pkg.OptionsApplication
	*service.Service
}

// Handlers implements api.ServerInterface. One embedded field per resource.
type Handlers struct {
	ItemHandler
}

// Breaks the build when spec and handlers drift.
var _ api.ServerInterface = (*Handlers)(nil)

func New(option HandlerOptions) *Handlers {
	return &Handlers{ItemHandler: ItemHandler{HandlerOptions: option}}
}

func (h *Handlers) HealthCheck(c *echo.Context) error {
	return c.JSON(http.StatusOK, api.HealthResponse{Status: "ok"})
}

// respondError renders an AppError. Anything else is a bug: logged in full, collapsed to a 500.
func (h *HandlerOptions) respondError(c *echo.Context, err error) error {
	var appErr *pkg.AppError
	if !errors.As(err, &appErr) {
		h.Logger.Error("unhandled error", "path", c.Request().URL.Path, "error", err)
		appErr = pkg.NewError(pkg.CodeInternalError, pkg.MsgInternalError, http.StatusInternalServerError, err)
	}

	detail := api.ErrorDetail{Code: appErr.Code}
	if len(appErr.Details) > 0 {
		detail.Details = &appErr.Details
	}

	return c.JSON(appErr.StatusCode, api.ErrorResponse{
		Status:  appErr.StatusCode,
		Message: appErr.Message,
		Error:   detail,
	})
}
