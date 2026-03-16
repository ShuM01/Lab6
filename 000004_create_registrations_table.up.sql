CREATE TABLE registrations (
    registration_id BIGSERIAL PRIMARY KEY,
    student_id BIGINT NOT NULL REFERENCES students(student_id) ON DELETE CASCADE,
    event_id BIGINT NOT NULL REFERENCES events(event_id) ON DELETE CASCADE,
    registered_at TIMESTAMPTZ DEFAULT NOW()
);