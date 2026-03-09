package service

import (
	"context"
	"strconv"
	"time"

	"email-notification-service/internal/model"
	"email-notification-service/internal/repository"
	"email-notification-service/pkg/mailclient"
)

var IDx int

type NotifyServiceAPI interface {
	SendEmail(ctx context.Context, req model.EmailRequest) (model.EmailRecord, error)
	GetHistory(ctx context.Context) ([]model.EmailRecord, error)
}

type NotifyService struct {
	HistoryRepo repository.HistoryStore `json:"history_repo"`
	EmailClient mailclient.EmailClient  `json:"email_client"`
}

func NewNotifyService(historyRepo repository.HistoryStore, emailClient mailclient.EmailClient) *NotifyService {
	return &NotifyService{
		HistoryRepo: historyRepo,
		EmailClient: emailClient,
	}
}

func (s *NotifyService) SendEmail(ctx context.Context, req model.EmailRequest) (model.EmailRecord, error) {
	err := s.EmailClient.Send(ctx, req)
	if err != nil {
		return model.EmailRecord{}, err
	}
	eRec := model.EmailRecord{
		ID:        strconv.Itoa(IDx),
		Recipient: req.Recipient,
		Subject:   req.Subject,
		Body:      req.Body,
		SentAt:    time.Now(),
	}
	IDx++
	err = s.HistoryRepo.Save(ctx, eRec)
	if err != nil {
		return model.EmailRecord{}, err
	}
	return eRec, nil
}

func (s *NotifyService) GetHistory(ctx context.Context) ([]model.EmailRecord, error) {
	list, err := s.HistoryRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	return list, nil
}
