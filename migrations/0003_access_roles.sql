
CREATE TABLE IF NOT EXISTS role_assignments (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id     text        NOT NULL,
    scope_kind  text        NOT NULL CHECK (scope_kind IN ('university', 'campus')),
    campus_code text,
    assigned_by uuid        REFERENCES users (id),
    assigned_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((scope_kind = 'university' AND campus_code IS NULL)
        OR (scope_kind = 'campus' AND campus_code IS NOT NULL))
);
CREATE UNIQUE INDEX IF NOT EXISTS role_assignments_unique_idx
    ON role_assignments (user_id, role_id, scope_kind, COALESCE(campus_code, ''));
CREATE UNIQUE INDEX IF NOT EXISTS role_assignments_one_campus_admin_idx
    ON role_assignments (campus_code) WHERE role_id = 'campus_admin';
CREATE INDEX IF NOT EXISTS role_assignments_user_idx ON role_assignments (user_id);

CREATE TABLE IF NOT EXISTS role_assignment_log (
    id            bigserial   PRIMARY KEY,
    action        text        NOT NULL CHECK (action IN ('assign', 'remove')),
    assignment_id uuid        NOT NULL,
    user_id       uuid        NOT NULL,
    role_id       text        NOT NULL,
    scope_kind    text        NOT NULL,
    campus_code   text,
    actor_id      uuid,
    actor_label   text        NOT NULL DEFAULT '',
    at            timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS role_assignment_log_campus_idx ON role_assignment_log (campus_code, at);