create table active_storage_blobs (
    id               bigserial  not null,
    key              text       not null,
    filename         text       not null,
    content_type     text,
    metadata         text,
    byte_size        bigint     not null,
    checksum         text,
    created_at       timestamp  not null,
    service_name     text       not null,
    primary key(id)
);
create unique index "index_active_storage_blobs_on_key" on active_storage_blobs(key);

create table active_storage_attachments (
    id               bigserial  not null,
    name             text       not null,
    record_type      text       not null,
    record_id        bigint     not null,
    blob_id          bigint     not null references active_storage_blobs(id),
    created_at       timestamp  not null,
    primary key(id)
);
create        index "index_active_storage_attachments_on_blob_id" on active_storage_attachments(blob_id);
create unique index "index_active_storage_attachments_uniqueness" on active_storage_attachments(record_type, record_id, name, blob_id);

-- Not currently used.
-- create table active_storage_variant_records (
--     id               bigserial  not null,
--     blob_id          bigint     not null references active_storage_blobs(id),
--     variation_digest text       not null,
--     primary key(id)
-- );
-- create unique index on active_storage_variant_records using btree (blob_id, variation_digest);
