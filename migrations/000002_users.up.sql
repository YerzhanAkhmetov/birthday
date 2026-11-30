-- Пользователи и их личные друзья/коллеги. Решения: раунд 5, 20, 22, 26.

CREATE TABLE app_user (
    id                   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    display_name         TEXT        NOT NULL CHECK (char_length(display_name) BETWEEN 1 AND 100),
    -- логин храним в нижнем регистре: латиница, цифры, _ . -
    login                TEXT        NOT NULL UNIQUE CHECK (login ~ '^[a-z0-9_.-]{3,32}$'),
    password_hash        TEXT        NOT NULL,
    -- пароль задал админ (новый пользователь, сброс) → сначала сменить (реш. 26)
    must_change_password BOOLEAN     NOT NULL DEFAULT TRUE,
    -- +1 при смене пароля / выключении / «выйти везде» → старые токены перестают работать (реш. 26)
    token_version        INTEGER     NOT NULL DEFAULT 0,
    role                 TEXT        NOT NULL DEFAULT 'viewer' CHECK (role IN ('viewer', 'editor', 'admin')),
    active               BOOLEAN     NOT NULL DEFAULT TRUE,
    -- «я в календаре»: одна запись — максимум один пользователь
    person_id            BIGINT      NULL UNIQUE REFERENCES person (id) ON DELETE SET NULL,
    -- телефон только цифрами: 77012345678
    phone                TEXT        NULL CHECK (phone ~ '^7[0-9]{10}$'),
    email                TEXT        NULL CHECK (char_length(email) <= 254),
    avatar_path          TEXT        NULL,
    -- личка в Telegram (реш. 22): код привязки храним только хешем, живёт 15 минут
    tg_chat_id           BIGINT      NULL UNIQUE,
    tg_link_code_hash    TEXT        NULL,
    tg_link_expires_at   TIMESTAMPTZ NULL,
    dm_time              TIME        NOT NULL DEFAULT '09:00',
    dm_days_before       INTEGER     NOT NULL DEFAULT 0 CHECK (dm_days_before IN (0, 1, 3, 7)),
    dm_friends           BOOLEAN     NOT NULL DEFAULT TRUE,
    dm_colleagues        BOOLEAN     NOT NULL DEFAULT TRUE,
    dm_relatives         BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX app_user_tg_link_code_hash_uq ON app_user (tg_link_code_hash) WHERE tg_link_code_hash IS NOT NULL;

-- Личный список: видит только владелец (реш. 22). Удалили пользователя → его список удаляется.
CREATE TABLE contact (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_user_id    BIGINT      NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    kind             TEXT        NOT NULL CHECK (kind IN ('friend', 'colleague')),
    last_name        TEXT        NOT NULL CHECK (char_length(last_name) BETWEEN 1 AND 100),
    first_name       TEXT        NOT NULL CHECK (char_length(first_name) BETWEEN 1 AND 100),
    middle_name      TEXT        NULL     CHECK (char_length(middle_name) <= 100),
    birth_date       DATE        NOT NULL,
    birth_year_known BOOLEAN     NOT NULL DEFAULT TRUE,
    note             TEXT        NULL     CHECK (char_length(note) <= 500),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (birth_year_known OR EXTRACT(YEAR FROM birth_date) = 2000)
);

CREATE INDEX contact_owner_user_id_idx ON contact (owner_user_id);
