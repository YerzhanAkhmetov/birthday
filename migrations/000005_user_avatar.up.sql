-- Фото пользователя (решение пользователя 2026-11-26: храним в БД, а не файлами в томе).
-- Всегда JPEG 256×256, пересобранный бэкендом (метаданные отброшены) — обычно 10–40 КБ.
-- Новая таблица: старый код её не знает и работает как раньше. Колонка app_user.avatar_path не используется.
CREATE TABLE IF NOT EXISTS user_avatar (
    user_id    BIGINT      PRIMARY KEY REFERENCES app_user (id) ON DELETE CASCADE,
    data       BYTEA       NOT NULL CHECK (octet_length(data) BETWEEN 1 AND 262144),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
