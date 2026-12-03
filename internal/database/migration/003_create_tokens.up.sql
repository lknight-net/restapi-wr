create table tokens
(
    id           serial primary key,
    user_id      INTEGER      NOT NULL,
    value        varchar      not null unique,
    session_uuid varchar(256) not null unique,
    iot          timestamp    not null exp,
    timestamp                 not null,
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);