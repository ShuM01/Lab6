CREATE TABLE events (
    event_id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    location TEXT NOT NULL,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    organizer_id BIGINT NOT NULL REFERENCES organizers(organizer_id) ON DELETE CASCADE
);