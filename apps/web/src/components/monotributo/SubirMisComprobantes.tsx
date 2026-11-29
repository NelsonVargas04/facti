'use client';

import { useRef, useState } from 'react';
import { Icon } from '@/components/Icon';
import { importarComprobantes, type ResultadoImportacion } from '@/lib/api';

const plural = (n: number, uno: string, varios: string) => `${n} ${n === 1 ? uno : varios}`;

/** Zona para subir el archivo de Mis Comprobantes (CSV o Excel) tal cual lo baja ARCA. */
export function SubirMisComprobantes({ onImportado }: { onImportado?: () => void }) {
  const input = useRef<HTMLInputElement>(null);
  const [subiendo, setSubiendo] = useState(false);
  const [arrastrando, setArrastrando] = useState(false);
  const [resultado, setResultado] = useState<ResultadoImportacion | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function subir(archivo?: File | null) {
    if (!archivo || subiendo) return;
    setSubiendo(true);
    setError(null);
    setResultado(null);
    const r = await importarComprobantes(archivo);
    setSubiendo(false);
    if (input.current) input.current.value = '';
    if (!r.ok) {
      setError(r.mensaje);
      return;
    }
    setResultado(r.dato);
    onImportado?.();
  }

  return (
    <div className="flex flex-col gap-3">
      <label
        onDragOver={(e) => {
          e.preventDefault();
          setArrastrando(true);
        }}
        onDragLeave={() => setArrastrando(false)}
        onDrop={(e) => {
          e.preventDefault();
          setArrastrando(false);
          subir(e.dataTransfer.files[0]);
        }}
        className={`flex cursor-pointer flex-col items-center gap-3 rounded-[18px] border-2 border-dashed px-5 py-6 text-center transition-colors ${
          arrastrando ? 'border-primario bg-primario-suave' : 'border-borde hover:border-primario hover:bg-fondo'
        }`}
      >
        <input ref={input} type="file" accept=".csv,.xlsx,.txt,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" className="sr-only" onChange={(e) => subir(e.target.files?.[0])} />
        <span className="inline-flex h-11 items-center gap-2 rounded-full bg-primario px-5 font-bold text-white shadow-boton">
          {subiendo ? (
            <>
              <span className="h-4 w-4 animate-spin rounded-full border-2 border-white/40 border-t-white" />
              Leyendo…
            </>
          ) : (
            <>
              <Icon name="descargar" size={18} className="rotate-180" />
              Subir archivo
            </>
          )}
        </span>
        <span className="text-texto-tenue">o arrastralo hasta acá · CSV o Excel</span>
      </label>

      {error && (
        <p role="alert" className="flex items-start gap-2 rounded-[14px] bg-error-suave px-4 py-3 text-error">
          <Icon name="alerta" size={20} className="mt-0.5 flex-none" />
          {error}
        </p>
      )}
      {resultado && (
        <div role="status" className="aparece flex flex-col gap-1 rounded-[14px] bg-exito-suave px-4 py-3 text-exito-texto">
          <strong className="flex items-center gap-2">
            <Icon name="check-circulo" size={20} />
            {resultado.importacion.nuevos > 0 ? `Listo: ${plural(resultado.importacion.nuevos, 'comprobante nuevo', 'comprobantes nuevos')}` : 'No había comprobantes nuevos'}
          </strong>
          {(resultado.importacion.repetidos > 0 || resultado.importacion.enFacti > 0) && (
            <span>
              {[
                resultado.importacion.enFacti > 0 && `${plural(resultado.importacion.enFacti, 'ya estaba', 'ya estaban')} en Facti`,
                resultado.importacion.repetidos > 0 && `${plural(resultado.importacion.repetidos, 'ya se había importado', 'ya se habían importado')}`,
              ]
                .filter(Boolean)
                .join(' y ')}
              : no se cuentan dos veces.
            </span>
          )}
          {resultado.errores.length > 0 && (
            <span className="text-aviso-texto">
              {plural(resultado.errores.length, 'fila no se pudo leer', 'filas no se pudieron leer')}: {resultado.errores.slice(0, 2).map((e) => `fila ${e.fila} (${e.mensaje})`).join('; ')}
              {resultado.errores.length > 2 ? '…' : ''}
            </span>
          )}
        </div>
      )}
    </div>
  );
}
