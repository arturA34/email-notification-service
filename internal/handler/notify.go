package handler

import (
	"email-notification-service/internal/model"
	"encoding/json"
	"log"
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
	return &NotifyHandler{
		NotifyService: notifyService,
	}
}

func (h *NotifyHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /notify", h.HandleNotify)
	mux.HandleFunc("GET /notify/history", h.HandleHistory)
}

func (h *NotifyHandler) HandleNotify(w http.ResponseWriter, r *http.Request) {
	var req model.EmailRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("ERROR internal/handler/notify.go: %s", err.Error())
		http.Error(w, "error decoding json", http.StatusInternalServerError)
		return
	}

	email, err := h.NotifyService.SendEmail(r.Context(), req)
	if err != nil {
		log.Printf("ERROR internal/handler/notify.go: %s", err.Error())
		http.Error(w, "error sending email", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(email)
	if err != nil {
		log.Printf("ERROR internal/handler/notify.go: %s", err.Error())
		return
	}
}

func (h *NotifyHandler) HandleHistory(w http.ResponseWriter, r *http.Request) {
	history, err := h.NotifyService.GetHistory(r.Context())
	if err != nil {
		log.Printf("ERROR internal/handler/notify.go: %s", err.Error())
		http.Error(w, "error sending email", http.StatusInternalServerError)
		return
	}
	err = json.NewEncoder(w).Encode(history)
	if err != nil {
		log.Printf("ERROR internal/handler/notify.go: %s", err.Error())
		return
	}
}
