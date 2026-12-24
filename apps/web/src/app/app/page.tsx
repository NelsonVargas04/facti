'use client';

import { useSesion } from '@/lib/sesion';
import Link from 'next/link';
import { Numero } from '@/components/Animado';
import { AvisoApi } from '@/components/AvisoApi';
import { Facti } from '@/components/Facti';
import { GraficoFacturacion } from '@/components/GraficoFacturacion';
import { Icon } from '@/components/Icon';
import { TablaFacturas, TablaSkeleton } from '@/components/TablaFacturas';
import { UsoPlan } from '@/components/UsoPlan';
import { listarRecurrentes, pedir, verCalendario, verCuenta, verResumen, verTopes } from '@/lib/api';
import { AlertasTopes } from '@/components/monotributo/AlertasTopes';
import { nombreMes, nombrePila, pesos } from '@/lib/formato';
import { useApi } from '@/lib/useApi';


const ESTADOS_ARCA = {
  cargando: { tono: 'bg-fondo text-texto-tenue', punto: 'bg-[#C5CCDC]', texto: 'Consultando…' },
  ok: { tono: 'bg-exito-suave text-exito-texto', punto: 'bg-exito', texto: 'Funcionando normal' },
  sin_conectar: { tono: 'bg-aviso-suave text-aviso-texto', punto: 'bg-[#E0A100]', texto: 'Falta conectar tu CUIT' },
  caido: { tono: 'bg-error-suave text-error', punto: 'bg-[#E5484D]', texto: 'ARCA no responde ahora' },
} as const;

function EstadoArca({ estado }: { estado: keyof typeof ESTADOS_ARCA }) {
  const e = ESTADOS_ARCA[estado];
  return (
    <div className="flex flex-col gap-4 rounded-tarjeta bg-superficie p-5 shadow-tarjeta">
      <div className="flex items-center gap-3">
        <span className={`flex h-11 w-11 flex-none items-center justify-center rounded-[14px] ${e.tono}`}>
          <Icon name="arca" size={22} />
        </span>
        <div className="flex min-w-0 flex-col gap-0.5">
          <h2 className="text-[18px] font-bold leading-tight">Conexión con ARCA</h2>
          <span className="flex items-center gap-1.5 whitespace-nowrap text-base text-texto-suave">
            <span className={`h-2 w-2 flex-none rounded-full ${e.punto}`} />
            {e.texto}
          </span>
        </div>
      </div>
      {estado === 'sin_conectar' && (
        <Link href="/onboarding/arca" className="btn-lift inline-flex h-11 items-center justify-center gap-2 rounded-full bg-primario px-5 text-base font-bold text-white shadow-boton">
          Conectar con ARCA
        </Link>
      )}
    </div>
  );
}

const plural = (n: number, uno: string, varios: string) => `${n} ${n === 1 ? uno : varios}`;

export default function Inicio() {
  const resumen = useApi(() => verResumen(), []);
  const cuenta = useApi(verCuenta, []);
  const topes = useApi(verTopes, []);
  const recurrentes = useApi(listarRecurrentes, []);
  const paraEmitir = recurrentes.dato?.recurrentes.filter((r) => r.pendiente && !r.automatica) ?? [];
  // El próximo vencimiento, solo si es en la semana (la factura mensual ya tiene su propio aviso).
  const calendario = useApi(() => verCalendario(7), []);
  const proximo = calendario.dato?.eventos.find((e) => e.tipo !== 'factura_mensual' && e.tipo !== 'nueva_escala');
  const arca = useApi(() => pedir<{ servidores: { app: string; db: string; auth: string } }>('/arca/estado'), []);

  const r = resumen.dato;
  const mes = r ? nombreMes(r.mes) : '';
  const nombre = cuenta.dato?.cuenta.nombre;
  // El nombre de pila sale de Google (given_name / full_name): el del padrón es "APELLIDOS NOMBRES" y
  // con dos apellidos o dos nombres no se sabe cuál es cuál ("VARGAS PLANAS NELSON EDUARDO").
  const sesion = useSesion();
  const meta = sesion.estado === 'con_sesion' ? (sesion.sesion.user.user_metadata as Record<string, unknown> | undefined) : undefined;
  const deGoogle = String(meta?.given_name ?? meta?.full_name ?? meta?.name ?? '').trim().split(/\s+/)[0] ?? '';
  const pila = deGoogle ? deGoogle.charAt(0).toUpperCase() + deGoogle.slice(1).toLowerCase() : nombre ? nombrePila(nombre) : '';
  const pendientes = r?.porCobrar.facturas ?? 0;
  const arcaOk = arca.estado === 'ok' && arca.dato.servidores.app === 'OK';

  const stats = r
    ? [
        { label: `Facturado en ${mes}`, valor: r.delMes.facturado, nota: plural(r.delMes.emitidos, 'comprobante emitido', 'comprobantes emitidos'), href: '/app/facturas' },
        { label: 'Por cobrar', valor: r.porCobrar.total, nota: plural(r.porCobrar.facturas, 'factura pendiente', 'facturas pendientes'), href: '/app/cobros' },
        { label: `Cobrado en ${mes}`, valor: r.delMes.cobrado, nota: plural(r.delMes.cobradas, 'factura cobrada', 'facturas cobradas'), href: '/app/cobros' },
        { label: 'Últimos 12 meses', valor: r.ultimos12Meses.facturado, nota: 'Para tu categoría', href: '/app/monotributo/pagos' },
      ]
    : [];

  return (
    <>
      {/* Encabezado */}
      <div className="aparece flex flex-wrap items-center justify-between gap-5">
        <div>
          <h1 className="text-[28px] font-bold leading-tight sm:text-[34px]">{pila ? `Hola, ${pila}` : 'Hola'}</h1>
          <p className="text-texto-suave">{r ? `Este es el resumen de ${mes}.` : 'Tu resumen del mes.'}</p>
        </div>
        {r && (
          <div className="entra flex w-full items-center gap-1 sm:w-auto">
            <div className="f-pop flex-1 rounded-[20px] bg-white px-4 py-3 text-base font-semibold shadow-[0_8px_20px_rgba(21,25,58,0.08)] sm:max-w-[380px] sm:flex-none sm:rounded-[20px_20px_6px_20px]">
              {r.delMes.emitidos === 0 && pendientes === 0 ? (
                <>Todavía no emitiste facturas este mes. <Link href="/app/facturas/nueva" className="whitespace-nowrap text-primario-oscuro underline">¿Hacemos la primera?</Link></>
              ) : pendientes > 0 ? (
                <>Tenés <strong>{plural(pendientes, 'factura por cobrar', 'facturas por cobrar')}</strong>. <Link href="/app/cobros" className="whitespace-nowrap text-primario-oscuro underline">Ver cobros</Link></>
              ) : (
                <>¡Tenés todo cobrado! Buen trabajo.</>
              )}
            </div>
            <span className="hidden sm:block">
              <Facti pose="alerta" size={110} animated={false} />
            </span>
          </div>
        )}
      </div>

      {resumen.estado === 'error' && !r && <AvisoApi error={resumen.error} onReintentar={resumen.recargar} />}

      {/* Avisos de topes del monotributo: solo los importantes (no "podrías bajar"). */}
      {paraEmitir.length > 0 && (
        <div role="status" className="aparece flex flex-wrap items-center gap-x-4 gap-y-3 rounded-tarjeta bg-superficie p-5 shadow-tarjeta ring-2 ring-acento sm:p-6">
          <span className="flex h-12 w-12 flex-none items-center justify-center rounded-[14px] bg-aviso-suave text-aviso-texto">
            <Icon name="calendario" size={24} />
          </span>
          <div className="flex min-w-0 flex-[1_1_260px] flex-col">
            <strong className="text-[18px]">
              {paraEmitir.length === 1 ? `Hoy toca facturarle a ${paraEmitir[0]!.cliente}` : `Hoy tocan ${paraEmitir.length} facturas de todos los meses`}
            </strong>
            <span className="text-texto-suave">Ya está todo cargado: revisala y emitila con un toque.</span>
          </div>
          <Link
            href={paraEmitir.length === 1 ? `/app/facturas/nueva?recurrente=${paraEmitir[0]!.id}` : '/app/facturas/recurrentes'}
            className="btn-lift inline-flex h-11 items-center rounded-full bg-primario px-5 font-bold text-white shadow-boton"
          >
            {paraEmitir.length === 1 ? 'Revisar y emitir' : 'Verlas'}
          </Link>
        </div>
      )}
      {proximo && (
        <Link
          href="/app/calendario"
          className="aparece group flex flex-wrap items-center gap-x-4 gap-y-2 rounded-tarjeta bg-superficie px-5 py-4 shadow-tarjeta transition-colors hover:bg-fondo sm:px-6"
        >
          <span className="flex h-11 w-11 flex-none items-center justify-center rounded-[14px] bg-primario-suave text-primario-oscuro">
            <Icon name="calendario" size={22} />
          </span>
          <span className="flex min-w-0 flex-[1_1_240px] flex-col">
            <strong>{proximo.titulo}</strong>
            <span className="text-texto-suave">
              {proximo.fecha.split('-').reverse().join('/')} · Ver el calendario
            </span>
          </span>
          <Icon name="chevron-derecha" size={20} className="text-texto-tenue transition-transform group-hover:translate-x-0.5" />
        </Link>
      )}
      {cuenta.dato?.cuenta.condicion === 'monotributo' && <AlertasTopes alertas={topes.dato?.analisis.alertas?.filter((a) => a.nivel !== 'info')} />}

      {/* Stat cards */}
      {(r || resumen.estado === 'cargando') && (
        <div className={`grid grid-cols-2 gap-3 sm:gap-5 xl:grid-cols-4 ${r ? 'cascada' : ''}`}>
          {r
            ? stats.map((s) => (
                // Cada tarjeta lleva a su pantalla: reemplaza la fila de botones "Ver cobros / Ver clientes".
                <Link
                  key={s.label}
                  href={s.href}
                  className="card-hover group row-span-3 grid grid-rows-subgrid content-start gap-y-2 rounded-tarjeta bg-superficie px-4 py-4 shadow-tarjeta sm:px-6 sm:py-[22px] outline-none focus-visible:ring-2 focus-visible:ring-primario"
                >
                  <span className="flex items-start justify-between gap-2 text-base font-semibold text-texto-tenue">
                    <span className="min-w-0">{s.label}</span>
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" className="mt-1 flex-none opacity-0 transition-[opacity,transform] duration-150 group-hover:translate-x-0.5 group-hover:opacity-100">
                      <path d="M9 6l6 6-6 6" />
                    </svg>
                  </span>
                  <span className="self-end whitespace-nowrap font-display text-[22px] font-semibold leading-tight tabular-nums sm:text-[32px]"><Numero valor={s.valor} formato={pesos} /></span>
                  <span className="text-base text-texto-suave">{s.nota}</span>
                </Link>
              ))
            : [0, 1, 2, 3].map((i) => <div key={i} className="skeleton row-span-3 h-[122px] rounded-tarjeta" />)}
        </div>
      )}

      {r && (
        <div style={{ animationDelay: '75ms' }} className="aparece">
          <GraficoFacturacion porMes={r.ultimos12Meses.porMes} total={r.ultimos12Meses.facturado} categoria={cuenta.dato?.cuenta.categoria} />
        </div>
      )}

      {/* Tabla + aside */}
      <div style={{ animationDelay: '90ms' }} className="aparece flex flex-wrap items-start gap-5">
        <section className="min-w-0 flex-[999_1_560px] rounded-tarjeta bg-superficie p-6 shadow-tarjeta">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
            <h2 className="text-[20px] font-bold">Últimas facturas</h2>
            <Link href="/app/facturas" className="font-bold text-primario-oscuro">Ver todas</Link>
          </div>
          {!r ? (
            resumen.estado === 'error' ? (
              <p className="py-8 text-center text-texto-suave">No pudimos cargar tus facturas.</p>
            ) : (
              <TablaSkeleton filas={4} />
            )
          ) : r.ultimas.length > 0 ? (
            <TablaFacturas compacta rows={r.ultimas} />
          ) : (
            <div className="entra flex flex-col items-center gap-3 py-10 text-center">
              <Facti pose="factura" size={120} animated={false} />
              <p className="max-w-[340px] text-texto-suave">Cuando emitas tu primera factura, la vas a ver acá.</p>
              <Link href="/app/facturas/nueva" className="inline-flex items-center justify-center btn-lift rounded-full bg-primario px-6 h-12 font-bold text-white shadow-boton">Emitir factura</Link>
            </div>
          )}
        </section>

        <aside className="flex min-w-0 flex-1 basis-[280px] flex-col gap-5">
          {r ? (
            <div className="entra" style={{ '--i': 2 } as React.CSSProperties}>
              <UsoPlan plan={r.plan} />
            </div>
          ) : (
            <div className="skeleton h-[230px] rounded-tarjeta" />
          )}
          <EstadoArca estado={arca.estado === 'cargando' ? 'cargando' : arcaOk ? 'ok' : arca.estado === 'error' && arca.error.codigo === 'configuracion' ? 'sin_conectar' : 'caido'} />
        </aside>
      </div>
    </>
  );
}
