package mailclient

import (
	"context"
	"net/smtp"

	"email-notification-service/internal/model"
)

var _ = smtp.PlainAuth

type EmailClient interface {
	Send(ctx context.Context, req model.EmailRequest) error
}

type SMTPClient struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewSMTPClient(host string, port string, username string, password string) *SMTPClient {
	return &SMTPClient{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
	}
}

func (c *SMTPClient) Send(ctx context.Context, req model.EmailRequest) error {
	auth := smtp.PlainAuth("", c.Username, c.Password, c.Host)

	to := []string{req.Recipient}
	msg := []byte("To: " + req.Recipient + "\r\n" +
		"Subject: " + req.Subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=\"UTF-8\"\r\n" +
		"\r\n" +
		req.Body + "\r\n")
	err := smtp.SendMail(c.Host+":"+c.Port, auth, c.Username, to, msg)
	if err != nil {
		return err
	}

	return nil
}
