CREATE TABLE members (
    email text PRIMARY KEY,
    role text NOT NULL CHECK (role IN ('admin', 'collaborator'))
);

CREATE TABLE collaborator_invites (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL,
    role text NOT NULL CHECK (role IN ('admin', 'collaborator')),
    created_by text NOT NULL REFERENCES members(email),
    token_hash bytea NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    accepted_at timestamptz,
    revoked_at timestamptz
);

CREATE UNIQUE INDEX collaborator_invites_open_email
ON collaborator_invites(email) WHERE accepted_at IS NULL AND revoked_at IS NULL;

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    email text NOT NULL,
    expires_at timestamptz NOT NULL
);

CREATE TABLE contract_versions (
    id text PRIMARY KEY,
    name text NOT NULL,
    photo_spec text NOT NULL,
    photo_weeks integer NOT NULL CHECK (photo_weeks > 0),
    photo_count integer NOT NULL CHECK (photo_count > 0),
    vaccine_spec text NOT NULL
);

INSERT INTO contract_versions VALUES (
    'pilot-v1', 'Piloto v1 · regras provisórias', 'weekly-photo/v1', 4, 3, 'scheduled-vaccine/v1'
);

CREATE TABLE adopters (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    phone text NOT NULL
);

CREATE TABLE adoptions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    adopter_id uuid NOT NULL REFERENCES adopters(id),
    dog text NOT NULL,
    adopted_on date NOT NULL,
    contract_version_id text NOT NULL REFERENCES contract_versions(id),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE adopter_invites (
    adoption_id uuid PRIMARY KEY REFERENCES adoptions(id),
    token_hash bytea NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz
);

CREATE TABLE tasks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    adoption_id uuid NOT NULL REFERENCES adoptions(id),
    kind text NOT NULL CHECK (kind IN ('photo', 'vaccine')),
    label text NOT NULL,
    specification text NOT NULL,
    occurrence text NOT NULL,
    due_on date NOT NULL,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'review', 'approved')),
    reason text NOT NULL DEFAULT '',
    UNIQUE (adoption_id, specification, occurrence)
);

CREATE INDEX tasks_due_on ON tasks(due_on);

CREATE TABLE evidence (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id uuid NOT NULL REFERENCES tasks(id),
    object_key text NOT NULL UNIQUE,
    file_name text NOT NULL,
    content_type text NOT NULL,
    status text NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted', 'approved', 'rejected')),
    reason text NOT NULL DEFAULT '',
    submitted_at timestamptz NOT NULL DEFAULT now(),
    reviewed_at timestamptz,
    reviewed_by text REFERENCES members(email)
);

CREATE UNIQUE INDEX evidence_one_submission ON evidence(task_id) WHERE status = 'submitted';
