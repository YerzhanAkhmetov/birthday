-- Защита входа и журнал действий админа. Решение 26.

-- Блокировка подбора пароля по паре «логин + IP» (не весь аккаунт — иначе человека можно запереть нарочно).
-- login — как ввели (в нижнем регистре, обрезан до 64), пользователя с таким логином может и не быть.
CREATE TABLE login_lock (
    login        TEXT        NOT NULL CHECK (char_length(login) <= 64),
    ip           INET        NOT NULL,
    fails        INTEGER     NOT NULL DEFAULT 0 CHECK (fails >= 0),
    -- 0 → следующая блокировка на 15 минут, 1 и больше → на 1 час
    level        INTEGER     NOT NULL DEFAULT 0 CHECK (level >= 0),
    locked_until TIMESTAMPTZ NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (login, ip)
);

-- 2FA админа: «Это я / Это не я» в Telegram. id — случайный UUID, а не счётчик:
-- по нему браузер ждёт ответа, угадать чужой id нельзя.
CREATE TABLE login_2fa (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    BIGINT      NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    ip         INET        NOT NULL,
    status     TEXT        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'ok', 'denied')),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX login_2fa_user_id_idx ON login_2fa (user_id);

-- Кто из админов что сделал. Без ФИО и паролей — только id. Пользователя удалили → запись журнала остаётся.
CREATE TABLE audit_log (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_user_id BIGINT      NULL REFERENCES app_user (id) ON DELETE SET NULL,
    action        TEXT        NOT NULL CHECK (char_length(action) BETWEEN 1 AND 64),
    target_id     BIGINT      NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX audit_log_created_at_idx ON audit_log (created_at DESC);
