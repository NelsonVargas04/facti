'use client';

import { type Topes } from '@/lib/api';
import { fecha } from '@/lib/formato';
import { FacturacionPrevia } from './FacturacionPrevia';
import { SubirMisComprobantes } from './SubirMisComprobantes';

const plural = (n: number, uno: string, varios: string) => `${n} ${n === 1 ? uno : varios}`;

/**
 * Lo facturado antes o fuera de Facti. ARCA no lo da por web service, así que el usuario escribe el
 * total que le muestra ARCA o sube el archivo de Mis Comprobantes. Lo de Facti se suma solo.
 */
export function FacturacionCompleta({ topes, onImportado }: { topes?: Topes; onImportado: () => void }) {
  if (!topes) return <div className="skeleton h-[200px] rounded-tarjeta" />;
  const ext = topes.externos;
  const conArchivo = ext.cantidad > 0 && !topes.previa;

  return (
    <section className="flex flex-col gap-4 rounded-tarjeta bg-superficie p-5 shadow-tarjeta sm:p-7">
      <div>
        <h2 className="text-[20px] font-bold">{conArchivo ? 'Lo que facturaste fuera de Facti' : 'Lo que facturaste antes de Facti'}</h2>
        <p className="text-texto-suave">Lo que facturás con Facti se suma solo. Esto es para que el tope cuente también lo de antes.</p>
      </div>
      {conArchivo ? (
        <>
          <p className="text-texto-suave">
            Importaste {plural(ext.cantidad, 'comprobante', 'comprobantes')}
            {ext.desde && ext.hasta ? ` (del ${fecha(ext.desde)} al ${fecha(ext.hasta)})` : ''}. Si facturaste más desde la web de ARCA, subí el archivo de nuevo: lo que ya estaba no se
            cuenta dos veces.
          </p>
          <SubirMisComprobantes onImportado={onImportado} />
        </>
      ) : (
        <FacturacionPrevia key={topes.previa?.cargadaEn ?? 'sin-cargar'} previa={topes.previa} onGuardado={onImportado} />
      )}
    </section>
  );
}
