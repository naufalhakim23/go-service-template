package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/naufalhakim23/go-service-template/internal/app/api"
)

type HealthHandler struct {
	HandlerOptions
}

func (h *HealthHandler) HealthCheck(c *echo.Context) error {
	return c.JSON(http.StatusOK, api.HealthResponse{Status: "ok"})
}
