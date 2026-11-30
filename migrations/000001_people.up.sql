-- Люди (общие родственники) и семьи. Решения: раунд 5 п.3–4, 10; решение 17.

CREATE TABLE person (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    last_name        TEXT        NOT NULL CHECK (char_length(last_name) BETWEEN 1 AND 100),
    first_name       TEXT        NOT NULL CHECK (char_length(first_name) BETWEEN 1 AND 100),
    middle_name      TEXT        NULL     CHECK (char_length(middle_name) <= 100),
    -- год неизвестен → birth_year_known = false, в дате год 2000 (високосный, чтобы 29 февраля было допустимо)
    birth_date       DATE        NOT NULL,
    birth_year_known BOOLEAN     NOT NULL DEFAULT TRUE,
    -- «Сабит — сын Нуржамал»: вид связи + к кому. Человека удалили → связь снимается (link_kind без link_person_id код не показывает)
    link_kind        TEXT        NULL CHECK (link_kind IN ('сын', 'дочь', 'муж', 'жена', 'брат', 'сестра', 'мать', 'отец',
                                                           'внук', 'внучка', 'племянник', 'племянница')),
    link_person_id   BIGINT      NULL REFERENCES person (id) ON DELETE SET NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (birth_year_known OR EXTRACT(YEAR FROM birth_date) = 2000),
    CHECK (link_person_id IS NULL OR link_person_id <> id)
);

CREATE INDEX person_link_person_id_idx ON person (link_person_id);

CREATE TABLE family (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- «Ахметовы» и «ахметовы» — одна семья
CREATE UNIQUE INDEX family_name_lower_uq ON family (lower(name));

-- Человек может быть в нескольких семьях (жена — в семье мужа и в родительской)
CREATE TABLE person_family (
    person_id BIGINT NOT NULL REFERENCES person (id) ON DELETE CASCADE,
    family_id BIGINT NOT NULL REFERENCES family (id) ON DELETE CASCADE,
    PRIMARY KEY (person_id, family_id)
);

CREATE INDEX person_family_family_id_idx ON person_family (family_id);
