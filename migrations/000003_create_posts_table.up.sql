CREATE TABLE IF NOT EXISTS posts (
    id bigserial primary key,
    user_id bigint references users(id) on delete set null,
    title varchar(255) not null,
    "text" text not null,
    published_at timestamptz default now() not null,
    created_at timestamptz default now() not null,
    updated_at timestamptz default now() not null
);