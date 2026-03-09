package mailclient

import (
	"context"

	"email-notification-service/internal/model"

	mailgun "github.com/mailgun/mailgun-go/v4"
)

type EmailClient interface {
	Send(ctx context.Context, req model.EmailRequest) error
}

type MailgunClient struct {
	APIKey string          `json:"api_key"`
	Domain string          `json:"domain"`
	Client mailgun.Mailgun `json:"-"`
}

func NewMailgunClient(apiKey string, domain string) *MailgunClient {
	panic("not implemented")
}

func (c *MailgunClient) Send(ctx context.Context, req model.EmailRequest) error {
	panic("not implemented")
}
