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
	cfg := config.Load()
	h := wireDependencies(cfg)
	s := buildServer(cfg, h)
	err := s.ListenAndServe()
	if err != nil {
		return
	}
}

func buildServer(cfg *config.Config, notifyHandler *handler.NotifyHandler) *http.Server {
	mux := http.NewServeMux()
	notifyHandler.RegisterRoutes(mux)
	return &http.Server{
		Handler: mux,
		Addr:    ":" + cfg.Port,
	}
}

func wireDependencies(cfg *config.Config) *handler.NotifyHandler {
	repo := repository.NewHistoryRepository()
	mail := mailclient.NewSMTPClient(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword)
	notif := service.NewNotifyService(repo, mail)
	h := handler.NewNotifyHandler(notif)
	return h
}
