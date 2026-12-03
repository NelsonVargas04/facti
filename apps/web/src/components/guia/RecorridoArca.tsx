'use client';

/**
 * Guía animada "Conectá Facti con ARCA": una recreación simplificada de las pantallas de ARCA con un
 * cursor que hace cada paso, a ritmo lento y con subtítulos grandes.
 *
 * Todo depende del tiempo `t` (segundos): la misma función dibuja el reproductor de la app y cada
 * cuadro del MP4 (scripts/grabar-guia-arca.mjs llama a window.__irA(t) y saca una captura).
 * Si ARCA cambia sus pantallas, se corrigen acá y se vuelve a grabar.
 */

import type { ReactNode } from 'react';
import { Facti, type PoseFacti } from '@/components/Facti';

export const ANCHO = 1280;
export const ALTO = 720;

// ---------- utilidades de tiempo ----------

export const lim = (x: number, a = 0, b = 1) => Math.min(b, Math.max(a, x));
/** Progreso 0..1 de `a` a `b`, con salida suave. */
export const prog = (t: number, a: number, b: number) => {
  const p = lim((t - a) / (b - a));
  return 1 - Math.pow(1 - p, 3);
};
/** Texto que se va escribiendo desde `desde`, a `cps` letras por segundo. */
export const tipear = (texto: string, t: number, desde: number, cps = 9) => texto.slice(0, Math.max(0, Math.floor((t - desde) * cps)));

export type Punto = { t: number; x: number; y: number; click?: boolean };

/** Posición del cursor interpolando entre puntos (con curva suave). */
function cursorEn(puntos: Punto[], t: number) {
  if (!puntos.length) return null;
  let a = puntos[0]!;
  for (const p of puntos) if (p.t <= t) a = p;
  const i = puntos.indexOf(a);
  const b = puntos[i + 1];
  if (!b || t <= a.t) return { x: a.x, y: a.y };
  const k = prog(t, a.t, b.t);
  return { x: a.x + (b.x - a.x) * k, y: a.y + (b.y - a.y) * k };
}

// ---------- piezas visuales ----------

export const AZUL_ARCA = '#1F2A5C';
export const CELESTE_ARCA = '#1C9AD6';

export function BarraNavegador({ url }: { url: string }) {
  return (
    <div className="flex h-[52px] items-center gap-3 border-b border-[#D9DEE8] bg-[#EEF1F6] px-5">
      <div className="flex gap-2">
        <span className="h-3.5 w-3.5 rounded-full bg-[#FF6B6B]" />
        <span className="h-3.5 w-3.5 rounded-full bg-[#FFC94D]" />
        <span className="h-3.5 w-3.5 rounded-full bg-[#4CD07D]" />
      </div>
      <div className="flex h-9 flex-1 items-center gap-2 rounded-full bg-white px-4 text-[17px] text-[#3C4268] shadow-[inset_0_0_0_1px_#DCE1EA]">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="#1E9E63" strokeWidth="2.4" aria-hidden="true"><rect x="5" y="11" width="14" height="10" rx="2" /><path d="M8 11V8a4 4 0 0 1 8 0v3" /></svg>
        {url}
      </div>
    </div>
  );
}

export function CabeceraArca({ nombre = true }: { nombre?: boolean }) {
  return (
    <div className="flex h-[64px] items-center justify-between px-10" style={{ background: AZUL_ARCA }}>
      <div className="flex items-center gap-3 text-white">
        <span className="text-[30px] font-extrabold tracking-wide">ARCA</span>
        <span className="h-7 w-px bg-white/40" />
        <span className="text-[12px] leading-tight text-white/80">AGENCIA DE RECAUDACIÓN<br />Y CONTROL ADUANERO</span>
      </div>
      {nombre && <span className="text-[15px] font-semibold text-white/90">TU NOMBRE (20-12345678-6)</span>}
    </div>
  );
}

export function Boton({ children, activo = false, celeste = false }: { children: ReactNode; activo?: boolean; celeste?: boolean }) {
  return (
    <span
      className={`inline-flex h-11 items-center justify-center rounded-[6px] px-6 text-[17px] font-bold transition-none ${
        celeste ? 'text-white' : 'border border-[#9AA3BF] bg-white text-[#1F2A5C]'
      } ${activo ? 'ring-4 ring-[#FFD25E]' : ''}`}
      style={celeste ? { background: CELESTE_ARCA } : undefined}
    >
      {children}
    </span>
  );
}

export function Campo({ etiqueta, valor, placeholder, enfocado = false, ancho = 420 }: { etiqueta?: string; valor: string; placeholder?: string; enfocado?: boolean; ancho?: number }) {
  return (
    <div className="flex flex-col gap-1.5" style={{ width: ancho }}>
      {etiqueta && <span className="text-[15px] font-bold text-[#3C4268]">{etiqueta}</span>}
      <span className={`flex h-12 items-center rounded-[6px] border bg-white px-4 text-[20px] ${enfocado ? 'border-[#1C9AD6] ring-4 ring-[#1C9AD6]/20' : 'border-[#B8C0D6]'}`}>
        {valor ? <span className="text-[#15193A]">{valor}</span> : <span className="text-[#9AA3BF]">{placeholder}</span>}
        {enfocado && <span className="ml-0.5 inline-block h-6 w-[2px] bg-[#15193A]" />}
      </span>
    </div>
  );
}

// ---------- escenas ----------

export type Escena = {
  dur: number;
  url: string | null; // null = pantalla de Facti (sin navegador)
  paso: string; // "Paso 1 de 6"
  texto: string; // subtítulo grande
  pose?: PoseFacti;
  cursor?: Punto[];
  dibujar: (t: number) => ReactNode;
};

/** Cuadro de cualquier guía: la escena del instante `t`, el cursor, el subtítulo y la barra de progreso. */
export function Cuadro({ t, lista }: { t: number; lista: Escena[] }) {
  let inicio = 0;
  let e = lista[lista.length - 1]!;
  for (const x of lista) {
    if (t < inicio + x.dur) {
      e = x;
      break;
    }
    inicio += x.dur;
  }
  const lt = Math.max(0, t - inicio);
  const c = e.cursor ? cursorEn(e.cursor, lt) : null;
  // Pulso de clic: 0.45 s después de cada punto marcado como clic.
  const clic = e.cursor?.find((p) => p.click && lt >= p.t && lt < p.t + 0.45);
  // Cada escena entra con un fundido corto desde el fondo claro (sin destellos oscuros entre escenas).
  const fundido = prog(lt, 0, 0.35);
  const total = lista.reduce((a, x) => a + x.dur, 0);

  return (
    <div className="relative overflow-hidden bg-[#F2F5F9] font-sans" style={{ width: ANCHO, height: ALTO }}>
      {/* Pantalla */}
      <div className="absolute left-0 right-0 top-0 overflow-hidden" style={{ height: 556, opacity: fundido }}>
        {e.url && <BarraNavegador url={e.url} />}
        <div className="absolute inset-x-0 bottom-0" style={{ top: e.url ? 52 : 0 }}>
          {e.dibujar(lt)}
        </div>
        {c && (
          <div className="pointer-events-none absolute" style={{ left: c.x, top: c.y + (e.url ? 0 : 0) }}>
            {clic && (
              <span
                className="absolute rounded-full border-4 border-[#FFD25E]"
                style={{
                  width: 20 + 50 * prog(lt, clic.t, clic.t + 0.45),
                  height: 20 + 50 * prog(lt, clic.t, clic.t + 0.45),
                  left: -(10 + 25 * prog(lt, clic.t, clic.t + 0.45)),
                  top: -(10 + 25 * prog(lt, clic.t, clic.t + 0.45)),
                  opacity: 1 - prog(lt, clic.t, clic.t + 0.45),
                }}
              />
            )}
            <svg width="34" height="34" viewBox="0 0 24 24" style={{ filter: 'drop-shadow(0 2px 3px rgba(0,0,0,0.35))' }}>
              <path d="M4 2l15 9.5-6.5 1.2 3.8 7.3-2.6 1.4-3.8-7.3L5 19z" fill="#15193A" stroke="#fff" strokeWidth="1.4" strokeLinejoin="round" />
            </svg>
          </div>
        )}
      </div>

      {/* Subtítulo */}
      <div className="absolute inset-x-0 bottom-0 flex items-center gap-5 bg-white px-8" style={{ height: 164 }}>
        <div className="flex-none">
          <Facti pose={e.pose ?? 'saludo'} size={120} animated={false} />
        </div>
        <div className="flex min-w-0 flex-col gap-1.5">
          <span className="text-[20px] font-bold text-[#3B3FD8]">{e.paso}</span>
          <span className="text-[27px] font-semibold leading-snug text-[#15193A]">{e.texto}</span>
        </div>
        {/* Progreso */}
        <div className="absolute inset-x-0 top-0 h-[5px] bg-[#ECEFF5]">
          <div className="h-full bg-[#3B3FD8]" style={{ width: `${(t / total) * 100}%` }} />
        </div>
      </div>
      {(e.url?.includes('afip.gob.ar') || e.url?.includes('arca.gob.ar')) && (
        <span className="absolute right-4 top-[12px] rounded-full bg-[#15193A]/70 px-3 py-1 text-[13px] text-white">Recreación simplificada de la web de ARCA</span>
      )}
    </div>
  );
}
