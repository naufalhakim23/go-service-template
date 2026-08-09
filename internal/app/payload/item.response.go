package payload

import (
	"time"

	"github.com/naufalhakim23/go-service-template/internal/app/repository/model"
)

type Item struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func ItemFromModel(item model.Item) Item {
	return Item{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

func ItemsFromModel(items []model.Item) []Item {
	out := make([]Item, 0, len(items))
	for _, item := range items {
		out = append(out, ItemFromModel(item))
	}
	return out
}
