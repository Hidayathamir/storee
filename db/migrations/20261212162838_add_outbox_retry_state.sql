-- +migrate Up
alter table outboxes
    add column attempt_count int not null default 0,
    add column next_attempt_at timestamptz null,
    add column last_error text null;

create index idx_outboxes_pending_due
    on outboxes (created_at, id) where status = 'pending';

create index idx_outboxes_topic_key_id
    on outboxes (topic, key, id) where status in ('pending', 'dead');

-- +migrate Down
update outboxes set status = 'pending' where status = 'dead';
drop index idx_outboxes_topic_key_id;
drop index idx_outboxes_pending_due;
alter table outboxes
    drop column last_error,
    drop column next_attempt_at,
    drop column attempt_count;
