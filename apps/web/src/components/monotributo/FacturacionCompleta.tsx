'use client';

import { type Topes } from '@/lib/api';
import { fecha, pesos } from '@/lib/formato';
import { FacturacionPrevia } from './FacturacionPrevia';
import { SubirMisComprobantes } from './SubirMisComprobantes';

const plural = (n: number, uno: string, varios: string) => `${n} ${n === 1 ? uno : varios}`;

/**
 * "Toda tu facturación": lo hecho con Facti (se suma solo) más lo facturado antes o fuera de Facti.
 * ARCA no da eso por web service, así que el usuario escribe el total que le muestra ARCA o sube el
 * archivo de Mis Comprobantes.
 */
export function FacturacionCompleta({ topes, onImportado }: { topes?: Topes; onImportado: () => void }) {
  if (!topes) return <div className="skeleton h-[360px] rounded-tarjeta" />;
  const ext = topes.externos;
  const cargado = ext.cantidad > 0 || !!topes.previa;
  const total = topes.facti + topes.externo;
  const parteFacti = total > 0 ? Math.max(0, Math.min(100, (topes.facti / total) * 100)) : 100;

  return (
    <section className="flex flex-col gap-5 rounded-tarjeta bg-superficie p-5 shadow-tarjeta sm:p-7">
      <div>
        <h2 className="text-[22px] font-bold">Toda tu facturación</h2>
        <p className="text-texto-suave">Lo que facturás con Facti se suma solo. Para que el tope sea exacto, sumá lo que facturaste antes o desde la web de ARCA.</p>
      </div>

      {/* Con Facti / fuera de Facti */}
      <div className="flex flex-col gap-3">
        <div className="flex h-3 overflow-hidden rounded-full bg-fondo" aria-hidden="true">
          <div className="h-full bg-primario transition-[width] duration-500" style={{ width: `${parteFacti}%` }} />
          <div className="h-full bg-facti/50" style={{ width: `${100 - parteFacti}%` }} />
        </div>
        <dl className="grid grid-cols-1 gap-3 min-[460px]:grid-cols-2">
          <div className="flex items-center gap-3">
            <span className="h-3 w-3 flex-none rounded-full bg-primario" />
            <div className="flex min-w-0 flex-col">
              <dt className="text-texto-suave">Con Facti</dt>
              <dd className="font-semibold tabular-nums">{pesos(topes.facti)}</dd>
            </div>
          </div>
          <div className="flex items-center gap-3">
            <span className="h-3 w-3 flex-none rounded-full bg-facti/50" />
            <div className="flex min-w-0 flex-col">
              <dt className="text-texto-suave">Antes o fuera de Facti</dt>
              <dd className="font-semibold tabular-nums">{cargado ? pesos(topes.externo) : 'Sin cargar'}</dd>
            </div>
          </div>
        </dl>
        {ext.cantidad > 0 && (
          <p className="text-texto-tenue">
            Importaste {plural(ext.cantidad, 'comprobante', 'comprobantes')}
            {ext.desde && ext.hasta ? ` (del ${fecha(ext.desde)} al ${fecha(ext.hasta)})` : ''}
            {ext.ultimaImportacion ? `. Última vez: ${fecha(ext.ultimaImportacion.slice(0, 10))}` : ''}.
          </p>
        )}
      </div>

      <div className="flex flex-col gap-3 border-t border-[#EDF0F6] pt-5">
        {ext.cantidad > 0 && !topes.previa ? (
          <>
            <strong>¿Facturaste más desde la web de ARCA?</strong>
            <p className="text-texto-suave">Subí de nuevo el archivo de Mis Comprobantes: lo que ya estaba no se cuenta dos veces.</p>
            <SubirMisComprobantes onImportado={onImportado} />
          </>
        ) : (
          <>
            <strong>Lo que facturaste antes de Facti</strong>
            <FacturacionPrevia key={topes.previa?.cargadaEn ?? 'sin-cargar'} previa={topes.previa} onGuardado={onImportado} />
          </>
        )}
      </div>
    </section>
  );
}
