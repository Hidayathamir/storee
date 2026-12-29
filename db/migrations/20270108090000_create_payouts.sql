-- +migrate Up
create table payouts
(
    id             bigserial    primary key,
    seller_id      bigint       not null references users (id),
    request_id     uuid         not null,
    amount         bigint       not null check (amount > 0),
    bank_name      varchar(100) not null,
    account_number varchar(20)  not null,
    account_name   varchar(100) not null,
    created_at     timestamptz  not null default now(),
    unique (seller_id, request_id)
);
create index idx_payouts_seller_created on payouts (seller_id, created_at desc, id desc);

-- +migrate Down
-- Without the records the same money could be paid out again.
-- +migrate StatementBegin
do $$
begin
    if exists (select 1 from payouts) then
        raise exception 'cannot go back: there are payouts';
    end if;
end
$$;
-- +migrate StatementEnd
drop table payouts;
