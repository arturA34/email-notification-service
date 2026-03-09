package config

import "os"

var _ = os.Getenv

type Config struct {
	Port           string `json:"port"`
	MailgunAPIKey  string `json:"mailgun_api_key"`
	MailgunDomain  string `json:"mailgun_domain"`
	SendGridAPIKey string `json:"sendgrid_api_key"`
}

func Load() *Config {
	panic("not implemented")
}

func (c *Config) Validate() error {
	panic("not implemented")
}
