package handler

import (
	"encoding/json"
	"errors"
	"event-service/internal/model"
	"event-service/internal/service"
	"log"
	"net/http"
)

type EventHandler struct {
	svc *service.EventService
}

func New(svc *service.EventService) *EventHandler {
	return &EventHandler{svc: svc}

}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (h *EventHandler) List(w http.ResponseWriter, r *http.Request) {
	events, err := h.svc.List(r.Context())
	if err != nil {
		log.Printf("ListEvents: %v", err)
		writeError(w, http.StatusInternalServerError, "не получилось найти мероприятия")
		return

	}
	writeJSON(w, http.StatusOK, events)
}

func (h *EventHandler) Create(w http.ResponseWriter, r *http.Request) {
	var e model.Event
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		writeError(w, http.StatusBadRequest, "невалидный JSON")
		return
	}
	created, err := h.svc.Create(r.Context(), e)
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		log.Printf("CreateEvent: %v", err)
		writeError(w, http.StatusInternalServerError, "не получилось создать событие")
		return
	}

	writeJSON(w, http.StatusCreated, created)

}
