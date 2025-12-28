CREATE TABLE IF NOT EXISTS sessions (
    id bigserial primary key,
    session_id varchar(255) not null unique,
    user_id bigint not null references users(id) on delete cascade,
    expires_at timestamptz not null,
    max_expires_at timestamptz not null,
    created_at timestamptz default now() not null,
    updated_at timestamptz default now() not null
);