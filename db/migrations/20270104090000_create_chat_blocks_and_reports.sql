-- +migrate Up
create table chat_blocks
(
    blocker_id bigint      not null references users (id) on delete cascade,
    blocked_id bigint      not null references users (id) on delete cascade,
    created_at timestamptz not null default now(),
    primary key (blocker_id, blocked_id),
    check (blocker_id <> blocked_id)
);

create table chat_reports
(
    id           bigserial    primary key,
    reporter_id  bigint       not null references users (id) on delete cascade,
    reported_id  bigint       not null references users (id) on delete cascade,
    last_chat_id bigint       not null references chats (id) on delete cascade,
    reason       varchar(20)  not null,
    note         text         not null default '',
    resolved_at  timestamptz,
    resolved_by  bigint       references users (id) on delete set null,
    created_at   timestamptz  not null default now(),
    updated_at   timestamptz  not null default now(),
    check (reporter_id <> reported_id)
);
create unique index idx_chat_reports_open on chat_reports (reporter_id, reported_id) where resolved_at is null;

-- +migrate Down
drop table chat_reports;
drop table chat_blocks;
