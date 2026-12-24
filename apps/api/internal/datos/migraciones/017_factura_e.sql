-- Factura E (WSFEX): país de destino del cliente del exterior (código y nombre de la tabla de ARCA).
-- El ID impositivo va en receptor_doc_nro (doc_tipo 0) y la fecha de pago en vto_pago.
alter table facti.comprobantes add column if not exists receptor_pais int;
alter table facti.comprobantes add column if not exists receptor_pais_nombre text not null default '';
