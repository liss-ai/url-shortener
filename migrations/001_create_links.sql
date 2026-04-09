create table if not exists links (
    id bigserial primary key,
    short_code varchar(10) not null unique,
    original_url text not null unique,
    created_at timestamptz not null default now()
);
