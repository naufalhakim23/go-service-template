package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/naufalhakim23/go-service-template/internal/app/repository/model"
	"github.com/naufalhakim23/go-service-template/internal/pkg"
)

type (
	IItemRepository interface {
		CreateItem(ctx context.Context, item model.Item) (model.Item, error)
		GetItemByID(ctx context.Context, id string) (model.Item, error)
		ListItems(ctx context.Context, limit, offset int) ([]model.Item, error)
	}

	ItemRepository struct {
		RepositoryOption
	}
)

func InitiateItemRepository(opt RepositoryOption) IItemRepository {
	return &ItemRepository{RepositoryOption: opt}
}

func (r *ItemRepository) CreateItem(ctx context.Context, item model.Item) (docs model.Item, err error) {
	query := fmt.Sprintf(`
	INSERT INTO %s (id, name, description)
	VALUES ($1, $2, $3)
	RETURNING id, name, description, created_at, updated_at`, TableItems)

	if err = r.DB.GetContext(ctx, &docs, query, item.ID, item.Name, item.Description); err != nil {
		if isUniqueViolation(err) {
			return docs, pkg.NewConflictError(pkg.MsgItemExists, err)
		}
		return docs, pkg.NewDatabaseError(err)
	}

	return docs, nil
}

func (r *ItemRepository) GetItemByID(ctx context.Context, id string) (docs model.Item, err error) {
	query := fmt.Sprintf(`
	SELECT id, name, description, created_at, updated_at
	FROM %s
	WHERE id = $1`, TableItems)

	if err = r.DB.GetContext(ctx, &docs, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return docs, pkg.NewNotFoundError(pkg.MsgItemNotFound, err)
		}
		return docs, pkg.NewDatabaseError(err)
	}

	return docs, nil
}

// ListItems pages newest first. id breaks the tie so two rows written in the same
// transaction never swap places between pages.
func (r *ItemRepository) ListItems(ctx context.Context, limit, offset int) (docs []model.Item, err error) {
	query := fmt.Sprintf(`
	SELECT id, name, description, created_at, updated_at
	FROM %s
	ORDER BY created_at DESC, id DESC
	LIMIT $1 OFFSET $2`, TableItems)

	if err = r.DB.SelectContext(ctx, &docs, query, limit, offset); err != nil {
		return nil, pkg.NewDatabaseError(err)
	}

	return docs, nil
}
