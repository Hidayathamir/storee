-- +migrate Up
alter table order_returns add column admin_note text not null default '';

-- +migrate Down
alter table order_returns drop column admin_note;
