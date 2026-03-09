package config

import "os"
import "github.com/joho/godotenv"

var _ = os.Getenv
var _ = godotenv.Load()

const (
	envPort         = "PORT"
	envSMTPHost     = "SMTP_HOST"
	envSMTPPort     = "SMTP_PORT"
	envSMTPUsername = "SMTP_USERNAME"
	envSMTPPassword = "SMTP_PASSWORD"
)

type Config struct {
	Port         string `json:"port" validate:"required"`
	SMTPHost     string `json:"smtp_host" validate:"required"`
	SMTPPort     string `json:"smtp_port" validate:"required"`
	SMTPUsername string `json:"smtp_username" validate:"required"`
	SMTPPassword string `json:"smtp_password" validate:"required"`
}

func Load() *Config {
	return &Config{
		Port:         os.Getenv(envPort),
		SMTPHost:     os.Getenv(envSMTPHost),
		SMTPPort:     os.Getenv(envSMTPPort),
		SMTPUsername: os.Getenv(envSMTPUsername),
		SMTPPassword: os.Getenv(envSMTPPassword),
	}
}

func (c *Config) Validate() error {
	panic("not implemented")
}
