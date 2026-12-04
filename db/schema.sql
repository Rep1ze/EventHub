CREATE TABLE events (
    id              BIGSERIAL PRIMARY KEY,
    title           TEXT NOT NULL CHECK (length(trim(title)) > 0),
    event_date      TIMESTAMPTZ NOT NULL,
    total_seats     INTEGER NOT NULL CHECK (total_seats > 0),
    available_seats INTEGER NOT NULL
    CHECK (available_seats >= 0 AND available_seats <= total_seats),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE bookings (
    id         BIGSERIAL PRIMARY KEY,
    event_id   BIGINT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    user_name  TEXT NOT NULL,
    seats      INTEGER NOT NULL CHECK (seats > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);


CREATE INDEX idx_bookings_event_id ON bookings(event_id);