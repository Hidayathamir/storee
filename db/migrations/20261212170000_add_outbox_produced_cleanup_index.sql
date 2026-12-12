-- +migrate Up
create index idx_outboxes_produced_updated
    on outboxes (updated_at, id) where status = 'produced';

-- +migrate Down
drop index idx_outboxes_produced_updated;
