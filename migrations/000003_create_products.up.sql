create table products (
   product_id      uuid primary key,
   code            varchar(100) not null unique,
   name            varchar(255) not null,
   group_id        uuid not null,
   base_price      bigint not null check ( base_price > 0 ),
   selling_price   bigint not null check ( selling_price >= 0 ),
   provider_status varchar(50) null default 'active',
   is_active       boolean not null default true,
   created_by      varchar(100) not null default 'Administrator',
   created_at      timestamptz not null default now(),
   updated_by      varchar(100) not null default 'Administrator',
   updated_at      timestamptz not null default now(),
   constraint fk_product_group foreign key ( group_id )
      references product_groups (id)
);

create index idx_products_group_active on
   products (
      group_id,
      is_active
   );