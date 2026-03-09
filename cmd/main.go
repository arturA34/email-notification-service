package main

import (
	"net/http"

	"email-notification-service/config"
	"email-notification-service/internal/handler"
	"email-notification-service/internal/repository"
	"email-notification-service/internal/service"
	"email-notification-service/pkg/mailclient"
)

func main() {
	panic("not implemented")
}

func buildServer(cfg *config.Config, notifyHandler *handler.NotifyHandler) *http.Server {
	panic("not implemented")
}

func wireDependencies(cfg *config.Config) (*repository.HistoryRepository, *mailclient.MailgunClient, *service.NotifyService, *handler.NotifyHandler) {
	panic("not implemented")
}
