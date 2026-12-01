create table users
(
    id serial primary key,
    name varchar(255) not null,
    email varchar(255) not null unique,
    password_hash varchar(511) not null,
    created_at timestamp not null
);