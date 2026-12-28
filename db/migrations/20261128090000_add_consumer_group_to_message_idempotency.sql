-- +migrate Up
-- De-duplication is per consumer group: one event is legitimately processed by
-- several groups on the same topic (e.g. the send and retry groups on
-- email.verification), so scoping the key by group is required.
alter table message_idempotency drop constraint message_idempotency_pkey;
alter table message_idempotency add column consumer_group varchar(255) not null default '';
alter table message_idempotency add primary key (idempotency_key, consumer_group);

-- +migrate Down
-- The old key holds one row per event, so the per-group rows are archived and
-- the group that sorts first stays as the marker. After a downgrade that marker
-- covers every group: a group that has not processed the event will skip it.
-- Drain the consumers first, or replay the missing groups from the archive.
lock table message_idempotency in access exclusive mode;
create table if not exists message_idempotency_group_archive as
    select * from message_idempotency with no data;
insert into message_idempotency_group_archive
    (idempotency_key, topic, partition, record_offset, processed_at, consumer_group)
    select idempotency_key, topic, partition, record_offset, processed_at, consumer_group
    from message_idempotency;
delete from message_idempotency later
    using message_idempotency first
    where first.idempotency_key = later.idempotency_key
      and first.consumer_group < later.consumer_group;
alter table message_idempotency drop constraint message_idempotency_pkey;
alter table message_idempotency drop column consumer_group;
alter table message_idempotency add primary key (idempotency_key);
