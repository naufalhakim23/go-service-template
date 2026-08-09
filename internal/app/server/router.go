package server

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/naufalhakim23/go-service-template/internal/app/handler"
)

func Router(option handler.HandlerOptions, e *echo.Echo) {
	item := handler.ItemHandler{HandlerOptions: option}

	v1 := e.Group("/api/v1")

	items := v1.Group("/items")
	items.POST("", item.CreateItem)
	items.GET("", item.ListItems)
	items.GET("/:id", item.GetItem)

	e.GET("/healthz", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
}
