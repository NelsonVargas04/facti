import type { DatosComprobanteC } from '@/components/ComprobanteC';
import type { DatosComprobanteE } from '@/components/ComprobanteE';
import { condicionTexto, MONEDA_ISO, type Comprobante, type Cuenta } from '@/lib/api';
import { fecha, formatearCuit, nombrePropio } from '@/lib/formato';

const TITULOS: Record<string, string> = { NC: 'NOTA DE CRÉDITO', ND: 'NOTA DE DÉBITO' };

/** Letra según el tipo de comprobante de ARCA (las notas de crédito y débito llevan la de su factura). */
function letraDe(tipo: number): string {
  if ([1, 2, 3].includes(tipo)) return 'A';
  if ([6, 7, 8].includes(tipo)) return 'B';
  if ([51, 52, 53].includes(tipo)) return 'M';
  return 'C';
}

/** Arma los datos del comprobante oficial (formato ARCA) a partir de lo guardado en la API. */
export function datosComprobante(c: Comprobante, emisor: Cuenta): DatosComprobanteC {
  const r = c.receptor;
  const identificado = r.docNro && r.docNro !== '0';
  const letra = letraDe(c.tipo);
  return {
    letra,
    titulo: TITULOS[c.sigla] ?? 'FACTURA',
    cod: String(c.tipo).padStart(3, '0'),
    // Ley 27.618: Factura A (o su nota) a un monotributista.
    leyenda27618: letra === 'A' && [6, 13, 16].includes(r.condicionIvaId),
    emisor: {
      razonSocial: emisor.nombre || formatearCuit(emisor.cuit),
      domicilio: emisor.domicilio || '—',
      cuit: emisor.cuit,
      ingresosBrutos: emisor.ingresosBrutos || '—',
      inicioActividades: emisor.inicioActividades ? fecha(emisor.inicioActividades) : '—',
      condicionIva: letra === 'C' ? 'Responsable Monotributo' : 'IVA Responsable Inscripto',
    },
    puntoVenta: c.puntoVenta,
    numero: c.numero,
    fechaEmision: fecha(c.fecha),
    periodo: c.periodo ? { desde: fecha(c.periodo.desde), hasta: fecha(c.periodo.hasta), vtoPago: fecha(c.periodo.vtoPago) } : undefined,
    receptor: {
      cuit: identificado ? r.docNro : '',
      nombre: r.nombre || (identificado ? r.docNro : 'Consumidor final'),
      condicionIva: condicionTexto(r),
      domicilio: r.domicilio || '—',
      condicionVenta: c.condicionVenta || '—',
    },
    items: (c.items ?? []).map((it) => ({ descripcion: it.descripcion, cantidad: it.cantidad, unidad: it.unidad || undefined, precioUnitario: it.precioUnitario, alicuota: it.alicuota })),
    cae: c.cae,
    caeVto: fecha(c.caeVto),
    qrUrl: c.qr,
  };
}

const NOMBRE_MONEDA: Record<string, string> = { USD: 'Dólar Estadounidense', EUR: 'Euro' };

/** Datos de la Factura E (exportación) en el formato oficial de ARCA. */
export function datosComprobanteE(c: Comprobante, emisor: Cuenta): DatosComprobanteE {
  const r = c.receptor;
  const iso = MONEDA_ISO[c.moneda] ?? c.moneda;
  return {
    emisor: {
      razonSocial: emisor.nombre || formatearCuit(emisor.cuit),
      domicilio: emisor.domicilio || '—',
      cuit: emisor.cuit,
      ingresosBrutos: emisor.ingresosBrutos || '—',
      inicioActividades: emisor.inicioActividades ? fecha(emisor.inicioActividades) : '—',
      condicionIva: emisor.condicion === 'responsable_inscripto' ? 'IVA Responsable Inscripto' : 'Responsable Monotributo',
    },
    puntoVenta: c.puntoVenta,
    numero: c.numero,
    fechaEmision: fecha(c.fecha),
    receptor: { nombre: r.nombre, domicilio: r.domicilio, idImpositivo: r.docNro, pais: r.paisNombre ?? '' },
    moneda: { codigo: iso, nombre: NOMBRE_MONEDA[iso] ?? iso },
    cotizacion: c.cotizacion,
    formaPago: c.condicionVenta,
    fechaPago: c.fechaPago ? fecha(c.fechaPago) : '',
    items: (c.items ?? []).map((it) => ({ descripcion: it.descripcion, cantidad: it.cantidad, unidad: it.unidad || undefined, precioUnitario: it.precioUnitario })),
    cae: c.cae,
    caeVto: fecha(c.caeVto),
    qrUrl: c.qr,
  };
}

/** Nombre a mostrar del cliente de un comprobante. */
export function nombreCliente(c: Comprobante): string {
  const r = c.receptor;
  if (r.nombre) return nombrePropio(r.nombre);
  return r.docNro && r.docNro !== '0' ? formatearCuit(r.docNro) : 'Consumidor final';
}
