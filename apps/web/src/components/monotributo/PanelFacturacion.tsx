'use client';

import { useEffect, useId, useState } from 'react';
import { Bar, BarChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { Icon } from '@/components/Icon';
import { pesos } from '@/lib/formato';

const MESES = ['ene', 'feb', 'mar', 'abr', 'may', 'jun', 'jul', 'ago', 'sep', 'oct', 'nov', 'dic'];
const C_FACTI = '#3B3FD8';
const C_ANTES = '#C9CBFA';

type Mes = { mes: string; facturado: number; externo?: number };
type Dato = { mes: string; corto: string; nombre: string; facti: number; antes: number; total: number };

/** "$1,5 M" / "$500 mil": corto y en castellano, para el eje. */
function corto(n: number): string {
  if (n >= 1_000_000) return `$${(n / 1_000_000).toLocaleString('es-AR', { maximumFractionDigits: 1 })} M`;
  if (n >= 1_000) return `$${Math.round(n / 1_000)} mil`;
  return `$${n}`;
}

/** Marcas del eje parejas y redondas (0, 500 mil, 1 M, 1,5 M…). */
function marcas(max: number): number[] {
  if (max <= 0) return [0, 1];
  const bruto = max / 4;
  const p = 10 ** Math.floor(Math.log10(bruto));
  const f = bruto / p;
  const paso = (f <= 1 ? 1 : f <= 2 ? 2 : f <= 2.5 ? 2.5 : f <= 5 ? 5 : 10) * p;
  const out = [0];
  while (out[out.length - 1]! < max) out.push(out[out.length - 1]! + paso);
  return out;
}

/** Barra de un mes: lo de Facti abajo (índigo) y lo de antes de Facti arriba (lila), con puntas redondeadas. */
function BarraMes(props: { x?: number; y?: number; width?: number; height?: number; payload?: Dato; idClip: string }) {
  const { x = 0, y = 0, width = 0, height = 0, payload, idClip } = props;
  if (!payload || height <= 0) return null;
  const hFacti = payload.total > 0 ? (height * payload.facti) / payload.total : 0;
  const id = `${idClip}-${payload.mes}`;
  return (
    <g>
      <clipPath id={id}>
        <rect x={x} y={y} width={width} height={height} rx={Math.min(8, width / 2)} />
      </clipPath>
      <g clipPath={`url(#${id})`}>
        <rect x={x} y={y} width={width} height={height} fill={C_ANTES} />
        {hFacti > 0 && <rect x={x} y={y + height - hFacti} width={width} height={hFacti} fill={C_FACTI} />}
      </g>
    </g>
  );
}

function Globo({ active, payload }: { active?: boolean; payload?: { payload: Dato }[] }) {
  if (!active || !payload?.length) return null;
  const p = payload[0]!.payload;
  return (
    <div className="flex flex-col gap-1 rounded-[14px] bg-texto px-4 py-3 text-white shadow-tarjeta-lg">
      <span className="capitalize text-[#C9CCE8]">{p.nombre}</span>
      <strong className="text-[18px] tabular-nums">{pesos(p.total)}</strong>
      {p.antes > 0 && (
        <span className="flex flex-col text-[#C9CCE8]">
          <span>Con Facti: {pesos(p.facti)}</span>
          <span>Antes de Facti: {pesos(p.antes)}</span>
        </span>
      )}
    </div>
  );
}

const MESES_LARGOS = ['enero', 'febrero', 'marzo', 'abril', 'mayo', 'junio', 'julio', 'agosto', 'septiembre', 'octubre', 'noviembre', 'diciembre'];

/** "2027-03" → "marzo de 2027". */
function mesLargo(aaaamm: string): string {
  const [a, m] = aaaamm.split('-');
  return `${MESES_LARGOS[Number(m) - 1] ?? m} de ${a}`;
}

function Punto({ color }: { color: string }) {
  return <span className="h-3 w-3 flex-none rounded-full" style={{ background: color }} />;
}

/**
 * Tu facturación de los últimos 12 meses contra el tope de tu categoría, en una sola tarjeta:
 * el total, cuánto usaste del tope y el detalle mes a mes (con Facti y lo de antes de Facti).
 */
export function PanelFacturacion({
  porMes,
  total,
  tope,
  letra,
  corresponde,
  desde,
  hasta,
  vigenteDesde,
  accion,
  dolar,
  proyeccion,
}: {
  porMes: Mes[];
  total: number;
  tope?: number;
  letra?: string;
  corresponde?: string | null;
  desde: string;
  hasta: string;
  vigenteDesde?: string;
  accion?: React.ReactNode;
  /** Dólar oficial (BCRA), para mostrar el margen en dólares. */
  dolar?: { valor: number; fecha: string } | null;
  /** A tu ritmo: en qué mes pasarías el tope de la categoría (mes null = no en un año). */
  proyeccion?: { letra: string; mes: string | null; promedio: number } | null;
}) {
  const idClip = useId().replace(/:/g, '');
  const datos: Dato[] = porMes.map((m) => {
    const [a, mm] = m.mes.split('-');
    const i = Number(mm) - 1;
    const antes = Math.max(0, m.externo ?? 0);
    const facti = Math.max(0, m.facturado - (m.externo ?? 0));
    return { mes: m.mes, corto: MESES[i]!, nombre: `${MESES[i]} ${a}`, facti, antes, total: facti + antes };
  });
  const totalFacti = datos.reduce((s, d) => s + d.facti, 0);
  const totalAntes = datos.reduce((s, d) => s + d.antes, 0);
  const ejes = marcas(Math.max(...datos.map((d) => d.total), 0));

  const pct = tope ? (total / tope) * 100 : 0;
  const pasado = tope !== undefined && total > tope;
  const cerca = !pasado && pct >= 80;
  const colorBarra = pasado ? 'bg-[#E5484D]' : cerca ? 'bg-[#E0A100]' : 'bg-primario';
  const [ancho, setAncho] = useState(0);
  useEffect(() => {
    const id = setTimeout(() => setAncho(Math.min(100, pct)), 80);
    return () => clearTimeout(id);
  }, [pct]);

  // En el celular el eje de montos se esconde: el detalle de cada mes está al tocar la barra.
  const [angosto, setAngosto] = useState(false);
  useEffect(() => {
    const mq = window.matchMedia('(max-width: 639px)');
    const ver = () => setAngosto(mq.matches);
    ver();
    mq.addEventListener('change', ver);
    return () => mq.removeEventListener('change', ver);
  }, []);

  const fechaAR = (iso: string) => iso.split('-').reverse().join('/');

  return (
    <section className="flex flex-col gap-6 rounded-tarjeta bg-superficie p-5 shadow-tarjeta sm:p-7">
      {/* Total y tope */}
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex min-w-0 flex-col gap-2">
          <h2 className="text-[20px] font-bold">
            <span className="sm:hidden">Últimos 12 meses</span>
            <span className="hidden sm:inline">Tu facturación de los últimos 12 meses</span>
          </h2>
          <span className="font-display text-[40px] font-bold leading-tight tabular-nums">{pesos(total)}</span>
          {tope !== undefined && letra && (
            <span className="text-texto-suave">
              de <b className="tabular-nums text-texto">{pesos(tope)}</b>, el tope de la categoría {letra}
            </span>
          )}
        </div>
        {accion}
      </div>

      {tope === undefined ? (
        <p className="rounded-[14px] bg-fondo px-4 py-3 text-texto-suave">Cargá tu categoría para ver cuánto te falta para el tope.</p>
      ) : (
        <div className="flex flex-col gap-2.5">
          <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
            <span className="font-semibold tabular-nums">Usaste el {Math.round(pct)}% del tope</span>
            <span className={`font-semibold tabular-nums ${pasado ? 'text-error' : cerca ? 'text-aviso-texto' : 'text-exito-texto'}`}>
              {pasado ? `Te pasaste por ${pesos(total - tope)}` : `Te quedan ${pesos(tope - total)}`}
            </span>
          </div>
          <div className="h-3 overflow-hidden rounded-full bg-[#ECEFF5]" role="meter" aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(pct)} aria-label="Cuánto usaste del tope">
            <div className={`h-full rounded-full ${colorBarra}`} style={{ width: `${ancho}%`, transition: 'width 0.8s cubic-bezier(0.23,1,0.32,1)' }} />
          </div>
          {(pasado || (corresponde && corresponde !== letra)) && (
            <p className="flex items-start gap-2 text-texto-suave">
              <Icon name="alerta" size={18} className="mt-1 flex-none" />
              {pasado
                ? corresponde
                  ? `Por ingresos te corresponde la categoría ${corresponde}.`
                  : 'Pasaste el tope de la categoría K: consultá con un contador, podrías quedar fuera del monotributo.'
                : `Por ingresos, hoy entrarías en la ${corresponde}.`}
            </p>
          )}
          {!pasado && dolar && dolar.valor > 0 && (
            <p className="flex items-start gap-2 text-texto-suave">
              <Icon name="info" size={18} className="mt-1 flex-none" />
              <span>
                En dólares te quedan unos <b className="tabular-nums text-texto">USD {Math.floor((tope - total) / dolar.valor).toLocaleString('es-AR')}</b>{' '}
                al oficial de hoy ({pesos(dolar.valor)}).
              </span>
            </p>
          )}
          {proyeccion && proyeccion.promedio > 0 && (
            <p className="flex items-start gap-2 text-texto-suave">
              <Icon name="calendario" size={18} className="mt-1 flex-none" />
              <span>
                {proyeccion.mes ? (
                  <>
                    A tu ritmo ({pesos(proyeccion.promedio)} por mes), en <b className="text-texto">{mesLargo(proyeccion.mes)}</b> pasarías el tope de la {proyeccion.letra}.
                  </>
                ) : (
                  <>A tu ritmo ({pesos(proyeccion.promedio)} por mes), no pasarías el tope de la {proyeccion.letra} en los próximos 12 meses.</>
                )}
              </span>
            </p>
          )}
        </div>
      )}

      {/* Mes a mes */}
      <div className="flex flex-col gap-4 border-t border-[#EDF0F6] pt-5">
        <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-2">
          <strong>Mes a mes</strong>
          <div className="flex flex-wrap gap-x-5 gap-y-1 text-texto-suave">
            <span className="flex items-center gap-2">
              <Punto color={C_FACTI} />
              Con Facti <b className="tabular-nums text-texto">{pesos(totalFacti)}</b>
            </span>
            {totalAntes > 0 && (
              <span className="flex items-center gap-2">
                <Punto color={C_ANTES} />
                Antes de Facti <b className="tabular-nums text-texto">{pesos(totalAntes)}</b>
              </span>
            )}
          </div>
        </div>
        <div className="h-[220px] w-full" role="img" aria-label={`Gráfico de barras: facturación mensual de ${datos[0]?.nombre ?? ''} a ${datos.at(-1)?.nombre ?? ''}`}>
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={datos} margin={{ top: 8, right: 0, bottom: 0, left: 0 }} barCategoryGap="24%">
              <XAxis dataKey="corto" axisLine={false} tickLine={false} interval={angosto ? 2 : 0} tick={{ fill: '#8A90AD', fontSize: 16 }} />
              <YAxis
                hide={angosto}
                domain={[0, ejes[ejes.length - 1]!]}
                ticks={ejes}
                axisLine={false}
                tickLine={false}
                width={76}
                tick={{ fill: '#8A90AD', fontSize: 16 }}
                tickFormatter={corto}
              />
              <Tooltip content={<Globo />} cursor={{ fill: 'rgba(59,63,216,0.06)', radius: 10 }} />
              <Bar dataKey="total" shape={(p: object) => <BarraMes {...p} idClip={idClip} />} animationDuration={700} animationEasing="ease-out" />
            </BarChart>
          </ResponsiveContainer>
        </div>
        {totalAntes > 0 && <p className="text-texto-tenue">Lo de antes de Facti está repartido parejo entre los meses: ARCA da solo el total.</p>}
      </div>

      <p className="text-texto-tenue">
        Período {fechaAR(desde)} al {fechaAR(hasta)}
        {vigenteDesde && ` · Topes de ARCA vigentes desde el ${fechaAR(vigenteDesde)}`}
      </p>
    </section>
  );
}
