-- +migrate Up
alter table chats
    add column photo_key varchar(255) null,
    drop constraint chats_content_check,
    add constraint chats_content_check check (char_length(content) <= 2000 and (content <> '' or photo_key is not null));

-- +migrate Down
delete from chats where content = '';
alter table chats
    drop constraint chats_content_check,
    drop column photo_key,
    add constraint chats_content_check check (char_length(content) between 1 and 2000);
