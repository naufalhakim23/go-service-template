package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/naufalhakim23/go-service-template/internal/app/payload"
	"github.com/naufalhakim23/go-service-template/internal/app/service"
	"github.com/naufalhakim23/go-service-template/internal/pkg"
)

type HandlerOptions struct {
	pkg.OptionsApplication
	*service.Service
}

// respondError renders an AppError. Anything else is a bug rather than a known
// condition, so it is logged in full and collapses to a generic 500 for the caller.
func (h *HandlerOptions) respondError(c *echo.Context, err error) error {
	var appErr *pkg.AppError
	if !errors.As(err, &appErr) {
		h.Logger.Error("unhandled error", "path", c.Request().URL.Path, "error", err)
		appErr = pkg.NewError(pkg.CodeInternalError, pkg.MsgInternalError, http.StatusInternalServerError, err)
	}

	return c.JSON(appErr.StatusCode, payload.BaseResponse{
		Status:  appErr.StatusCode,
		Message: appErr.Message,
		Error: payload.ErrorDetail{
			Code:    appErr.Code,
			Details: appErr.Details,
		},
	})
}
