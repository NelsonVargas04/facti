-- Lo facturado antes de usar Facti, escrito por el usuario tal cual se lo muestra ARCA en Monotributo
-- (ARCA no da Mis Comprobantes por web service). Se reparte parejo entre los meses de desde a hasta.
create table if not exists facti.facturacion_previa (
  cuenta_id bigint primary key references facti.cuentas (id) on delete cascade,
  total numeric(18, 2) not null check (total > 0),
  desde date not null,
  hasta date not null,
  cargada_en timestamptz not null default now()
);

-- Solo la API la lee y escribe.
alter table facti.facturacion_previa enable row level security;
