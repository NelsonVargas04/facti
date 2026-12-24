-- Lo facturado antes de Facti se repartía desde hace 12 meses, pero ARCA lo cuenta desde el
-- inicio del período de recategorización (01/01 o 01/07): se corrige lo que ya estaba cargado.
update facti.facturacion_previa
set desde = case
	when extract(month from hasta) >= 7 then make_date(extract(year from hasta)::int, 1, 1)
	else make_date(extract(year from hasta)::int - 1, 7, 1)
end;
