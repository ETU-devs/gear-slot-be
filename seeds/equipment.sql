-- seed_key не совпадает с названием: одинаковые модели реального оборудования допустимы.
-- Существующие предметы не обновляются, повторный запуск не создаёт дубликаты.
INSERT INTO equipment (seed_key, name, description, status) VALUES
 ('demo-projector', 'Projector Epson', 'Проектор для аудитории', 'available'),
 ('demo-laptop', 'Laptop Lenovo', 'Учебный ноутбук', 'available'),
 ('demo-camera', 'Camera Canon', 'Камера для съёмки мероприятий', 'available'),
 ('demo-microphone', 'Microphone Shure', 'Вокальный микрофон', 'available'),
 ('demo-tripod', 'Tripod Manfrotto', 'Штатив для камеры', 'available'),
 ('demo-speaker', 'Speaker JBL', 'Колонка на обслуживании', 'maintenance')
ON CONFLICT (seed_key) DO NOTHING;
