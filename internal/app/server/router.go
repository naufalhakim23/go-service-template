package server

import (
	"github.com/labstack/echo/v5"

	"github.com/naufalhakim23/go-service-template/internal/app/api"
	"github.com/naufalhakim23/go-service-template/internal/app/handler"
)

// Router mounts the generated route table. Paths are declared in api/openapi.yaml, nowhere else.
func Router(option handler.HandlerOptions, e *echo.Echo) {
	h := handler.New(option)
	e.HTTPErrorHandler = h.ErrorHandler
	api.RegisterHandlers(e, h)
}
