package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/naufalhakim23/go-service-template/internal/app/payload"
	"github.com/naufalhakim23/go-service-template/internal/pkg"
)

type ItemHandler struct {
	HandlerOptions
}

// CreateItem handles POST /api/v1/items.
func (h *ItemHandler) CreateItem(c *echo.Context) error {
	req := new(payload.CreateItemRequest)
	if err := c.Bind(req); err != nil {
		return h.respondError(c, pkg.NewBadRequestError(pkg.MsgInvalidRequest, err))
	}

	if errs := req.Validate(); len(errs) > 0 {
		return h.respondError(c, pkg.NewValidationError(errs))
	}

	item, err := h.Service.Item.CreateItem(c.Request().Context(), *req)
	if err != nil {
		return h.respondError(c, err)
	}

	return c.JSON(http.StatusCreated, payload.BaseResponse{
		Status:  http.StatusCreated,
		Message: pkg.MsgItemCreated,
		Data:    payload.ItemFromModel(item),
	})
}

// GetItem handles GET /api/v1/items/:id.
func (h *ItemHandler) GetItem(c *echo.Context) error {
	item, err := h.Service.Item.GetItem(c.Request().Context(), c.Param("id"))
	if err != nil {
		return h.respondError(c, err)
	}

	return c.JSON(http.StatusOK, payload.BaseResponse{
		Status:  http.StatusOK,
		Message: pkg.MsgItemFetched,
		Data:    payload.ItemFromModel(item),
	})
}

// ListItems handles GET /api/v1/items?limit=&offset=.
func (h *ItemHandler) ListItems(c *echo.Context) error {
	query := new(payload.ListItemsQuery)
	if err := c.Bind(query); err != nil {
		return h.respondError(c, pkg.NewBadRequestError(pkg.MsgInvalidRequest, err))
	}

	items, err := h.Service.Item.ListItems(c.Request().Context(), *query)
	if err != nil {
		return h.respondError(c, err)
	}

	return c.JSON(http.StatusOK, payload.BaseResponse{
		Status:  http.StatusOK,
		Message: pkg.MsgItemListed,
		Data:    payload.ItemsFromModel(items),
	})
}
