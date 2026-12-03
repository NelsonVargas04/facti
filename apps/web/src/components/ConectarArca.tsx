'use client';

import { useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { useRouter } from 'next/navigation';
import { Icon } from '@/components/Icon';
import { pedirCertificado, puntosDeVentaArca, subirCertificado, verCertificado, type EstadoCertificado } from '@/lib/api';

function Tilde() {
  return (
    <svg width={18} height={18} viewBox="0 0 24 24" fill="none" stroke="#fff" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M5 12.5l4.5 4.5L19 7.5" />
    </svg>
  );
}

function Paso({ n, listo, titulo, children }: { n: number; listo?: boolean; titulo: ReactNode; children?: ReactNode }) {
  return (
    <li className="flex gap-3.5">
      <span
        className={`flex h-[30px] w-[30px] flex-none items-center justify-center rounded-[10px] font-bold ${
          listo ? 'bg-exito text-white' : 'bg-primario-suave text-primario-oscuro'
        }`}
      >
        {listo ? <Tilde /> : n}
      </span>
      <div className="flex min-w-0 flex-1 flex-col gap-2">
        <strong className="block">{titulo}</strong>
        {children}
      </div>
    </li>
  );
}

/** Lee el archivo del certificado: si es texto (PEM) lo manda tal cual, si es binario (DER) en base64. */
async function leerCertificado(archivo: File): Promise<string> {
  const bytes = new Uint8Array(await archivo.arrayBuffer());
  const texto = new TextDecoder().decode(bytes);
  if (texto.includes('-----BEGIN')) return texto;
  let bin = '';
  bytes.forEach((b) => (bin += String.fromCharCode(b)));
  return btoa(bin);
}

const boton = 'btn-lift inline-flex h-11 w-fit items-center gap-2 rounded-full px-5 font-bold';

/**
 * Conexión con ARCA con el certificado propio del usuario: Facti arma el pedido, el usuario lo da de
 * alta en ARCA (con su clave fiscal, en la web de ARCA) y sube el certificado. Nadie es representante.
 */
export function ConectarArca() {
  const router = useRouter();
  const input = useRef<HTMLInputElement>(null);
  const [estado, setEstado] = useState<EstadoCertificado | null>(null);
  const [bajado, setBajado] = useState(false);
  const [ocupado, setOcupado] = useState<'' | 'pedido' | 'subir' | 'verificar'>('');
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    verCertificado().then((r) => r.ok && setEstado(r.dato));
  }, []);

  const conCertificado = estado?.estado === 'listo';
  const conPedido = bajado || estado?.estado === 'pedido' || conCertificado;
  const alias = estado?.alias ?? 'facti';

  async function bajarPedido() {
    setOcupado('pedido');
    setError(null);
    const r = await pedirCertificado();
    setOcupado('');
    if (!r.ok) return setError(r.mensaje);
    const url = URL.createObjectURL(new Blob([r.dato.pedido], { type: 'application/pkcs10' }));
    const a = document.createElement('a');
    a.href = url;
    a.download = r.dato.archivo;
    a.click();
    URL.revokeObjectURL(url);
    setBajado(true);
  }

  async function subir(archivo?: File | null) {
    if (!archivo) return;
    setOcupado('subir');
    setError(null);
    const r = await subirCertificado(await leerCertificado(archivo));
    setOcupado('');
    if (input.current) input.current.value = '';
    if (!r.ok) return setError(r.mensaje);
    setEstado(r.dato);
  }

  async function verificar() {
    setOcupado('verificar');
    setError(null);
    const r = await puntosDeVentaArca();
    setOcupado('');
    if (!r.ok) {
      setError(
        r.codigo === 'falta_certificado'
          ? r.mensaje
          : 'ARCA todavía no deja facturar con tu certificado. Revisá el paso 4 y probá de nuevo en un minuto.',
      );
      return;
    }
    router.push('/app');
  }

  return (
    <div className="flex flex-col gap-5">
      <ol className="flex flex-col gap-5">
        <Paso n={1} listo={conPedido} titulo="Descargá el pedido de certificado">
          <span className="text-base text-texto-suave">Es un archivo que arma Facti con tu CUIT. No tiene ninguna clave tuya.</span>
          <button type="button" onClick={bajarPedido} disabled={ocupado !== ''} className={`${boton} border-[1.5px] border-borde bg-white text-texto hover:border-primario hover:text-primario-oscuro`}>
            <Icon name="descargar" size={18} />
            {ocupado === 'pedido' ? 'Armando…' : conPedido ? 'Descargar de nuevo' : 'Descargar pedido'}
          </button>
        </Paso>

        <Paso n={2} listo={conCertificado} titulo="En ARCA, creá el certificado">
          <span className="text-base text-texto-suave">
            Entrá con tu clave fiscal a <strong className="text-texto">Administración de Certificados Digitales</strong>. Tocá <strong className="text-texto">Agregar alias</strong>, escribí{' '}
            <strong className="text-texto">{alias}</strong>, subí el pedido y confirmá. Después tocá <strong className="text-texto">Ver</strong> y descargá el certificado.
          </span>
          <span className="text-base text-texto-tenue">Si no ves ese servicio, sumalo desde &quot;Adherir servicio&quot;.</span>
        </Paso>

        <Paso n={3} listo={conCertificado} titulo="Subí el certificado acá">
          {conCertificado ? (
            <span className="text-base text-texto-suave">Listo, tu certificado está cargado{estado?.vence ? ` (vence el ${estado.vence.split('-').reverse().join('/')})` : ''}.</span>
          ) : (
            <label className={`${boton} cursor-pointer bg-primario text-white shadow-boton ${conPedido ? '' : 'pointer-events-none opacity-50'}`}>
              <input ref={input} type="file" accept=".crt,.cer,.pem,.der" className="sr-only" disabled={!conPedido || ocupado !== ''} onChange={(e) => subir(e.target.files?.[0])} />
              <Icon name="descargar" size={18} className="rotate-180" />
              {ocupado === 'subir' ? 'Revisando…' : 'Subir certificado'}
            </label>
          )}
        </Paso>

        <Paso n={4} titulo="En ARCA, autorizá el certificado">
          <span className="text-base text-texto-suave">
            Abrí el <strong className="text-texto">Administrador de Relaciones de Clave Fiscal</strong> y tocá <strong className="text-texto">Nueva relación</strong>. Elegí ARCA › WebServices ›{' '}
            <strong className="text-texto">Facturación Electrónica</strong>. En &quot;Representante&quot; elegí <strong className="text-texto">Computador fiscal</strong> y tu certificado{' '}
            <strong className="text-texto">{alias}</strong>.
          </span>
          <span className="text-base text-texto-tenue">Si hacés Factura E, repetilo con &quot;Factura Electrónica de Exportación&quot;.</span>
        </Paso>

        <Paso n={5} titulo="Creá un punto de venta Web Services">
          <span className="text-base text-texto-suave">
            En <strong className="text-texto">Administración de puntos de venta y domicilios</strong> › Agregar, elegí &quot;Factura Electrónica - Monotributo - Web Services&quot;.
          </span>
        </Paso>
      </ol>

      <div className="flex items-start gap-3 rounded-[18px] bg-exito-suave px-5 py-4 text-base text-exito-texto">
        <Icon name="escudo" size={22} className="mt-0.5 flex-none" />
        <span>
          El certificado es tuyo y está a tu nombre: <strong>nadie más factura por vos</strong>. Facti nunca te pide la clave fiscal, y podés darlo de baja en ARCA cuando quieras.
        </span>
      </div>

      {error && (
        <div role="alert" className="flex items-start gap-3 rounded-[18px] bg-error-suave px-5 py-4 text-base text-error">
          <Icon name="alerta" size={22} className="mt-0.5 flex-none" />
          <span>{error}</span>
        </div>
      )}

      <div className="flex flex-wrap gap-3">
        <a href="https://auth.afip.gob.ar/contribuyente_/login.xhtml" target="_blank" rel="noopener noreferrer" className={`${boton} h-12 border-[1.5px] border-borde bg-white px-6 text-texto hover:border-primario hover:text-primario-oscuro`}>
          Abrir ARCA
          <Icon name="link-externo" size={18} />
        </a>
        <button type="button" onClick={verificar} disabled={!conCertificado || ocupado !== ''} className={`${boton} h-12 bg-primario px-7 text-white shadow-boton disabled:opacity-50`}>
          {ocupado === 'verificar' ? 'Verificando con ARCA…' : 'Verificar y seguir'}
        </button>
      </div>
    </div>
  );
}
