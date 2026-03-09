package handler

import (
	"net/http"

	"email-notification-service/internal/service"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

type NotifyHandler struct {
	NotifyService service.NotifyServiceAPI `json:"notify_service"`
}

func NewNotifyHandler(notifyService service.NotifyServiceAPI) *NotifyHandler {
	panic("not implemented")
}

func (h *NotifyHandler) RegisterRoutes(mux *http.ServeMux) {
	panic("not implemented")
}

func (h *NotifyHandler) HandleNotify(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}

func (h *NotifyHandler) HandleHistory(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}
