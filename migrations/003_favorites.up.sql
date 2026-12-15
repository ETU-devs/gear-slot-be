CREATE TABLE favorites (
    user_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    equipment_id BIGINT NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, equipment_id)
);
CREATE INDEX idx_favorites_equipment ON favorites(equipment_id);