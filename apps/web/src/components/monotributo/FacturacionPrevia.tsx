'use client';

import { useState } from 'react';
import { Icon } from '@/components/Icon';
import { guardarFacturacionPrevia, type FacturacionPrevia as Previa } from '@/lib/api';
import { fecha, pesos } from '@/lib/formato';
import { SubirMisComprobantes } from './SubirMisComprobantes';

const inputCls = 'h-12 w-full rounded-input border-[1.5px] border-borde bg-white px-4 text-base text-texto outline-none transition-colors focus:border-primario';
const pildora = 'btn-lift inline-flex h-11 items-center justify-center gap-2 whitespace-nowrap rounded-full border-[1.5px] px-5 font-bold';

function aNumero(s: string): number {
  return parseFloat(s.replace(/[^\d,.-]/g, '').replace(/\./g, '').replace(',', '.'));
}

/** Dónde está el número en ARCA: una muestra simple de la tarjeta de Monotributo. */
function DondeEsta() {
  return (
    <div className="flex flex-col gap-1 rounded-[14px] border-[1.5px] border-dashed border-borde bg-white px-4 py-3" aria-hidden="true">
      <span className="text-texto-tenue">En ARCA › Monotributo</span>
      <span className="font-semibold">Facturación electrónica</span>
      <span className="text-texto-suave">Comprobantes emitidos:</span>
      <span className="self-start rounded-[8px] bg-acento px-2 font-bold tabular-nums">$ 1.234.567,00</span>
    </div>
  );
}

/**
 * Lo facturado antes de Facti. ARCA no lo da por web service (Mis Comprobantes solo se ve en su web),
 * así que el usuario copia el número que ARCA le muestra en Monotributo. Lo que factura con Facti se
 * suma solo. Con `preguntar` arranca con "¿Ya facturaste antes?" (onboarding).
 */
export function FacturacionPrevia({ previa, preguntar = false, onGuardado }: { previa?: Previa | null; preguntar?: boolean; onGuardado?: () => void }) {
  const [actual, setActual] = useState<Previa | null>(previa ?? null);
  const [respuesta, setRespuesta] = useState<'no' | 'si' | 'despues' | null>(preguntar ? null : 'si');
  const [editando, setEditando] = useState(!previa);
  const [valor, setValor] = useState(previa ? previa.total.toLocaleString('es-AR') : '');
  const [guardando, setGuardando] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [conArchivo, setConArchivo] = useState(false);

  async function guardar() {
    const n = aNumero(valor);
    if (!Number.isFinite(n) || n < 0) {
      setError('Escribí el importe en pesos, por ejemplo 1.234.567,00.');
      return;
    }
    setGuardando(true);
    setError(null);
    const r = await guardarFacturacionPrevia(n);
    setGuardando(false);
    if (!r.ok) {
      setError(r.mensaje);
      return;
    }
    setActual(r.dato.previa);
    setEditando(!r.dato.previa);
    onGuardado?.();
  }

  if (actual && !editando) {
    const dias = actual.cargadaEn ? Math.floor((Date.now() - new Date(actual.cargadaEn).getTime()) / 86_400_000) : 0;
    const viejo = dias > 30;
    return (
      <div
        role="status"
        className={`aparece flex flex-wrap items-center justify-between gap-x-4 gap-y-3 rounded-[14px] px-5 py-4 ${viejo ? 'bg-aviso-suave text-aviso-texto' : 'bg-exito-suave text-exito-texto'}`}
      >
        <span className="flex min-w-0 flex-[1_1_320px] items-start gap-3">
          <Icon name={viejo ? 'alerta' : 'check-circulo'} size={20} className="mt-1 flex-none" />
          <span className="flex flex-col gap-1 leading-snug">
            <span>
              Según ARCA facturaste <strong className="tabular-nums">{pesos(actual.total)}</strong>
              {actual.cargadaEn ? `, al ${fecha(actual.cargadaEn.slice(0, 10))}` : ''}. Ya lo sumamos a tu tope.
            </span>
            {viejo && <span>Lo cargaste hace {dias} días. Si facturaste en la web de ARCA desde entonces, actualizalo.</span>}
          </span>
        </span>
        <button
          type="button"
          onClick={() => {
            setValor('');
            setEditando(true);
          }}
          className={`${pildora} ${viejo ? 'border-primario bg-primario text-white' : 'border-exito-texto/30 bg-white text-exito-texto'}`}
        >
          <Icon name="editar" size={18} />
          Actualizar
        </button>
      </div>
    );
  }

  const opcion = (activa: boolean) => `${pildora} ${activa ? 'border-primario bg-primario-suave text-primario-oscuro' : 'border-borde bg-white text-texto hover:border-primario'}`;

  return (
    <div className="flex flex-col gap-4">
      {preguntar && (
        <div className="flex flex-col gap-3">
          <strong className="text-[18px]">¿Ya facturaste antes de usar Facti?</strong>
          <div className="flex flex-wrap gap-3">
            <button type="button" onClick={() => setRespuesta('no')} aria-pressed={respuesta === 'no'} className={opcion(respuesta === 'no')}>
              No, recién empiezo
            </button>
            <button type="button" onClick={() => setRespuesta('si')} aria-pressed={respuesta === 'si'} className={opcion(respuesta === 'si')}>
              Sí, ya facturé
            </button>
          </div>
        </div>
      )}

      {respuesta === 'no' && <p className="aparece text-texto-suave">Perfecto: todo lo que factures con Facti se suma solo a tu tope.</p>}
      {respuesta === 'despues' && (
        <p className="aparece text-texto-suave">Dale. Lo cargás cuando quieras desde Monotributo; hasta entonces tu tope cuenta solo lo que factures con Facti.</p>
      )}

      {respuesta === 'si' && (
        <div className="aparece flex flex-col gap-4">
          <div className="grid grid-cols-1 gap-4 min-[620px]:grid-cols-[minmax(0,1fr)_auto] min-[620px]:items-center">
            <p className="text-texto-suave">
              Copiá el número tal cual figura en ARCA, en <b className="text-texto">Monotributo</b>, donde dice <b className="text-texto">Comprobantes emitidos</b>. Si ya facturaste con Facti, no lo restes: lo descontamos solos.
            </p>
            <DondeEsta />
          </div>
          <div className="flex flex-wrap items-end gap-3">
            <label className="flex min-w-0 flex-[1_1_240px] flex-col gap-2 font-semibold">
              Total facturado (en pesos)
              <input
                type="text"
                inputMode="decimal"
                value={valor}
                onChange={(e) => setValor(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') void guardar();
                }}
                className={inputCls}
                placeholder="1.234.567,00"
              />
            </label>
            <button
              type="button"
              onClick={() => void guardar()}
              disabled={guardando || !valor.trim()}
              className="btn-lift inline-flex h-12 items-center justify-center gap-2 whitespace-nowrap rounded-full bg-primario px-6 font-bold text-white shadow-boton disabled:opacity-60"
            >
              {guardando ? 'Guardando…' : 'Guardar'}
            </button>
          </div>
          {error && (
            <p role="alert" className="flex items-start gap-2 rounded-[14px] bg-error-suave px-4 py-3 text-error">
              <Icon name="alerta" size={20} className="mt-0.5 flex-none" />
              {error}
            </p>
          )}
          <div className="flex flex-wrap gap-x-5 gap-y-2">
            <button type="button" onClick={() => setConArchivo((v) => !v)} className="text-left font-semibold text-primario-oscuro underline-offset-2 hover:underline">
              {conArchivo ? 'Mejor escribo el total' : '¿Querés el detalle exacto? Subí el archivo de Mis Comprobantes'}
            </button>
            {preguntar && (
              <button type="button" onClick={() => setRespuesta('despues')} className="font-semibold text-texto-suave underline-offset-2 hover:underline">
                Lo hago después
              </button>
            )}
            {actual && (
              <button type="button" onClick={() => setEditando(false)} className="font-semibold text-texto-suave underline-offset-2 hover:underline">
                Cancelar
              </button>
            )}
          </div>
          {conArchivo && (
            <div className="aparece flex flex-col gap-3">
              <p className="text-texto-suave">
                En ARCA abrí <b>Mis Comprobantes</b> › <b>Emitidos</b>, elegí los últimos 12 meses, tocá <b>CSV</b> o <b>Excel</b> y subilo acá. Reemplaza al total escrito.
              </p>
              <SubirMisComprobantes onImportado={onGuardado} />
            </div>
          )}
        </div>
      )}
    </div>
  );
}
