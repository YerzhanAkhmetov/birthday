-- Шаг 12а-1: сброс пароля админа через Telegram (решения grill-me 12а-1, 2026-11-30).
-- Только новые колонки (NULL / с DEFAULT): старый код их не знает и работает как раньше.
-- Код из 6 цифр храним только хешем, живёт 15 минут; pwd_reset_attempts — сколько раз вводили (5 → код сгорает).
ALTER TABLE app_user ADD COLUMN IF NOT EXISTS pwd_reset_code_hash  TEXT        NULL;
ALTER TABLE app_user ADD COLUMN IF NOT EXISTS pwd_reset_expires_at TIMESTAMPTZ NULL;
ALTER TABLE app_user ADD COLUMN IF NOT EXISTS pwd_reset_attempts   INTEGER     NOT NULL DEFAULT 0;
