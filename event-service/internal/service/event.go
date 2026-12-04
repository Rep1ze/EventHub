package service

import (
	"context"
	"errors"
	"event-service/internal/model"
	"event-service/internal/repository"
	"fmt"
	"strings"
)

type EventService struct {
	repo *repository.EventRepository
}

func New(repo *repository.EventRepository) *EventService {
	return &EventService{repo: repo}
}

var ErrValidation = errors.New("ошибка валидации")

func (s *EventService) Create(ctx context.Context, e model.Event) (model.Event, error) {
	if strings.TrimSpace(e.Title) == "" {
		return model.Event{}, fmt.Errorf("%w: название пусто", ErrValidation)
	}
	if e.TotalSeats <= 0 {
		return model.Event{}, fmt.Errorf("%w:  мест должно быть > 0", ErrValidation)
	}
	if e.EventDate.IsZero() {
		return model.Event{}, fmt.Errorf("%w: дата мероприятия важна", ErrValidation)
	}
	return s.repo.CreateEvent(ctx, e)
}

func (s *EventService) List(ctx context.Context) ([]model.Event, error) {
	return s.repo.ListEvents(ctx)
}
