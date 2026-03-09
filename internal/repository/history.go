package repository

import (
	"context"

	"email-notification-service/internal/model"
)

type HistoryStore interface {
	Save(ctx context.Context, record model.EmailRecord) error
	List(ctx context.Context) ([]model.EmailRecord, error)
}

type HistoryRepository struct {
	Records []model.EmailRecord `json:"records"`
}

func NewHistoryRepository() *HistoryRepository {
	panic("not implemented")
}

func (r *HistoryRepository) Save(ctx context.Context, record model.EmailRecord) error {
	panic("not implemented")
}

func (r *HistoryRepository) List(ctx context.Context) ([]model.EmailRecord, error) {
	panic("not implemented")
}
