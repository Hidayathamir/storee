-- +migrate Up
alter table orders drop constraint orders_status_check;
alter table orders add constraint orders_status_check
    check (status in ('pending_payment', 'paid', 'cancelled', 'shipped', 'completed'));

-- +migrate Down
alter table orders drop constraint orders_status_check;
alter table orders add constraint orders_status_check
    check (status in ('pending_payment', 'paid', 'cancelled'));
