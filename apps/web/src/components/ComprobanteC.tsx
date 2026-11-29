'use client';

import { useEffect, useState, type CSSProperties } from 'react';
import QRCode from 'qrcode';
import { nombrePropio } from '@/lib/formato';

export interface ItemComprobante {
  descripcion: string;
  cantidad: number;
  unidad?: string;
  precioUnitario: number;
  /** IVA en % (A, B y M). En la A y la M el precio es sin IVA; en la B, con IVA incluido. */
  alicuota?: number;
}

const LEYENDA_27618 =
  'El crédito fiscal discriminado en el presente comprobante, sólo podrá ser computado a efectos del Régimen de Sostenimiento e Inclusión Fiscal para Pequeños Contribuyentes de la Ley N° 27.618';
/** Alícuotas que ARCA lista en el pie de la Factura A, aunque estén en cero. */
const ALICUOTAS_PIE = [27, 21, 10.5, 5, 2.5, 0];
const pct = (a: number) => `${String(a).replace('.', ',')}%`;

export interface DatosComprobanteC {
  // Identificación del comprobante (por defecto Factura C)
  letra?: string;
  titulo?: string;
  cod?: string;
  // Emisor
  emisor: { razonSocial: string; domicilio: string; cuit: string; ingresosBrutos: string; inicioActividades: string; condicionIva?: string };
  // Cabecera
  puntoVenta: number;
  numero: number;
  fechaEmision: string; // dd/mm/yyyy
  periodo?: { desde: string; hasta: string; vtoPago: string };
  // Receptor
  receptor: { cuit: string; nombre: string; condicionIva: string; domicilio: string; condicionVenta: string };
  // Detalle y totales
  items: ItemComprobante[];
  otrosTributos?: number;
  /** Factura A a un monotributista (Ley 27.618). */
  leyenda27618?: boolean;
  // ARCA
  cae: string;
  caeVto: string; // dd/mm/yyyy
  qrUrl: string;
}

const fmt2 = (n: number) => n.toLocaleString('es-AR', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const nroComp = (pv: number, n: number) => ({ pv: String(pv).padStart(5, '0'), n: String(n).padStart(8, '0') });

const linea = '#1F2433';
const bold: CSSProperties = { fontWeight: 800 };
const fila: CSSProperties = { display: 'flex', gap: 6 };
const celda: CSSProperties = { padding: '7px 6px', borderBottom: '1px solid #E3E6EE' };
const th: CSSProperties = { padding: '7px 6px', fontWeight: 800, borderBottom: `1px solid ${linea}` };

/**
 * Comprobante en el formato oficial de ARCA (A4, 794×1123): la C sin IVA, la A y la M con el IVA
 * discriminado por alícuota, y la B con el IVA incluido (y el "IVA contenido" de la Ley 27.743).
 * El QR se genera de verdad a partir de la URL de verificación de ARCA.
 */
export function ComprobanteC({ datos }: { datos: DatosComprobanteC }) {
  const [qr, setQr] = useState<string | null>(null);
  const { pv, n } = nroComp(datos.puntoVenta, datos.numero);
  const letra = datos.letra ?? 'C';
  const titulo = datos.titulo ?? 'FACTURA';
  const cod = datos.cod ?? '011';

  const discrimina = letra === 'A' || letra === 'M';
  const r2 = (x: number) => Math.round(x * 100) / 100;
  const items = datos.items.map((it, i) => {
    const subtotal = r2(it.cantidad * it.precioUnitario);
    const conIva = discrimina ? r2(subtotal * (1 + (it.alicuota ?? 0) / 100)) : subtotal;
    return { ...it, codigo: String(i + 1).padStart(4, '0'), subtotal, conIva };
  });
  const subtotal = items.reduce((a, it) => a + it.subtotal, 0);
  const otros = datos.otrosTributos ?? 0;
  // IVA por alícuota, igual que la API: en la A y la M sobre el neto; en la B, el contenido en el precio.
  const porAlicuota = new Map<number, number>();
  for (const it of items) if (it.alicuota !== undefined) porAlicuota.set(it.alicuota, (porAlicuota.get(it.alicuota) ?? 0) + it.subtotal);
  const ivaDe = (a: number) => {
    const imp = porAlicuota.get(a) ?? 0;
    return letra === 'B' ? r2(imp - r2(imp / (1 + a / 100))) : r2((imp * a) / 100);
  };
  const ivaTotal = r2([...porAlicuota.keys()].reduce((s, a) => s + ivaDe(a), 0));
  const total = discrimina ? r2(subtotal + ivaTotal + otros) : r2(subtotal + otros);

  useEffect(() => {
    QRCode.toDataURL(datos.qrUrl, { margin: 0, width: 216, errorCorrectionLevel: 'M' })
      .then(setQr)
      .catch(() => setQr(null));
  }, [datos.qrUrl]);

  return (
    <div
      style={{
        width: 794,
        minHeight: 1123,
        boxSizing: 'border-box',
        padding: 40,
        background: '#fff',
        color: linea,
        fontFamily: "var(--font-jakarta), 'Plus Jakarta Sans', 'Segoe UI', sans-serif",
        fontSize: 12,
        lineHeight: 1.45,
        display: 'flex',
        flexDirection: 'column',
        gap: 10,
      }}
    >
      <div style={{ border: `1px solid ${linea}`, textAlign: 'center', fontWeight: 800, fontSize: 15, padding: 6, letterSpacing: '0.08em' }}>ORIGINAL</div>

      {/* Cabecera: emisor | letra | comprobante */}
      <div style={{ border: `1px solid ${linea}`, display: 'flex', position: 'relative' }}>
        <div style={{ flex: '1 1 0', padding: '16px 44px 14px 16px', display: 'flex', flexDirection: 'column', gap: 5, borderRight: `1px solid ${linea}` }}>
          <div style={{ fontSize: 20, fontWeight: 800, lineHeight: 1.2, marginBottom: 6 }}>{nombrePropio(datos.emisor.razonSocial)}</div>
          <div style={fila}><span style={bold}>Razón Social:</span><span>{nombrePropio(datos.emisor.razonSocial)}</span></div>
          <div style={fila}><span style={bold}>Domicilio Comercial:</span><span>{datos.emisor.domicilio}</span></div>
          <div style={fila}><span style={bold}>Condición frente al IVA:</span><span>{datos.emisor.condicionIva ?? 'Responsable Monotributo'}</span></div>
        </div>
        <div style={{ position: 'absolute', left: '50%', top: -1, transform: 'translateX(-50%)', width: 64, background: '#fff', border: `2px solid ${linea}`, borderTop: `1px solid ${linea}`, display: 'flex', flexDirection: 'column', alignItems: 'center', padding: '4px 0 6px' }}>
          <span style={{ fontSize: 38, fontWeight: 800, lineHeight: 1 }}>{letra}</span>
          <span style={{ fontSize: 11, fontWeight: 800 }}>COD. {cod}</span>
        </div>
        <div style={{ flex: '1 1 0', padding: '16px 16px 14px 48px', display: 'flex', flexDirection: 'column', gap: 5 }}>
          <div style={{ fontSize: 22, fontWeight: 800, letterSpacing: '0.02em', marginBottom: 4 }}>{titulo}</div>
          <div style={{ display: 'flex', gap: 18 }}>
            <div style={fila}><span style={bold}>Punto de Venta:</span><span style={bold}>{pv}</span></div>
            <div style={fila}><span style={bold}>Comp. Nro:</span><span style={bold}>{n}</span></div>
          </div>
          <div style={fila}><span style={bold}>Fecha de Emisión:</span><span style={bold}>{datos.fechaEmision}</span></div>
          <div style={fila}><span style={bold}>CUIT:</span><span>{datos.emisor.cuit}</span></div>
          <div style={fila}><span style={bold}>Ingresos Brutos:</span><span>{datos.emisor.ingresosBrutos}</span></div>
          <div style={fila}><span style={bold}>Fecha de Inicio de Actividades:</span><span>{datos.emisor.inicioActividades}</span></div>
        </div>
      </div>

      {/* Período */}
      {datos.periodo && (
        <div style={{ border: `1px solid ${linea}`, padding: '10px 16px', display: 'flex', flexWrap: 'wrap', gap: '6px 28px' }}>
          <div style={fila}><span style={bold}>Período Facturado Desde:</span><span>{datos.periodo.desde}</span></div>
          <div style={fila}><span style={bold}>Hasta:</span><span>{datos.periodo.hasta}</span></div>
          <div style={fila}><span style={bold}>Fecha de Vto. para el pago:</span><span>{datos.periodo.vtoPago}</span></div>
        </div>
      )}

      {/* Receptor */}
      <div style={{ border: `1px solid ${linea}`, padding: '12px 16px', display: 'grid', gridTemplateColumns: 'repeat(2, minmax(0, 1fr))', gap: '5px 20px' }}>
        <div style={fila}><span style={bold}>CUIT:</span><span>{datos.receptor.cuit}</span></div>
        <div style={fila}><span style={bold}>Apellido y Nombre / Razón Social:</span><span>{nombrePropio(datos.receptor.nombre)}</span></div>
        <div style={fila}><span style={bold}>Condición frente al IVA:</span><span>{datos.receptor.condicionIva}</span></div>
        <div style={fila}><span style={bold}>Domicilio:</span><span>{datos.receptor.domicilio}</span></div>
        <div style={fila}><span style={bold}>Condición de venta:</span><span>{datos.receptor.condicionVenta}</span></div>
      </div>

      {/* Detalle */}
      <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 12, border: `1px solid ${linea}` }}>
        <thead style={{ background: '#EEF0F5' }}>
          <tr>
            <th style={{ ...th, textAlign: 'left' }}>Código</th>
            <th style={{ ...th, textAlign: 'left' }}>Producto / Servicio</th>
            <th style={{ ...th, textAlign: 'right' }}>Cantidad</th>
            <th style={{ ...th, textAlign: 'left' }}>U. Medida</th>
            <th style={{ ...th, textAlign: 'right' }}>Precio Unit.</th>
            {discrimina ? (
              <>
                <th style={{ ...th, textAlign: 'right' }}>Subtotal</th>
                <th style={{ ...th, textAlign: 'right' }}>Alíc. IVA</th>
                <th style={{ ...th, textAlign: 'right' }}>Subtotal c/IVA</th>
              </>
            ) : (
              <>
                <th style={{ ...th, textAlign: 'right' }}>% Bonif</th>
                <th style={{ ...th, textAlign: 'right' }}>Imp. Bonif.</th>
                <th style={{ ...th, textAlign: 'right' }}>Subtotal</th>
              </>
            )}
          </tr>
        </thead>
        <tbody>
          {items.map((it) => (
            <tr key={it.codigo}>
              <td style={{ ...celda, textAlign: 'left' }}>{it.codigo}</td>
              <td style={{ ...celda, textAlign: 'left' }}>{it.descripcion}</td>
              <td style={{ ...celda, textAlign: 'right' }}>{fmt2(it.cantidad)}</td>
              <td style={{ ...celda, textAlign: 'left' }}>{it.unidad ?? 'unidades'}</td>
              <td style={{ ...celda, textAlign: 'right' }}>{fmt2(it.precioUnitario)}</td>
              {discrimina ? (
                <>
                  <td style={{ ...celda, textAlign: 'right' }}>{fmt2(it.subtotal)}</td>
                  <td style={{ ...celda, textAlign: 'right' }}>{pct(it.alicuota ?? 0)}</td>
                  <td style={{ ...celda, textAlign: 'right' }}>{fmt2(it.conIva)}</td>
                </>
              ) : (
                <>
                  <td style={{ ...celda, textAlign: 'right' }}>0,00</td>
                  <td style={{ ...celda, textAlign: 'right' }}>0,00</td>
                  <td style={{ ...celda, textAlign: 'right' }}>{fmt2(it.subtotal)}</td>
                </>
              )}
            </tr>
          ))}
        </tbody>
      </table>

      <div style={{ flex: 1 }} />

      {/* Totales */}
      <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
        <div style={{ width: 330, border: `1px solid ${linea}`, padding: '12px 16px', display: 'flex', flexDirection: 'column', gap: 4, fontSize: 13 }}>
          {discrimina ? (
            <>
              <div style={{ display: 'flex', justifyContent: 'space-between', gap: 24 }}><span style={bold}>Importe Neto Gravado: $</span><span>{fmt2(subtotal)}</span></div>
              {ALICUOTAS_PIE.map((a) => (
                <div key={a} style={{ display: 'flex', justifyContent: 'space-between', gap: 24 }}><span style={bold}>IVA {pct(a)}: $</span><span>{fmt2(ivaDe(a))}</span></div>
              ))}
            </>
          ) : (
            <div style={{ display: 'flex', justifyContent: 'space-between', gap: 24 }}><span style={bold}>Subtotal: $</span><span>{fmt2(subtotal)}</span></div>
          )}
          <div style={{ display: 'flex', justifyContent: 'space-between', gap: 24 }}><span style={bold}>Importe Otros Tributos: $</span><span>{fmt2(otros)}</span></div>
          <div style={{ display: 'flex', justifyContent: 'space-between', gap: 24, fontSize: 16, fontWeight: 800, borderTop: `1px solid ${linea}`, paddingTop: 8, marginTop: 4 }}><span style={bold}>Importe Total: $</span><span>{fmt2(total)}</span></div>
        </div>
      </div>

      {/* Factura B: Régimen de Transparencia Fiscal al Consumidor (Ley 27.743) */}
      {letra === 'B' && (
        <div style={{ border: `1px solid ${linea}`, padding: '10px 16px', display: 'flex', flexDirection: 'column', gap: 4 }}>
          <span style={{ fontWeight: 800, fontStyle: 'italic' }}>Régimen de Transparencia Fiscal al Consumidor (Ley 27.743)</span>
          <div style={{ display: 'flex', gap: 28 }}>
            <div style={fila}><span style={bold}>IVA Contenido: $</span><span>{fmt2(ivaTotal)}</span></div>
            <div style={fila}><span style={bold}>Otros Impuestos Nacionales Indirectos: $</span><span>0,00</span></div>
          </div>
        </div>
      )}

      {/* Factura A a monotributista (Ley 27.618) */}
      {datos.leyenda27618 && <div style={{ border: `1px solid ${linea}`, padding: '10px 16px', fontWeight: 700 }}>{LEYENDA_27618}</div>}

      {/* QR + ARCA + CAE */}
      <div style={{ borderTop: `1px solid ${linea}`, paddingTop: 12, display: 'flex', gap: 16, alignItems: 'center' }}>
        {qr ? (
          <img src={qr} width={108} height={108} alt="Código QR de ARCA para verificar el comprobante" />
        ) : (
          <div style={{ width: 108, height: 108, background: '#F2F5F9' }} />
        )}
        <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: 3 }}>
          <span style={{ fontSize: 20, fontWeight: 800, letterSpacing: '0.04em' }}>ARCA</span>
          <span style={{ fontWeight: 800, fontStyle: 'italic' }}>Comprobante Autorizado</span>
          <span style={{ fontSize: 11, color: '#4A5072', fontStyle: 'italic' }}>Esta Agencia no se responsabiliza por los datos ingresados en el detalle de la operación.</span>
        </div>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 4, alignItems: 'flex-end', fontSize: 13 }}>
          <span style={{ fontWeight: 700 }}>Pág. 1/1</span>
          <div style={fila}><span style={bold}>CAE N°:</span><span>{datos.cae}</span></div>
          <div style={fila}><span style={bold}>Fecha de Vto. de CAE:</span><span>{datos.caeVto}</span></div>
        </div>
      </div>

      <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 11, color: '#5A6080' }}>
        <span>Comprobante emitido por Web Service</span>
        <span>Generado con Facti</span>
      </div>
    </div>
  );
}
