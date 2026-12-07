create table products (
   id            bigserial primary key,
   code          varchar(100) not null unique,
   name          varchar(255) not null,
   category      varchar(50) not null,
   nominal       bigint not null check ( nominal > 0 ),
   selling_price bigint not null check ( selling_price >= 0 ),
   admin_fee     bigint not null default 0 check ( admin_fee >= 0 ),
   is_active     boolean not null default true,
   created_by    varchar(100) not null default 'Administrator',
   created_at    timestamptz not null default now(),
   updated_by    varchar(100) not null default 'Administrator',
   updated_at    timestamptz not null default now(),
   constraint products_category_check
      check ( category in ( 'PULSA',
                            'DATA',
                            'PLN_TOKEN',
                            'GAME_TOPUP' ) )
);

create index idx_products_category_active on
   products (
      category,
      is_active
   );