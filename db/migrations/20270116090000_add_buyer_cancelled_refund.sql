-- +migrate Up
alter table refunds drop constraint refunds_reason_check;
alter table refunds add constraint refunds_reason_check check (reason in ('late_payment', 'not_shipped', 'returned', 'shop_closed', 'buyer_cancelled'));

-- +migrate Down
update refunds set reason = 'not_shipped' where reason = 'buyer_cancelled';
alter table refunds drop constraint refunds_reason_check;
alter table refunds add constraint refunds_reason_check check (reason in ('late_payment', 'not_shipped', 'returned', 'shop_closed'));
