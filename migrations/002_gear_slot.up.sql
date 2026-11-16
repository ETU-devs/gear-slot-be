-- Аддитивное изменение: users, sessions и архивные tasks сохраняются.
ALTER TABLE users ADD COLUMN role VARCHAR(10) NOT NULL DEFAULT 'user'
 CHECK (role IN ('user', 'admin'));
CREATE TABLE equipment (
 id BIGSERIAL PRIMARY KEY,
 name VARCHAR(200) NOT NULL CHECK (length(btrim(name)) > 0),
 description TEXT NOT NULL DEFAULT '' CHECK (length(description) <= 10000),
 status VARCHAR(20) NOT NULL CHECK (status IN ('available', 'maintenance')),
 seed_key VARCHAR(50) UNIQUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE bookings (
 id BIGSERIAL PRIMARY KEY,
 user_id BIGINT NOT NULL REFERENCES users(id),
 equipment_id BIGINT NOT NULL REFERENCES equipment(id),
 start_time TIMESTAMPTZ NOT NULL,
 end_time TIMESTAMPTZ NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK (isfinite(start_time) AND isfinite(end_time) AND start_time < end_time)
);
CREATE INDEX bookings_user_id_id_idx ON bookings(user_id, id);
CREATE INDEX bookings_equipment_interval_idx ON bookings(equipment_id, start_time, end_time);
