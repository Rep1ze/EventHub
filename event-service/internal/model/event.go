package model

import "time"

type Event struct {
	ID             int64     `json:"id"`
	Title          string    `json:"title"`
	EventDate      time.Time `json:"event_date"`
	TotalSeats     int       `json:"total_seats"`
	AvailableSeats int       `json:"available_seats"`
}
