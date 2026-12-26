CREATE TABLE events (
    id              SERIAL PRIMARY KEY,
    name            TEXT        NOT NULL,
    venue           TEXT        NOT NULL,
    event_date      TIMESTAMPTZ NOT NULL,
    total_quota     INT         NOT NULL CHECK (total_quota > 0),
    remaining_quota INT         NOT NULL CHECK (remaining_quota >= 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (remaining_quota <= total_quota)
);

CREATE TABLE bookings (
    id            SERIAL PRIMARY KEY,
    event_id      INT         NOT NULL REFERENCES events(id),
    customer_name TEXT        NOT NULL,
    quantity      INT         NOT NULL CHECK (quantity > 0),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_bookings_event_id ON bookings(event_id);
