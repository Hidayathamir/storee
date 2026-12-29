-- +migrate Up
create table shipment_events
(
    id          bigserial   primary key,
    shipment_id bigint      not null references shipments (id) on delete cascade,
    status      varchar(20) not null,
    place       text        not null default '',
    created_at  timestamptz not null default now(),
    unique (shipment_id, status)
);
insert into shipment_events (shipment_id, status, created_at)
select id, 'picked_up', shipped_at from shipments where shipped_at is not null;
insert into shipment_events (shipment_id, status, created_at)
select id, 'delivered', delivered_at from shipments where delivered_at is not null;

alter table shipments add column next_step_at timestamptz;
update shipments set next_step_at = now() where status = 'shipped';
create index idx_shipments_next_step_at on shipments (next_step_at) where next_step_at is not null;

-- +migrate Down
alter table shipments drop column next_step_at;
drop table shipment_events;
