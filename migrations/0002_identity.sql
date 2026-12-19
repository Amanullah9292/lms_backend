CREATE TABLE IF NOT EXISTS users (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    email         text        NOT NULL CHECK (email = lower(btrim(email)) AND email <> ''),
    password_hash text        NOT NULL,
    status        text        NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    full_name     text        NOT NULL CHECK (btrim(full_name) <> ''),
    father_name   text        NOT NULL CHECK (btrim(father_name) <> ''),
    cnic          text        NOT NULL CHECK (btrim(cnic) <> ''),
    birth_date    date        NOT NULL,
    gender        text        NOT NULL CHECK (btrim(gender) <> ''),
    phone         text        NOT NULL CHECK (btrim(phone) <> ''),
    address       text        NOT NULL CHECK (btrim(address) <> ''),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON users (email);

CREATE TABLE IF NOT EXISTS qualifications (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type           text        NOT NULL CHECK (btrim(type) <> ''),
    degree         text        NOT NULL CHECK (btrim(degree) <> ''),
    institution    text        NOT NULL CHECK (btrim(institution) <> ''),
    passing_year   integer     NOT NULL CHECK (passing_year BETWEEN 1950 AND 2200),
    obtained_marks integer     NOT NULL CHECK (obtained_marks >= 0),
    total_marks    integer     NOT NULL CHECK (total_marks >= 1),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    CHECK (obtained_marks <= total_marks)
);
CREATE INDEX IF NOT EXISTS qualifications_user_idx ON qualifications (user_id);

CREATE TABLE IF NOT EXISTS token_blocklist (
    token_id      text        PRIMARY KEY,
    blocked_until timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS token_blocklist_until_idx ON token_blocklist (blocked_until);