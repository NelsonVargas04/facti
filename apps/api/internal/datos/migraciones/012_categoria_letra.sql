-- El padrón de ARCA describe la categoría como "C LOCACIONES DE SERVICIOS": queda solo la letra.
update facti.cuentas
   set categoria = upper(left(btrim(categoria), 1))
 where btrim(categoria) ~* '^[a-k]( |$)' and length(btrim(categoria)) > 1;
