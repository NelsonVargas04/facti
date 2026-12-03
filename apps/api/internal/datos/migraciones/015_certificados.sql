-- Certificado de ARCA propio de cada cuenta: el usuario lo da de alta en ARCA con el pedido (CSR)
-- que arma Facti y lo asocia a los web services. Así Facti no es representante de nadie.
-- La clave privada se guarda cifrada (AES-GCM) con FACTI_CLAVE_CERTIFICADOS, que no está en la base.
create table if not exists facti.certificados (
  cuenta_id bigint primary key references facti.cuentas (id) on delete cascade,
  cuit text not null,
  clave_cifrada bytea not null,
  pedido text not null,
  certificado text,
  vence timestamptz,
  actualizado_en timestamptz not null default now()
);

-- Solo la API la lee y escribe.
alter table facti.certificados enable row level security;
