/**
 * Lee el resumen de cuenta de Payoneer, Wise o Deel (CSV) y saca los cobros del exterior: lo que entró,
 * con fecha, monto, moneda y quién pagó. Se lee en el navegador: el archivo no sale de la compu.
 *
 * Los formatos cambian seguido, así que no se ata a uno: busca las columnas por nombre
 * (Date / Amount / Currency / Payer Name / Description…, en inglés o castellano).
 */

export type Origen = 'Wise' | 'Payoneer' | 'Deel' | 'Otro';

export interface CobroExterior {
  /** Identificador del cobro en la plataforma (o uno armado con fecha, monto y pagador). */
  id: string;
  fecha: string; // AAAA-MM-DD
  monto: number;
  moneda: string; // ISO: USD, EUR, GBP…
  pagador: string;
  descripcion: string;
  origen: Origen;
}

export interface LecturaCobros {
  origen: Origen;
  cobros: CobroExterior[];
  /** Movimientos que no son cobros (pagos, conversiones, salidas): se cuentan para avisar. */
  descartados: number;
}

/** Monedas que acepta la Factura E en Facti. */
export const MONEDAS_FACTURABLES = ['USD', 'EUR'];

// ---------- CSV ----------

function separador(primera: string): string {
  const cuenta = (c: string) => primera.split(c).length - 1;
  return [',', ';', '\t'].sort((a, b) => cuenta(b) - cuenta(a))[0]!;
}

/** Filas del CSV, respetando comillas (con separadores y saltos de línea adentro). */
export function filasCsv(texto: string): string[][] {
  const t = texto.replace(/^\uFEFF/, '');
  const sep = separador(t.split(/\r?\n/, 1)[0] ?? '');
  const filas: string[][] = [];
  let fila: string[] = [];
  let campo = '';
  let entreComillas = false;
  for (let i = 0; i < t.length; i++) {
    const c = t[i]!;
    if (entreComillas) {
      if (c === '"' && t[i + 1] === '"') {
        campo += '"';
        i++;
      } else if (c === '"') entreComillas = false;
      else campo += c;
    } else if (c === '"') entreComillas = true;
    else if (c === sep) {
      fila.push(campo);
      campo = '';
    } else if (c === '\n' || c === '\r') {
      if (c === '\r' && t[i + 1] === '\n') i++;
      fila.push(campo);
      if (fila.some((x) => x.trim())) filas.push(fila);
      fila = [];
      campo = '';
    } else campo += c;
  }
  fila.push(campo);
  if (fila.some((x) => x.trim())) filas.push(fila);
  return filas;
}

// ---------- Columnas ----------

const norm = (s: string) =>
  s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().replace(/[^a-z0-9]+/g, ' ').trim();

/** Nombres posibles de cada columna, del más específico al más genérico. */
const COLUMNAS = {
  id: ['transferwise id', 'transaction id', 'payment id', 'invoice id', 'invoice number', 'id', 'reference number'],
  fecha: ['finished on', 'completed on', 'transaction date', 'payment date', 'paid on', 'paid at', 'date', 'created on', 'fecha', 'fecha de pago'],
  monto: ['target amount after fees', 'net amount', 'amount received', 'amount paid', 'total amount', 'amount', 'monto', 'importe', 'total'],
  moneda: ['target currency', 'amount currency', 'currency', 'moneda', 'divisa'],
  pagador: ['payer name', 'source name', 'payer', 'sender', 'client name', 'client', 'company', 'customer', 'from', 'pagador', 'cliente'],
  descripcion: ['description', 'payment reference', 'reference', 'memo', 'details', 'descripcion', 'concepto'],
  direccion: ['direction', 'type', 'transaction type', 'tipo'],
  estado: ['status', 'estado'],
} as const;

type Campo = keyof typeof COLUMNAS;

function indices(encabezado: string[]): Partial<Record<Campo, number>> {
  const h = encabezado.map(norm);
  const out: Partial<Record<Campo, number>> = {};
  const usadas = new Set<number>();
  for (const campo of Object.keys(COLUMNAS) as Campo[]) {
    for (const nombre of COLUMNAS[campo]) {
      const i = h.findIndex((x, j) => !usadas.has(j) && x === nombre);
      if (i >= 0) {
        out[campo] = i;
        usadas.add(i);
        break;
      }
    }
  }
  return out;
}

function detectarOrigen(texto: string, encabezado: string[]): Origen {
  const h = encabezado.map(norm).join('|');
  const t = texto.slice(0, 4000).toLowerCase();
  if (h.includes('transferwise') || (h.includes('direction') && h.includes('source name')) || t.includes('wise')) return 'Wise';
  if (t.includes('payoneer')) return 'Payoneer';
  if (t.includes('deel')) return 'Deel';
  return 'Otro';
}

// ---------- Valores ----------

/** "1,500.00", "1.500,00", "USD 1500", "+1 500.5" → número (NaN si no es). */
export function leerMonto(s: string): number {
  let t = s.replace(/[^\d.,\-]/g, '');
  if (!t) return NaN;
  const neg = t.startsWith('-') || /^\s*\(.*\)\s*$/.test(s);
  t = t.replace(/-/g, '');
  const ultPunto = t.lastIndexOf('.');
  const ultComa = t.lastIndexOf(',');
  if (ultPunto >= 0 && ultComa >= 0) {
    // El último que aparece es el decimal.
    t = ultComa > ultPunto ? t.replace(/\./g, '').replace(',', '.') : t.replace(/,/g, '');
  } else if (ultComa >= 0) {
    // Solo comas: decimal si hay 1 o 2 cifras después, si no es de miles.
    t = /,\d{1,2}$/.test(t) && t.split(',').length === 2 ? t.replace(',', '.') : t.replace(/,/g, '');
  } else if (ultPunto >= 0 && t.split('.').length > 2) {
    t = t.replace(/\./g, '');
  }
  const n = Number(t);
  return neg ? -n : n;
}

const MESES_EN = ['jan', 'feb', 'mar', 'apr', 'may', 'jun', 'jul', 'aug', 'sep', 'oct', 'nov', 'dec'];
const MESES_ES = ['ene', 'feb', 'mar', 'abr', 'may', 'jun', 'jul', 'ago', 'sep', 'oct', 'nov', 'dic'];

const iso = (a: number, m: number, d: number) =>
  a > 1900 && m >= 1 && m <= 12 && d >= 1 && d <= 31 ? `${a}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}` : '';

/** Fecha a AAAA-MM-DD. mesPrimero: si 03/04/2026 es 4 de marzo (formato de EE. UU.). */
export function leerFecha(s: string, mesPrimero = false): string {
  const t = s.trim();
  let m = t.match(/^(\d{4})[-/.](\d{1,2})[-/.](\d{1,2})/);
  if (m) return iso(+m[1]!, +m[2]!, +m[3]!);
  m = t.match(/^(\d{1,2})[-/.](\d{1,2})[-/.](\d{2,4})/);
  if (m) {
    const a = m[3]!.length === 2 ? 2000 + +m[3]! : +m[3]!;
    const [x, y] = [+m[1]!, +m[2]!];
    return mesPrimero ? iso(a, x, y) : iso(a, y, x);
  }
  // "Dec 20, 2026", "20 Dec 2026", "20 dic. 2026"
  const palabra = t.toLowerCase().match(/[a-z]{3,}/)?.[0]?.slice(0, 3);
  const numeros = t.match(/\d+/g)?.map(Number) ?? [];
  if (palabra && numeros.length >= 2) {
    const mes = Math.max(MESES_EN.indexOf(palabra), MESES_ES.indexOf(palabra)) + 1;
    const anio = numeros.find((n) => n > 1900);
    const dia = numeros.find((n) => n >= 1 && n <= 31);
    if (mes && anio && dia) return iso(anio, mes, dia);
  }
  return '';
}

/** Decide si las fechas dd/mm/aaaa del archivo vienen con el mes primero. */
function mesPrimeroEn(fechas: string[], origen: Origen): boolean {
  for (const f of fechas) {
    const m = f.trim().match(/^(\d{1,2})[-/.](\d{1,2})[-/.]\d{2,4}/);
    if (!m) continue;
    if (+m[1]! > 12) return false;
    if (+m[2]! > 12) return true;
  }
  // Wise usa día-mes; Payoneer y Deel, el formato de EE. UU.
  return origen === 'Payoneer' || origen === 'Deel';
}

/** "Payment from Acme Inc" → "Acme Inc". */
function pagadorDeDescripcion(d: string): string {
  const m = d.match(/(?:payment|transfer|received|money|funds|pago|cobro)\s+(?:received\s+)?(?:from|de)\s+(.+?)(?:\s+(?:for|ref|invoice|#|-)\b.*)?$/i);
  return m ? m[1]!.trim() : '';
}

const NO_ES_COBRO = /convert|conversion|exchange|cashback|interest|refund|reversal|reembolso|withdraw|retiro|top.?up|card|fee|cargo|transfer to|sent money|to bank|balance/i;
const ESTADO_MALO = /cancel|fail|declin|reject|refund|revert|pending|rechaz|pendiente/i;

/** Lee el CSV del resumen y devuelve los cobros (entradas de dinero), del más nuevo al más viejo. */
export function leerCobros(texto: string): LecturaCobros {
  const filas = filasCsv(texto);
  // El encabezado es la primera fila con una columna de fecha y otra de monto (algunos resúmenes traen títulos antes).
  let ini = filas.findIndex((f) => {
    const ix = indices(f);
    return ix.fecha !== undefined && ix.monto !== undefined;
  });
  if (ini < 0) throw new Error('No encontramos las columnas de fecha y monto. Bajá el resumen en formato CSV desde Payoneer, Wise o Deel.');
  const encabezado = filas[ini]!;
  const ix = indices(encabezado);
  const origen = detectarOrigen(texto, encabezado);
  const datos = filas.slice(ini + 1);
  const celda = (f: string[], c: Campo) => (ix[c] !== undefined ? (f[ix[c]!] ?? '').trim() : '');
  const mesPrimero = mesPrimeroEn(datos.map((f) => celda(f, 'fecha')), origen);

  const cobros: CobroExterior[] = [];
  let descartados = 0;
  for (const f of datos) {
    const montoTexto = celda(f, 'monto');
    let monto = leerMonto(montoTexto);
    let moneda = celda(f, 'moneda').toUpperCase();
    if (!moneda) moneda = montoTexto.match(/[A-Z]{3}/)?.[0] ?? (montoTexto.includes('€') ? 'EUR' : montoTexto.includes('$') ? 'USD' : '');
    const fecha = leerFecha(celda(f, 'fecha'), mesPrimero);
    const descripcion = celda(f, 'descripcion');
    const direccion = norm(celda(f, 'direccion'));
    const estado = celda(f, 'estado');
    if (!fecha || !Number.isFinite(monto)) continue; // filas de totales o vacías
    const sale = /\b(out|debit|sent|withdrawal|payout|egreso|salida)\b/.test(direccion);
    const entra = /\b(in|credit|received|incoming|deposit|ingreso|entrada)\b/.test(direccion);
    if (entra && monto < 0) monto = -monto;
    if (monto <= 0 || sale || (ESTADO_MALO.test(estado) && !/complet/i.test(estado)) || (!entra && NO_ES_COBRO.test(descripcion))) {
      descartados++;
      continue;
    }
    const pagador = celda(f, 'pagador') || pagadorDeDescripcion(descripcion);
    const id = celda(f, 'id') || `${fecha}-${monto}-${moneda}-${pagador}`;
    cobros.push({ id: `${origen}:${id}`, fecha, monto: Math.round(monto * 100) / 100, moneda: moneda || 'USD', pagador, descripcion, origen });
  }
  cobros.sort((a, b) => b.fecha.localeCompare(a.fecha));
  return { origen, cobros, descartados };
}

const MESES_LARGOS = ['enero', 'febrero', 'marzo', 'abril', 'mayo', 'junio', 'julio', 'agosto', 'septiembre', 'octubre', 'noviembre', 'diciembre'];

/** Descripción del ítem de la Factura E para un cobro: "Servicios de desarrollo - diciembre 2026". */
export function descripcionSugerida(c: CobroExterior, servicio = 'Servicios profesionales'): string {
  const [a, m] = c.fecha.split('-');
  return `${servicio} - ${MESES_LARGOS[Number(m) - 1]} ${a}`;
}

// ---------- De un cobro a la Factura E ----------

/** Lo que "Facturar" le pasa a Nueva factura (se guarda en sessionStorage, no en la URL). */
export interface FacturaDesdeCobro {
  cobroId: string;
  pagador: string;
  pais?: string;
  idImpositivo?: string;
  email?: string;
  moneda: string;
  monto: number;
  descripcion: string;
  origen: Origen;
  fecha: string;
}

const CLAVE_PREFILL = 'facti-factura-desde-cobro';
const claveFacturados = (cuentaId: number) => `facti-cobros-facturados-${cuentaId}`;

export function guardarFacturaDesdeCobro(f: FacturaDesdeCobro) {
  try {
    sessionStorage.setItem(CLAVE_PREFILL, JSON.stringify(f));
  } catch {
    /* sin almacenamiento: se carga a mano */
  }
}

/** La lee y la borra: se usa una sola vez. */
export function tomarFacturaDesdeCobro(): FacturaDesdeCobro | null {
  try {
    const s = sessionStorage.getItem(CLAVE_PREFILL);
    sessionStorage.removeItem(CLAVE_PREFILL);
    return s ? (JSON.parse(s) as FacturaDesdeCobro) : null;
  } catch {
    return null;
  }
}

/** Cobros ya facturados con Facti en esta compu: id del cobro → id del comprobante. */
export function cobrosFacturados(cuentaId: number): Record<string, number> {
  try {
    return JSON.parse(localStorage.getItem(claveFacturados(cuentaId)) ?? '{}') as Record<string, number>;
  } catch {
    return {};
  }
}

export function marcarCobroFacturado(cuentaId: number, cobroId: string, comprobanteId: number) {
  try {
    localStorage.setItem(claveFacturados(cuentaId), JSON.stringify({ ...cobrosFacturados(cuentaId), [cobroId]: comprobanteId }));
  } catch {
    /* no pasa nada: la próxima vez se reconoce por monto y fecha */
  }
}

const dias = (a: string, b: string) => (Date.parse(b) - Date.parse(a)) / 86_400_000;

/**
 * ¿Hay una Factura E que parezca de este cobro? Misma moneda, monto parecido (el cobro puede venir
 * con comisiones descontadas) y emitida entre 45 días antes y 45 después.
 */
export function facturaDelCobro<T extends { fecha: string; total: number; moneda: string }>(c: CobroExterior, facturas: T[]): T | undefined {
  const mon = c.moneda === 'USD' ? 'DOL' : c.moneda === 'EUR' ? '060' : c.moneda;
  return facturas.find((f) => f.moneda === mon && Math.abs(f.total - c.monto) <= Math.max(1, c.monto * 0.05) && Math.abs(dias(c.fecha, f.fecha)) <= 45);
}
