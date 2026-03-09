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
	return &HistoryRepository{
		Records: make([]model.EmailRecord, 0),
	}
}

func (r *HistoryRepository) Save(ctx context.Context, record model.EmailRecord) error {
	r.Records = append(r.Records, record)
	return nil
}

func (r *HistoryRepository) List(ctx context.Context) ([]model.EmailRecord, error) {
	return r.Records, nil
}
