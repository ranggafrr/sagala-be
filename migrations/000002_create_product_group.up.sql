create table product_groups (
   id         uuid primary key,
   name       varchar(100) not null,
   category   uuid not null,
   image      varchar(100) null,
   banner     varchar(100) null,
   is_active  boolean not null default true,
   created_by varchar(100) not null default 'Administrator',
   created_at timestamptz not null default now(),
   updated_by varchar(100) not null default 'Administrator',
   updated_at timestamptz not null default now(),
   constraint fk_product_groups_category foreign key ( category )
      references categories ( category_id )
);