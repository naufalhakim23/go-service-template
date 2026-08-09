package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/naufalhakim23/go-service-template/internal/app/payload"
	"github.com/naufalhakim23/go-service-template/internal/app/repository/model"
)

type (
	IItemService interface {
		CreateItem(ctx context.Context, req payload.CreateItemRequest) (model.Item, error)
		GetItem(ctx context.Context, id string) (model.Item, error)
		ListItems(ctx context.Context, query payload.ListItemsQuery) ([]model.Item, error)
	}

	ItemService struct {
		ServiceOption
	}
)

func InitiateItemService(opt ServiceOption) IItemService {
	return &ItemService{ServiceOption: opt}
}

func (s *ItemService) CreateItem(ctx context.Context, req payload.CreateItemRequest) (model.Item, error) {
	item := model.Item{
		ID:          uuid.NewString(),
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
	}

	created, err := s.Repository.Item.CreateItem(ctx, item)
	if err != nil {
		return model.Item{}, err
	}

	s.Logger.Info("item created", "item_id", created.ID)

	return created, nil
}

func (s *ItemService) GetItem(ctx context.Context, id string) (model.Item, error) {
	return s.Repository.Item.GetItemByID(ctx, id)
}

func (s *ItemService) ListItems(ctx context.Context, query payload.ListItemsQuery) ([]model.Item, error) {
	query.Normalize()
	return s.Repository.Item.ListItems(ctx, query.Limit, query.Offset)
}
