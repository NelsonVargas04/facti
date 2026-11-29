-- Facturas A, B y M: la alícuota de IVA de cada ítem (en %). Nula en la C y la E.
alter table facti.items add column if not exists alicuota numeric(5, 2);
