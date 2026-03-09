package service

import (
	"context"

	"email-notification-service/internal/model"
	"email-notification-service/internal/repository"
	"email-notification-service/pkg/mailclient"
)

type NotifyServiceAPI interface {
	SendEmail(ctx context.Context, req model.EmailRequest) (model.EmailRecord, error)
	GetHistory(ctx context.Context) ([]model.EmailRecord, error)
}

type NotifyService struct {
	HistoryRepo repository.HistoryStore `json:"history_repo"`
	EmailClient mailclient.EmailClient  `json:"email_client"`
}

func NewNotifyService(historyRepo repository.HistoryStore, emailClient mailclient.EmailClient) *NotifyService {
	panic("not implemented")
}

func (s *NotifyService) SendEmail(ctx context.Context, req model.EmailRequest) (model.EmailRecord, error) {
	panic("not implemented")
}

func (s *NotifyService) GetHistory(ctx context.Context) ([]model.EmailRecord, error) {
	panic("not implemented")
}
