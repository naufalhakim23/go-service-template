package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/naufalhakim23/go-service-template/internal/app/api"
	"github.com/naufalhakim23/go-service-template/internal/pkg"
)

type ItemHandler struct {
	HandlerOptions
}

func (h *ItemHandler) CreateItem(c *echo.Context) error {
	req := new(api.CreateItemRequest)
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

	return c.JSON(http.StatusCreated, api.ItemResponse{
		Status:  http.StatusCreated,
		Message: pkg.MsgItemCreated,
		Data:    api.ItemFromModel(item),
	})
}

func (h *ItemHandler) GetItem(c *echo.Context, id string) error {
	item, err := h.Service.Item.GetItem(c.Request().Context(), id)
	if err != nil {
		return h.respondError(c, err)
	}

	return c.JSON(http.StatusOK, api.ItemResponse{
		Status:  http.StatusOK,
		Message: pkg.MsgItemFetched,
		Data:    api.ItemFromModel(item),
	})
}

// Query params arrive already bound and type-checked by the generated wrapper.
func (h *ItemHandler) ListItems(c *echo.Context, params api.ListItemsParams) error {
	items, err := h.Service.Item.ListItems(c.Request().Context(), params)
	if err != nil {
		return h.respondError(c, err)
	}

	return c.JSON(http.StatusOK, api.ItemListResponse{
		Status:  http.StatusOK,
		Message: pkg.MsgItemListed,
		Data:    api.ItemsFromModel(items),
	})
}
