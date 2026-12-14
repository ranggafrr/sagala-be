create table categories (
   category_id uuid primary key,
   name        varchar(255) not null,
   is_active   boolean not null default true,
   created_by  varchar(100) not null default 'Administrator',
   created_at  timestamptz not null default now(),
   updated_by  varchar(100) not null default 'Administrator',
   updated_at  timestamptz not null default now()
);