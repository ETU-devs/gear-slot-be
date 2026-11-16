-- Только для осознанного отката: данные оборудования и броней будут потеряны.
DROP TABLE bookings;
DROP TABLE equipment;
ALTER TABLE users DROP COLUMN role;
