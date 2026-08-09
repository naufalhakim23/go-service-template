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
	HandlerOptions

	ItemHandler
	HealthHandler
}

// Breaks the build when spec and handlers drift.
var _ api.ServerInterface = (*Handlers)(nil)

func New(option HandlerOptions) *Handlers {
	return &Handlers{
		HandlerOptions: option,
		ItemHandler:    ItemHandler{HandlerOptions: option},
		HealthHandler:  HealthHandler{HandlerOptions: option},
	}
}

// ErrorHandler puts framework errors (unroutable path, unbindable query param) in the same envelope as handler errors.
func (h *HandlerOptions) ErrorHandler(c *echo.Context, err error) {
	if r, _ := echo.UnwrapResponse(c.Response()); r != nil && r.Committed {
		return
	}

	// HTTPStatusCoder, not *echo.HTTPError: the 404 and 405 sentinels are an unexported type.
	var statusErr echo.HTTPStatusCoder
	if errors.As(err, &statusErr) && isClientError(statusErr.StatusCode()) {
		code, message := clientErrorFor(statusErr.StatusCode())
		// Echo's own message can carry parser internals, so it is dropped.
		err = pkg.NewError(code, message, statusErr.StatusCode(), err)
	}

	_ = h.respondError(c, err)
}

func isClientError(status int) bool {
	return status >= http.StatusBadRequest && status < http.StatusInternalServerError
}

func clientErrorFor(status int) (code, message string) {
	switch status {
	case http.StatusNotFound:
		return pkg.CodeNotFound, pkg.MsgNotFound
	case http.StatusConflict:
		return pkg.CodeConflict, pkg.MsgConflict
	default:
		return pkg.CodeBadRequest, pkg.MsgInvalidRequest
	}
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
