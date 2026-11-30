-- Чаты Telegram, шаблоны, получатели и журналы отправки. Решения: раунд 2, 11–13, 22.

CREATE TABLE message_template (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    kind       TEXT        NOT NULL CHECK (kind IN ('day', 'before')),
    text       TEXT        NOT NULL CHECK (char_length(text) BETWEEN 1 AND 2000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Шаблоны по умолчанию (реш. 13, 19): «в день» и «напоминание»
INSERT INTO message_template (name, kind, text) VALUES
    ('Обычный', 'day', E'🎉 Сегодня день рождения: {фио}!\nОт всей семьи поздравляем — здоровья, счастья и тепла! 🎂'),
    ('Напоминание', 'before', E'⏰ Через {дней} день рождения:\n{фио} — {возраст} ({дата})');

CREATE TABLE chat (
    id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name               TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    -- задел под WhatsApp (раунд 2 п.2): сейчас только telegram
    channel            TEXT        NOT NULL DEFAULT 'telegram' CHECK (channel IN ('telegram')),
    -- ID чата в Telegram: у групп отрицательный, -100…
    external_id        BIGINT      NOT NULL,
    notify_time        TIME        NOT NULL DEFAULT '09:00',
    days_before        INTEGER     NOT NULL DEFAULT 0 CHECK (days_before IN (0, 1, 3, 7)),
    -- шаблон, выбранный в чате, удалить нельзя (RESTRICT; в API — 409)
    template_day_id    BIGINT      NOT NULL REFERENCES message_template (id) ON DELETE RESTRICT,
    template_before_id BIGINT      NULL     REFERENCES message_template (id) ON DELETE RESTRICT,
    last_error         TEXT        NULL CHECK (char_length(last_error) <= 500),
    last_error_at      TIMESTAMPTZ NULL,
    -- «Последнее сообщение доставлено …» на карточке чата (макет)
    last_sent_at       TIMESTAMPTZ NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (channel, external_id)
);

-- Получатели чата (реш. 12): правится только со стороны чата
CREATE TABLE person_chat (
    person_id BIGINT NOT NULL REFERENCES person (id) ON DELETE CASCADE,
    chat_id   BIGINT NOT NULL REFERENCES chat (id) ON DELETE CASCADE,
    PRIMARY KEY (person_id, chat_id)
);

CREATE INDEX person_chat_chat_id_idx ON person_chat (chat_id);

-- Защита от повторной отправки в группу (раунд 1 п.6) + 3 попытки (раунд 2 п.5)
CREATE TABLE notification_log (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    person_id   BIGINT      NOT NULL REFERENCES person (id) ON DELETE CASCADE,
    chat_id     BIGINT      NOT NULL REFERENCES chat (id) ON DELETE CASCADE,
    notify_date DATE        NOT NULL,
    kind        TEXT        NOT NULL CHECK (kind IN ('day', 'before')),
    status      TEXT        NOT NULL CHECK (status IN ('sent', 'failed')),
    attempts    INTEGER     NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    sent_at     TIMESTAMPTZ NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (person_id, chat_id, notify_date, kind)
);

CREATE INDEX notification_log_chat_id_idx ON notification_log (chat_id);

-- То же для лички (реш. 22). subject — кого поздравляем: личный контакт или общий родственник.
-- FK нет (две разные таблицы); удалили контакт/человека → старые строки журнала просто остаются.
CREATE TABLE dm_log (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     BIGINT      NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    subject     TEXT        NOT NULL CHECK (subject IN ('contact', 'person')),
    subject_id  BIGINT      NOT NULL,
    notify_date DATE        NOT NULL,
    kind        TEXT        NOT NULL CHECK (kind IN ('day', 'before')),
    status      TEXT        NOT NULL CHECK (status IN ('sent', 'failed')),
    attempts    INTEGER     NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    sent_at     TIMESTAMPTZ NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, subject, subject_id, notify_date, kind)
);
