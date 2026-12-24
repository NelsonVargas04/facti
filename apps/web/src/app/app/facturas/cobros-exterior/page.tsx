'use client';

import { useEffect, useMemo, useRef, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { BackLink } from '@/components/BackLink';
import { Facti } from '@/components/Facti';
import { Icon } from '@/components/Icon';
import { listarComprobantes, verCuenta, type Comprobante } from '@/lib/api';
import {
  cobrosFacturados,
  descripcionSugerida,
  facturaDelCobro,
  guardarFacturaDesdeCobro,
  leerCobros,
  MONEDAS_FACTURABLES,
  type CobroExterior,
  type LecturaCobros,
} from '@/lib/cobrosExterior';
import { fecha as fechaTexto } from '@/lib/formato';
import { useApi } from '@/lib/useApi';

const CLAVE_SERVICIO = 'facti-servicio-exterior';

const COMO_BAJARLO = [
  { origen: 'Wise', pasos: 'Cuenta en USD → Estados de cuenta → CSV.' },
  { origen: 'Payoneer', pasos: 'Actividad → Transacciones → Descargar (CSV).' },
  { origen: 'Deel', pasos: 'Pagos o Transacciones → Exportar CSV.' },
];

const montoMoneda = (n: number, m: string) => `${m} ${n.toLocaleString('es-AR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
const normNombre = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().replace(/[^a-z0-9]/g, '');

/**
 * Facturar los cobros del exterior: subís el resumen de Payoneer, Wise o Deel y cada cobro queda a un toque
 * de su Factura E (cliente, moneda, monto y descripción cargados). El archivo se lee en el navegador.
 */
export default function CobrosExteriorPage() {
  const router = useRouter();
  const cuenta = useApi(verCuenta, []);
  const cuentaId = cuenta.dato?.cuenta.id;
  const facturas = useApi(() => listarComprobantes({ limite: 200 }), []);
  const facturasE = useMemo(() => (facturas.dato?.comprobantes ?? []).filter((c) => c.sigla === 'E'), [facturas.dato]);

  const [lectura, setLectura] = useState<LecturaCobros | null>(null);
  const [archivo, setArchivo] = useState('');
  const [error, setError] = useState('');
  const [arrastrando, setArrastrando] = useState(false);
  const [servicio, setServicio] = useState('Servicios profesionales');
  const [yaFacturados, setYaFacturados] = useState<Record<string, number>>({});
  const input = useRef<HTMLInputElement>(null);

  useEffect(() => {
    const s = localStorage.getItem(CLAVE_SERVICIO);
    if (s) setServicio(s);
  }, []);
  useEffect(() => {
    if (cuentaId) setYaFacturados(cobrosFacturados(cuentaId));
  }, [cuentaId]);

  async function leer(f?: File) {
    if (!f) return;
    setError('');
    setLectura(null);
    if (f.size > 5 * 1024 * 1024) {
      setError('El archivo pesa más de 5 MB. Bajá menos meses por vez.');
      return;
    }
    if (!/\.(csv|txt)$/i.test(f.name)) {
      setError('Por ahora leemos el resumen en CSV. Bajalo en ese formato desde tu cuenta.');
      return;
    }
    try {
      const l = leerCobros(await f.text());
      setLectura(l);
      setArchivo(f.name);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No pudimos leer el archivo.');
    } finally {
      if (input.current) input.current.value = '';
    }
  }

  /** Cliente del exterior ya facturado con ese nombre: trae país e ID impositivo. */
  function clienteConocido(pagador: string): Comprobante | undefined {
    const n = normNombre(pagador);
    if (!n) return undefined;
    return facturasE.find((f) => normNombre(f.receptor.nombre) === n);
  }

  function facturar(c: CobroExterior) {
    const conocido = clienteConocido(c.pagador);
    const desc = servicio.trim() || 'Servicios profesionales';
    localStorage.setItem(CLAVE_SERVICIO, desc);
    guardarFacturaDesdeCobro({
      cobroId: c.id,
      pagador: conocido?.receptor.nombre ?? c.pagador,
      pais: conocido?.receptor.paisNombre || undefined,
      idImpositivo: conocido?.receptor.docNro || undefined,
      email: conocido?.receptor.email || undefined,
      moneda: c.moneda,
      monto: c.monto,
      descripcion: descripcionSugerida(c, desc),
      origen: c.origen,
      fecha: c.fecha,
    });
    router.push('/app/facturas/nueva?cobro=1');
  }

  const filas = (lectura?.cobros ?? []).map((c) => {
    const porFacti = yaFacturados[c.id];
    const parecida = porFacti ? undefined : facturaDelCobro(c, facturasE);
    return { c, facturaId: porFacti ?? parecida?.id, facturable: MONEDAS_FACTURABLES.includes(c.moneda) };
  });
  const pendientes = filas.filter((f) => !f.facturaId && f.facturable).length;

  return (
    <>
      <div className="aparece">
        <BackLink href="/app/facturas">Volver a facturas</BackLink>
        <h1 className="mt-1 text-[28px] font-bold leading-tight sm:text-[34px]">Facturá tus cobros del exterior</h1>
        <p className="max-w-[640px] text-texto-suave">
          Subí el resumen de Payoneer, Wise o Deel y te armo la Factura E de cada cobro, lista para revisar y emitir.
        </p>
      </div>

      <section className="flex flex-col gap-5 rounded-tarjeta bg-superficie p-5 shadow-tarjeta sm:p-7">
        <label
          onDragOver={(e) => {
            e.preventDefault();
            setArrastrando(true);
          }}
          onDragLeave={() => setArrastrando(false)}
          onDrop={(e) => {
            e.preventDefault();
            setArrastrando(false);
            void leer(e.dataTransfer.files[0]);
          }}
          className={`flex cursor-pointer flex-col items-center gap-3 rounded-[18px] border-2 border-dashed px-5 py-8 text-center transition-colors ${
            arrastrando ? 'border-primario bg-primario-suave' : 'border-borde hover:border-primario hover:bg-fondo'
          }`}
        >
          <input ref={input} type="file" accept=".csv,.txt,text/csv" className="sr-only" onChange={(e) => void leer(e.target.files?.[0])} />
          <span className="inline-flex h-12 items-center gap-2 rounded-full bg-primario px-6 font-bold text-white shadow-boton">
            <Icon name="descargar" size={18} className="rotate-180" />
            {lectura ? 'Subir otro resumen' : 'Subir resumen'}
          </span>
          <span className="text-texto-tenue">o arrastralo hasta acá · CSV</span>
          <span className="flex items-center gap-2 text-texto-suave">
            <Icon name="check-circulo" size={18} className="flex-none text-exito" />
            Se lee en tu compu: el archivo no se sube a Facti.
          </span>
        </label>

        {error && (
          <p role="alert" className="aviso-entra flex items-start gap-2 rounded-[14px] bg-error-suave px-4 py-3 text-error">
            <Icon name="alerta" size={20} className="mt-0.5 flex-none" />
            {error}
          </p>
        )}

        {!lectura && (
          <div className="flex flex-col gap-3 border-t border-[#EDF0F6] pt-5">
            <strong>Cómo bajar el resumen</strong>
            <ul className="flex flex-col gap-2 text-texto-suave">
              {COMO_BAJARLO.map((p) => (
                <li key={p.origen} className="flex flex-wrap gap-x-2">
                  <b className="text-texto">{p.origen}:</b>
                  {p.pasos}
                </li>
              ))}
            </ul>
          </div>
        )}
      </section>

      {lectura && (
        <section className="aparece flex flex-col gap-5 rounded-tarjeta bg-superficie p-5 shadow-tarjeta sm:p-7">
          <div className="flex flex-wrap items-end justify-between gap-4">
            <div className="flex min-w-0 flex-col gap-1">
              <h2 className="text-[20px] font-bold">
                {lectura.cobros.length === 0
                  ? 'No encontramos cobros'
                  : `${lectura.cobros.length === 1 ? '1 cobro' : `${lectura.cobros.length} cobros`}${lectura.origen !== 'Otro' ? ` en tu resumen de ${lectura.origen}` : ''}`}
              </h2>
              <span className="text-texto-suave">
                {lectura.cobros.length === 0
                  ? `Revisá que el archivo ${archivo} tenga los movimientos que entraron.`
                  : pendientes === 0
                    ? 'Ya están todos facturados.'
                    : `${pendientes === 1 ? 'Falta facturar 1' : `Faltan facturar ${pendientes}`}.`}
                {lectura.descartados > 0 && ` Dejamos afuera ${lectura.descartados === 1 ? '1 movimiento que no es un cobro' : `${lectura.descartados} movimientos que no son cobros`} (pagos, retiros o conversiones).`}
              </span>
            </div>
            <label className="flex w-full flex-col gap-1.5 font-semibold sm:w-[300px]">
              Qué servicio prestás
              <input
                type="text"
                value={servicio}
                onChange={(e) => setServicio(e.target.value)}
                className="h-12 rounded-[14px] border-[1.5px] border-borde bg-white px-4 font-normal outline-none focus:border-primario"
                placeholder="Desarrollo de software"
              />
            </label>
          </div>

          {filas.length > 0 && (
            <ul className="flex flex-col divide-y divide-[#EDF0F6] border-t border-[#EDF0F6]">
              {filas.map(({ c, facturaId, facturable }) => (
                <li key={c.id} className="flex flex-wrap items-center gap-x-5 gap-y-3 py-4">
                  <div className="flex min-w-0 flex-[1_1_260px] flex-col">
                    <strong className="truncate">{c.pagador || 'Pagador sin nombre'}</strong>
                    <span className="truncate text-texto-suave">
                      {fechaTexto(c.fecha)} · {descripcionSugerida(c, servicio.trim() || 'Servicios profesionales')}
                    </span>
                  </div>
                  <span className="font-display text-[20px] font-semibold tabular-nums">{montoMoneda(c.monto, c.moneda)}</span>
                  <div className="flex w-full justify-end sm:w-[190px]">
                    {facturaId ? (
                      <Link href={`/app/facturas/${facturaId}`} className="inline-flex h-11 items-center gap-2 rounded-full bg-exito-suave px-5 font-bold text-exito-texto">
                        <Icon name="check-circulo" size={18} />
                        Ya facturado
                      </Link>
                    ) : facturable ? (
                      <button type="button" onClick={() => facturar(c)} className="btn-lift inline-flex h-11 items-center gap-2 rounded-full bg-primario px-5 font-bold text-white shadow-boton">
                        Facturar
                        <Icon name="chevron-derecha" size={16} />
                      </button>
                    ) : (
                      <span className="whitespace-nowrap text-texto-tenue">Solo USD o EUR</span>
                    )}
                  </div>
                </li>
              ))}
            </ul>
          )}

          {lectura.cobros.length === 0 && (
            <div className="flex flex-col items-center gap-3 py-4 text-center">
              <Facti pose="buscando" size={100} animated />
              <p className="max-w-[460px] text-texto-suave">Por ahora leemos resúmenes de Payoneer, Wise y Deel en CSV, con las columnas de fecha, monto y moneda.</p>
            </div>
          )}
        </section>
      )}
    </>
  );
}
