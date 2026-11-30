-- Шаг 5б (решения 27 п.8, 28). Только новые NULL-колонки: старый код их не знает и работает как раньше.
-- tg_blocked_at — пользователь заблокировал бота (Telegram ответил 403): личку отвязали, профиль покажет «Telegram отключён».
ALTER TABLE app_user ADD COLUMN IF NOT EXISTS tg_blocked_at TIMESTAMPTZ NULL;
-- dm_error_at — когда последний раз писали админам о сбое лички этого пользователя (не чаще раза в сутки).
ALTER TABLE app_user ADD COLUMN IF NOT EXISTS dm_error_at TIMESTAMPTZ NULL;
