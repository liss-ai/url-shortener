create table if not exists links (
    short_code varchar(10) primary key,
    original_url text not null unique
);
