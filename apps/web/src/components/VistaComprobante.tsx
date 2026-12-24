'use client';

import { ComprobanteC } from '@/components/ComprobanteC';
import { ComprobanteE } from '@/components/ComprobanteE';
import type { Comprobante, Cuenta } from '@/lib/api';
import { datosComprobante, datosComprobanteE } from '@/lib/comprobante';

/** El comprobante en formato oficial: la Factura E con su formato de exportación, el resto como A, B, C o M. */
export function VistaComprobante({ c, emisor }: { c: Comprobante; emisor: Cuenta }) {
  if (c.sigla === 'E') return <ComprobanteE datos={datosComprobanteE(c, emisor)} />;
  return <ComprobanteC datos={datosComprobante(c, emisor)} />;
}
