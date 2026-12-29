-- +migrate Up
create table chats
(
    id                bigserial   primary key,
    sender_id         bigint      not null references users (id) on delete cascade,
    recipient_id      bigint      not null references users (id) on delete cascade,
    content           text        not null check (char_length(content) between 1 and 2000),
    client_message_id varchar(64) not null,
    read_at           timestamptz,
    created_at        timestamptz not null default now(),
    updated_at        timestamptz not null default now(),
    check (sender_id <> recipient_id)
);
create unique index idx_chats_sender_client_message on chats (sender_id, client_message_id);
create index idx_chats_sender_recipient on chats (sender_id, recipient_id, id);
create index idx_chats_recipient_sender on chats (recipient_id, sender_id, id);
create index idx_chats_unread on chats (recipient_id) where read_at is null;

-- +migrate Down
drop table chats;
