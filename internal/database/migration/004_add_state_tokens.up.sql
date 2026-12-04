alter table tokens
    add column state varchar(3) not null DEFAULT 'off';