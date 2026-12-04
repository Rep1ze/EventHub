package repository

import (
	"context"
	"event-service/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EventRepository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) ListEvents(ctx context.Context) ([]model.Event, error) {
	rows, err := r.pool.Query(ctx, "SELECT id, title, event_date, total_seats, available_seats FROM events ORDER BY event_date")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := make([]model.Event, 0)
	for rows.Next() {
		var e model.Event
		if err := rows.Scan(&e.ID, &e.Title, &e.EventDate, &e.TotalSeats, &e.AvailableSeats); err != nil {
			return nil, err
		}
		events = append(events, e)

	}
	if err := rows.Err(); err != nil {
		return nil, err

	}
	return events, nil
}

func (r *EventRepository) CreateEvent(ctx context.Context, e model.Event) (model.Event, error) {
	err := r.pool.QueryRow(ctx, "INSERT INTO events (title, event_date, total_seats, available_seats) VALUES "+
		"($1, $2, $3, $3) RETURNING id, available_seats", e.Title, e.EventDate, e.TotalSeats).Scan(&e.ID, &e.AvailableSeats)
	if err != nil {
		return model.Event{}, err
	}
	return e, nil
}
