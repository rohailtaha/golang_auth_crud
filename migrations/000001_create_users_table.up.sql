CREATE TABLE IF NOT EXISTS users (
    id bigserial primary key,
    name varchar(255) not null,
    email varchar(255) not null unique,
    password varchar(255) null,
    auth_provider varchar(50) null,
    created_at timestamptz default now() not null,
    updated_at timestamptz default now() not null
);