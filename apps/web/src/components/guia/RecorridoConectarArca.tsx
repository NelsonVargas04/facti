'use client';

/**
 * Guía animada "Conectá Facti con ARCA" con el certificado propio del usuario: una recreación
 * simplificada de las pantallas de ARCA con un cursor que hace cada paso, lento y con subtítulos.
 * Se graba con scripts/grabar-guia-arca.mjs (public/videos/conectar-arca.mp4).
 * Si ARCA cambia sus pantallas, se corrigen acá y se vuelve a grabar.
 */

import type { ReactNode } from 'react';
import { Facti } from '@/components/Facti';
import { AZUL_ARCA, Boton, CabeceraArca, Campo, Cuadro, prog, tipear, type Escena } from '@/components/guia/RecorridoArca';

const CUIT_EJEMPLO = '20-12345678-6';
const PEDIDO = 'facti-20123456786.csr';
const CERTIFICADO = 'facti.crt';

/** Chip de un archivo descargado o elegido. */
function Archivo({ nombre, t, desde }: { nombre: string; t: number; desde: number }) {
  if (t < desde) return null;
  return (
    <span className="inline-flex items-center gap-3 rounded-[12px] border border-[#D9DEE8] bg-white px-4 py-2.5 text-[19px] font-semibold text-[#15193A] shadow-md" style={{ opacity: prog(t, desde, desde + 0.5) }}>
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="#3B3FD8" strokeWidth="2" aria-hidden="true">
        <path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z" />
        <path d="M14 3v5h5" />
      </svg>
      {nombre}
    </span>
  );
}

/** Pantalla de Facti (sin navegador): tarjeta blanca y la mascota. */
function PantallaFacti({ children, pose }: { children: ReactNode; pose: 'senalando' | 'ok' | 'festejo' | 'factura' }) {
  return (
    <div className="flex h-full items-center justify-center gap-12 bg-[#F2F5F9] px-20">
      <div className="flex w-[640px] flex-col gap-6 rounded-[28px] bg-white p-10 shadow-[0_20px_50px_rgba(21,25,58,0.12)]">{children}</div>
      <Facti pose={pose} size={210} animated={false} />
    </div>
  );
}

const botonFacti = (activo: boolean) =>
  `inline-flex h-14 w-fit items-center rounded-full bg-[#3B3FD8] px-8 text-[22px] font-bold text-white shadow-[0_10px_24px_rgba(59,63,216,0.35)] ${activo ? 'ring-4 ring-[#FFD25E]' : ''}`;

/** Buscador del portal de ARCA con un resultado. */
function Buscador({ t, texto, titulo, bajada }: { t: number; texto: string; titulo: string; bajada: string }) {
  return (
    <div className="flex h-full flex-col bg-white">
      <CabeceraArca />
      <div className="flex flex-col items-center pt-12">
        <div className="w-[760px]">
          <Campo valor={tipear(texto, t, 1.6, 7)} placeholder="¿Qué necesitás? | Buscá trámites y servicios" enfocado={t > 1.3 && t < 7.4} ancho={760} />
          {t > 5.4 && (
            <div className={`mt-1 rounded-[6px] border border-[#D9DEE8] bg-white px-5 py-4 shadow-lg ${t > 7.1 ? 'ring-4 ring-[#FFD25E]' : ''}`} style={{ opacity: prog(t, 5.4, 6) }}>
              <div className="text-[20px] font-semibold text-[#1F2A5C]">{titulo}</div>
              <div className="text-[15px] text-[#6B7394]">{bajada}</div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

function escenas(): Escena[] {
  return [
    // 0. Presentación
    {
      dur: 8,
      url: null,
      paso: 'Antes de empezar',
      texto: 'Se hace una sola vez y tarda unos 3 minutos. Facti nunca te pide tu clave fiscal.',
      pose: 'saludo',
      dibujar: (t) => (
        <div className="flex h-full items-center justify-center gap-14 bg-[#F2F5F9] px-20">
          <div style={{ opacity: prog(t, 0, 0.8), transform: `translateY(${(1 - prog(t, 0, 0.8)) * 16}px)` }}>
            <Facti pose="saludo" size={240} animated={false} />
          </div>
          <div className="flex max-w-[640px] flex-col gap-5" style={{ opacity: prog(t, 0.4, 1.4) }}>
            <span className="text-[22px] font-semibold text-[#3B3FD8]">Guía paso a paso</span>
            <h1 className="text-[60px] font-bold leading-[1.05] text-[#15193A]">Conectá Facti con ARCA</h1>
            <ol className="flex flex-col gap-3 text-[23px] text-[#3C4268]">
              {['Bajás el pedido de certificado de Facti', 'Creás tu certificado en ARCA y lo subís', 'Lo autorizás a facturar', 'Creás un punto de venta Web Services'].map((x, i) => (
                <li key={x} className="flex items-center gap-3" style={{ opacity: prog(t, 1.6 + i * 0.7, 2.4 + i * 0.7) }}>
                  <span className="flex h-10 w-10 flex-none items-center justify-center rounded-full bg-[#ECEDFF] text-[20px] font-bold text-[#2A2DB0]">{i + 1}</span>
                  {x}
                </li>
              ))}
            </ol>
          </div>
        </div>
      ),
    },

    // 1. Bajar el pedido en Facti
    {
      dur: 9,
      url: 'facti · Conectá Facti con ARCA',
      paso: 'Paso 1 · Bajá el pedido de certificado',
      texto: 'En Facti tocá "Descargar pedido". Es un archivo con tu CUIT: no tiene ninguna clave tuya.',
      pose: 'senalando',
      cursor: [
        { t: 0, x: 640, y: 560 },
        { t: 2, x: 420, y: 395, click: true },
      ],
      dibujar: (t) => (
        <PantallaFacti pose="senalando">
          <h2 className="text-[34px] font-bold leading-tight text-[#15193A]">Conectá Facti con ARCA</h2>
          <div className="flex items-center gap-3 text-[22px] font-bold text-[#15193A]">
            <span className="flex h-10 w-10 items-center justify-center rounded-[10px] bg-[#ECEDFF] text-[#2A2DB0]">1</span>
            Descargá el pedido de certificado
          </div>
          <span className={botonFacti(t > 1.9 && t < 3)}>Descargar pedido</span>
          <Archivo nombre={PEDIDO} t={t} desde={2.6} />
        </PantallaFacti>
      ),
    },

    // 2. Ingresar a ARCA
    {
      dur: 11,
      url: 'auth.afip.gob.ar/contribuyente_/login.xhtml',
      paso: 'Paso 2 · Entrá a ARCA',
      texto: 'Entrá a arca.gob.ar con tu CUIT y tu clave fiscal (nivel 3). La clave la escribís solo vos.',
      pose: 'senalando',
      cursor: [
        { t: 0, x: 900, y: 600 },
        { t: 1.2, x: 640, y: 330, click: true },
        { t: 4.6, x: 640, y: 330 },
        { t: 5.4, x: 640, y: 405, click: true },
        { t: 8.6, x: 640, y: 405 },
        { t: 9.3, x: 640, y: 405, click: true },
      ],
      dibujar: (t) => {
        const enClave = t >= 5.6;
        return (
          <div className="flex h-full flex-col bg-[#2B376E]">
            <CabeceraArca nombre={false} />
            <div className="flex flex-1 items-center justify-center">
              <div className="flex w-[480px] flex-col items-center gap-5 rounded-[10px] bg-[#F4F5F8] p-9 shadow-2xl">
                <span className="flex items-center gap-2 text-[24px] font-semibold text-[#1F2A5C]">
                  <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true"><rect x="5" y="11" width="14" height="10" rx="2" /><path d="M8 11V8a4 4 0 0 1 8 0v3" /></svg>
                  Ingresar con Clave Fiscal
                </span>
                {!enClave ? (
                  <>
                    <Campo etiqueta="CUIT/CUIL" valor={tipear(CUIT_EJEMPLO, t, 1.6, 7)} placeholder="" enfocado={t > 1.3} />
                    <Boton celeste activo={t > 5.2 && t < 5.8}>Siguiente</Boton>
                  </>
                ) : (
                  <>
                    <Campo etiqueta="TU CLAVE" valor={'•'.repeat(Math.min(10, Math.max(0, Math.floor((t - 6) * 4))))} enfocado={t < 9.2} />
                    <Boton celeste activo={t > 9.1}>Ingresar</Boton>
                  </>
                )}
              </div>
            </div>
          </div>
        );
      },
    },

    // 3. Buscar Administración de Certificados Digitales
    {
      dur: 10,
      url: 'portalcf.cloud.afip.gob.ar/portal/app',
      paso: 'Paso 3 · Abrí "Administración de Certificados Digitales"',
      texto: 'En el buscador escribí "Certificados digitales" y abrilo. Si no aparece, sumalo desde "Adherir servicio".',
      pose: 'buscando',
      cursor: [
        { t: 0, x: 640, y: 400 },
        { t: 1.2, x: 640, y: 182, click: true },
        { t: 6.2, x: 640, y: 182 },
        { t: 7.2, x: 560, y: 246, click: true },
      ],
      dibujar: (t) => (
        <Buscador t={t} texto="Certificados digitales" titulo="Administración de Certificados Digitales" bajada="Creá los certificados para usar los web services de ARCA" />
      ),
    },

    // 4. Agregar alias y subir el pedido
    {
      dur: 16,
      url: 'auth.afip.gob.ar/contribuyente_/admincert',
      paso: 'Paso 4 · Agregá el alias "facti"',
      texto: 'Tocá "Agregar alias", escribí facti, elegí el archivo que bajaste de Facti y tocá "Agregar alias".',
      pose: 'factura',
      cursor: [
        { t: 0, x: 560, y: 246 },
        { t: 1.6, x: 1130, y: 168, click: true },
        { t: 3.4, x: 1130, y: 168 },
        { t: 4.2, x: 507, y: 240, click: true },
        { t: 7.4, x: 507, y: 240 },
        { t: 8.4, x: 800, y: 307, click: true },
        { t: 11.6, x: 800, y: 307 },
        { t: 12.6, x: 989, y: 368, click: true },
      ],
      dibujar: (t) => {
        const formulario = t > 2;
        const enviado = t > 13.2;
        return (
          <div className="flex h-full flex-col bg-white">
            <CabeceraArca />
            <div className="flex flex-col gap-6 px-16 pt-8">
              <div className="flex items-center justify-between">
                <h2 className="text-[28px] font-bold text-[#1F2A5C]">Administración de Certificados Digitales</h2>
                {!formulario && <Boton celeste activo={t > 1.5}>Agregar alias</Boton>}
              </div>
              {formulario && !enviado && (
                <div className="flex flex-col gap-5" style={{ opacity: prog(t, 2, 2.6) }}>
                  <div className="flex items-center gap-4 text-[20px]">
                    <b className="w-[220px] text-[#3C4268]">Alias</b>
                    <span className={`flex h-12 w-[420px] items-center rounded-[6px] border px-4 ${t > 4.1 && t < 8.3 ? 'border-[#1C9AD6] ring-4 ring-[#1C9AD6]/20' : 'border-[#B8C0D6]'}`}>{tipear('facti', t, 4.8, 4)}</span>
                  </div>
                  <div className="flex items-center gap-4 text-[20px]">
                    <b className="w-[220px] text-[#3C4268]">Archivo (pedido)</b>
                    <span className="flex h-12 w-[420px] items-center rounded-[6px] border border-[#B8C0D6] px-4 text-[#3C4268]">{t > 9.4 ? PEDIDO : <span className="text-[#9AA3BF]">Ningún archivo elegido</span>}</span>
                    <Boton activo={t > 8.3 && t < 9}>Examinar</Boton>
                  </div>
                  <div className="flex justify-end pr-[150px]">
                    <Boton celeste activo={t > 12.5}>Agregar alias</Boton>
                  </div>
                </div>
              )}
              {enviado && (
                <div className="flex items-center gap-4 rounded-[8px] border-2 border-[#1E9E63] bg-[#F3FBF7] px-6 py-5 text-[22px] font-bold text-[#0E5C38]" style={{ opacity: prog(t, 13.2, 13.8) }}>
                  <span className="flex h-11 w-11 items-center justify-center rounded-full bg-[#1E9E63] text-white">✓</span>
                  Alias &quot;facti&quot; creado
                </div>
              )}
            </div>
          </div>
        );
      },
    },

    // 5. Descargar el certificado
    {
      dur: 10,
      url: 'auth.afip.gob.ar/contribuyente_/admincert',
      paso: 'Paso 5 · Descargá el certificado',
      texto: 'En la fila de "facti" tocá "Ver" y después "Descargar". Te baja el certificado a tu compu.',
      pose: 'senalando',
      cursor: [
        { t: 0, x: 989, y: 368 },
        { t: 1.6, x: 1107, y: 304, click: true },
        { t: 4, x: 1107, y: 304 },
        { t: 5, x: 1120, y: 413, click: true },
      ],
      dibujar: (t) => {
        const detalle = t > 2;
        return (
          <div className="flex h-full flex-col bg-white">
            <CabeceraArca />
            <div className="flex flex-col gap-6 px-16 pt-8">
              <h2 className="text-[28px] font-bold text-[#1F2A5C]">Administración de Certificados Digitales</h2>
              <div className="grid grid-cols-[1fr_1fr_160px] items-center rounded-[8px] border border-[#D9DEE8] text-[20px]">
                <b className="border-b border-[#D9DEE8] px-5 py-3 text-[#6B7394]">Alias</b>
                <b className="border-b border-[#D9DEE8] px-5 py-3 text-[#6B7394]">Certificados</b>
                <span className="border-b border-[#D9DEE8] px-5 py-3" />
                <span className="px-5 py-4 font-semibold text-[#1F2A5C]">facti</span>
                <span className="px-5 py-4 text-[#3C4268]">1 válido</span>
                <span className="px-5 py-3"><Boton activo={t > 1.5 && t < 2.2}>Ver</Boton></span>
              </div>
              {detalle && (
                <div className="flex items-center justify-between rounded-[8px] bg-[#F4F5F8] px-6 py-5 text-[19px] text-[#3C4268]" style={{ opacity: prog(t, 2, 2.6) }}>
                  <div>
                    <div><b>Alias:</b> facti · <b>CUIT:</b> {CUIT_EJEMPLO}</div>
                    <div><b>Válido hasta:</b> dentro de 2 años</div>
                  </div>
                  <Boton celeste activo={t > 4.9}>Descargar</Boton>
                </div>
              )}
              <div className="flex justify-end">
                <Archivo nombre={CERTIFICADO} t={t} desde={5.6} />
              </div>
            </div>
          </div>
        );
      },
    },

    // 6. Subir el certificado en Facti
    {
      dur: 10,
      url: 'facti · Conectá Facti con ARCA',
      paso: 'Paso 6 · Subí el certificado a Facti',
      texto: 'Volvé a Facti y tocá "Subir certificado". Elegí el archivo que te bajó ARCA.',
      pose: 'ok',
      cursor: [
        { t: 0, x: 640, y: 560 },
        { t: 2, x: 420, y: 395, click: true },
      ],
      dibujar: (t) => {
        const listo = t > 4.2;
        return (
          <PantallaFacti pose={listo ? 'ok' : 'senalando'}>
            <h2 className="text-[34px] font-bold leading-tight text-[#15193A]">Conectá Facti con ARCA</h2>
            <div className="flex items-center gap-3 text-[22px] font-bold text-[#15193A]">
              <span className={`flex h-10 w-10 items-center justify-center rounded-[10px] ${listo ? 'bg-[#1E9E63] text-white' : 'bg-[#ECEDFF] text-[#2A2DB0]'}`}>{listo ? '✓' : '3'}</span>
              Subí el certificado acá
            </div>
            {!listo ? (
              <>
                <span className={botonFacti(t > 1.9)}>Subir certificado</span>
                <Archivo nombre={CERTIFICADO} t={t} desde={2.8} />
              </>
            ) : (
              <span className="text-[22px] text-[#0E5C38]" style={{ opacity: prog(t, 4.2, 4.8) }}>
                Listo, tu certificado está cargado.
              </span>
            )}
          </PantallaFacti>
        );
      },
    },

    // 7. Buscar el Administrador de Relaciones
    {
      dur: 10,
      url: 'portalcf.cloud.afip.gob.ar/portal/app',
      paso: 'Paso 7 · Abrí el Administrador de Relaciones',
      texto: 'De nuevo en ARCA, buscá "Administrador de relaciones" y abrilo. Ahí le das permiso al certificado.',
      pose: 'buscando',
      cursor: [
        { t: 0, x: 640, y: 400 },
        { t: 1.2, x: 640, y: 182, click: true },
        { t: 6.2, x: 640, y: 182 },
        { t: 7.2, x: 560, y: 246, click: true },
      ],
      dibujar: (t) => (
        <Buscador t={t} texto="Administrador de relaciones" titulo="Administrador de Relaciones de Clave Fiscal" bajada="Gestioná quién puede usar los servicios de ARCA en tu nombre" />
      ),
    },

    // 8. Nueva relación
    {
      dur: 7,
      url: 'auth.afip.gob.ar/contribuyente_/adminrel',
      paso: 'Paso 8 · Tocá "Nueva relación"',
      texto: 'Vas a ver tus relaciones actuales. Tocá el botón "Nueva Relación".',
      pose: 'senalando',
      cursor: [
        { t: 0, x: 560, y: 246 },
        { t: 2.4, x: 1126, y: 374, click: true },
      ],
      dibujar: (t) => (
        <div className="flex h-full flex-col bg-white">
          <CabeceraArca />
          <div className="flex flex-col gap-6 px-16 pt-8">
            <h2 className="text-[30px] font-bold text-[#1F2A5C]">Administrador de Relaciones de Clave Fiscal</h2>
            <div className="rounded-[8px] border border-[#D9DEE8] p-6 text-[19px] text-[#3C4268]">
              <div><b>Contribuyente:</b> TU NOMBRE · CUIT {CUIT_EJEMPLO}</div>
              <div className="mt-2 text-[16px] text-[#6B7394]">Relaciones vigentes: se muestran acá las personas y sistemas que pueden actuar en tu nombre.</div>
            </div>
            <div className="flex justify-end gap-4">
              <Boton>Consultar</Boton>
              <Boton celeste activo={t > 2.3}>Nueva Relación</Boton>
            </div>
          </div>
        </div>
      ),
    },

    // 9. Elegir el servicio
    {
      dur: 14,
      url: 'auth.afip.gob.ar/contribuyente_/adminrel/nueva',
      paso: 'Paso 9 · Elegí el servicio',
      texto: 'Tocá "Buscar" en Servicio, elegí ARCA › WebServices › "Facturación Electrónica".',
      pose: 'pensando',
      cursor: [
        { t: 0, x: 1126, y: 374 },
        { t: 1.6, x: 826, y: 237, click: true },
        { t: 3.6, x: 826, y: 237 },
        { t: 4.6, x: 420, y: 380, click: true },
        { t: 6.8, x: 420, y: 380 },
        { t: 7.8, x: 700, y: 362, click: true },
        { t: 9.6, x: 700, y: 362 },
        { t: 10.6, x: 720, y: 426, click: true },
      ],
      dibujar: (t) => {
        const elegido = t > 11;
        return (
          <div className="relative flex h-full flex-col bg-white">
            <CabeceraArca />
            <div className="flex flex-col gap-5 px-16 pt-8">
              <h2 className="text-[30px] font-bold text-[#1F2A5C]">Incorporar nueva relación</h2>
              <div className="flex items-center gap-4 text-[20px]">
                <b className="w-[160px] text-[#3C4268]">Servicio</b>
                <span className={`flex h-12 w-[520px] items-center rounded-[6px] border px-4 ${elegido ? 'border-[#1E9E63] bg-[#EAF8F0] font-semibold text-[#0E5C38]' : 'border-[#B8C0D6] text-[#9AA3BF]'}`}>
                  {elegido ? 'ARCA › WebServices › Facturación Electrónica' : 'Elegí un servicio'}
                </span>
                <Boton activo={t > 1.5 && t < 2}>Buscar</Boton>
              </div>
              <div className="flex items-center gap-4 text-[20px] opacity-50">
                <b className="w-[160px] text-[#3C4268]">Representante</b>
                <span className="flex h-12 w-[520px] items-center rounded-[6px] border border-[#B8C0D6] px-4 text-[#9AA3BF]">—</span>
              </div>
            </div>
            {t > 1.9 && t < 11 && (
              <div className="absolute inset-x-16 top-[150px] rounded-[10px] border border-[#D9DEE8] bg-white p-6 shadow-2xl" style={{ opacity: prog(t, 1.9, 2.4) }}>
                <div className="mb-4 text-[18px] font-semibold text-[#3C4268]">¿De qué organismo es el servicio?</div>
                <div className="flex gap-6">
                  <div className={`flex h-[120px] w-[200px] flex-col items-center justify-center rounded-[8px] border text-[22px] font-extrabold text-white ${t > 4.5 ? 'ring-4 ring-[#FFD25E]' : ''}`} style={{ background: AZUL_ARCA }}>
                    ARCA
                    <span className="text-[13px] font-normal text-white/80">Agencia de Recaudación</span>
                  </div>
                  {t > 4.9 && (
                    <div className="flex flex-1 flex-col gap-2 text-[19px]" style={{ opacity: prog(t, 4.9, 5.5) }}>
                      <div className="text-[16px] text-[#6B7394]">Tipos de servicio</div>
                      <div className="rounded-[6px] border border-[#D9DEE8] px-4 py-2">Servicios interactivos</div>
                      <div className={`rounded-[6px] border px-4 py-2 font-semibold ${t > 7.7 ? 'border-[#1C9AD6] bg-[#E8F5FC] text-[#1F2A5C]' : 'border-[#D9DEE8]'}`}>WebServices ▾</div>
                      {t > 8.1 && (
                        <div className="ml-6 flex flex-col gap-1.5" style={{ opacity: prog(t, 8.1, 8.6) }}>
                          <div className={`rounded-[6px] px-4 py-2 font-bold ${t > 10.5 ? 'bg-[#FFD25E] text-[#15193A]' : 'bg-[#F4F5F8]'}`}>Facturación Electrónica</div>
                          <div className="rounded-[6px] bg-[#F4F5F8] px-4 py-2 text-[#6B7394]">Factura Electrónica de Exportación</div>
                        </div>
                      )}
                    </div>
                  )}
                </div>
              </div>
            )}
          </div>
        );
      },
    },

    // 10. Representante = tu certificado (Computador fiscal "facti")
    {
      dur: 15,
      url: 'auth.afip.gob.ar/contribuyente_/adminrel/nueva',
      paso: 'Paso 10 · Elegí tu certificado',
      texto: 'En "Representante" tocá "Buscar", elegí "Computador fiscal" y tu certificado "facti". Después, "Confirmar".',
      pose: 'factura',
      cursor: [
        { t: 0, x: 720, y: 426 },
        { t: 1.4, x: 827, y: 304, click: true },
        { t: 3, x: 827, y: 304 },
        { t: 3.9, x: 507, y: 299, click: true },
        { t: 6, x: 507, y: 299 },
        { t: 7, x: 640, y: 355, click: true },
        { t: 8.6, x: 640, y: 355 },
        { t: 9.4, x: 420, y: 408, click: true },
        { t: 11.4, x: 420, y: 408 },
        { t: 12.4, x: 1149, y: 371, click: true },
      ],
      dibujar: (t) => {
        const listo = t > 10;
        return (
          <div className="relative flex h-full flex-col bg-white">
            <CabeceraArca />
            <div className="flex flex-col gap-5 px-16 pt-8">
              <h2 className="text-[30px] font-bold text-[#1F2A5C]">Incorporar nueva relación</h2>
              <div className="flex items-center gap-4 text-[20px]">
                <b className="w-[160px] text-[#3C4268]">Servicio</b>
                <span className="flex h-12 w-[520px] items-center rounded-[6px] border border-[#1E9E63] bg-[#EAF8F0] px-4 font-semibold text-[#0E5C38]">ARCA › WebServices › Facturación Electrónica</span>
              </div>
              <div className="flex items-center gap-4 text-[20px]">
                <b className="w-[160px] text-[#3C4268]">Representante</b>
                <span className={`flex h-12 w-[520px] items-center rounded-[6px] border px-4 ${listo ? 'border-[#1E9E63] bg-[#EAF8F0] font-semibold text-[#0E5C38]' : 'border-[#B8C0D6] text-[#9AA3BF]'}`}>
                  {listo ? 'Computador fiscal · facti' : 'Elegí al representante'}
                </span>
                <Boton activo={t > 1.3 && t < 1.8}>Buscar</Boton>
              </div>
              <div className="flex justify-end">
                <Boton celeste activo={t > 12.3}>Confirmar</Boton>
              </div>
            </div>
            {t > 1.8 && t < 10 && (
              <div className="absolute inset-0 flex items-center justify-center bg-black/30" style={{ opacity: prog(t, 1.8, 2.2) }}>
                <div className="flex w-[640px] flex-col gap-5 rounded-[10px] bg-white p-8 shadow-2xl">
                  <div className="text-[22px] font-bold text-[#1F2A5C]">Buscar representante</div>
                  <div className="flex gap-8 text-[20px] text-[#3C4268]">
                    <span className="flex items-center gap-2"><span className="h-5 w-5 rounded-full border-2 border-[#B8C0D6]" />Persona</span>
                    <span className={`flex items-center gap-2 rounded-[6px] px-2 ${t > 3.8 && t < 4.6 ? 'bg-[#FFD25E]' : ''}`}>
                      <span className={`flex h-5 w-5 items-center justify-center rounded-full border-2 ${t > 4 ? 'border-[#1C9AD6]' : 'border-[#B8C0D6]'}`}>{t > 4 && <span className="h-2.5 w-2.5 rounded-full bg-[#1C9AD6]" />}</span>
                      Computador fiscal
                    </span>
                  </div>
                  {t > 4.4 && (
                    <div className="relative" style={{ opacity: prog(t, 4.4, 4.9) }}>
                      <span className={`flex h-12 w-full items-center justify-between rounded-[6px] border px-4 text-[20px] ${t > 9.5 ? 'border-[#1E9E63] bg-[#EAF8F0] font-semibold text-[#0E5C38]' : 'border-[#B8C0D6] text-[#9AA3BF]'}`}>
                        {t > 9.5 ? 'facti' : 'Elegí el alias del certificado'} <span>▾</span>
                      </span>
                      {t > 7.2 && t < 9.6 && (
                        <div className="absolute inset-x-0 top-[52px] rounded-[6px] border border-[#D9DEE8] bg-white text-[19px] shadow-xl">
                          <div className={`px-4 py-2.5 font-bold ${t > 9.3 ? 'bg-[#FFD25E]' : 'bg-[#F4F5F8]'}`}>facti</div>
                        </div>
                      )}
                    </div>
                  )}
                </div>
              </div>
            )}
          </div>
        );
      },
    },

    // 11. Constancia
    {
      dur: 8,
      url: 'auth.afip.gob.ar/contribuyente_/adminrel/f3283',
      paso: '¡Listo el permiso!',
      texto: 'ARCA te muestra el formulario 3283 como constancia. El representante es tu propio certificado: nadie más factura por vos.',
      pose: 'ok',
      dibujar: (t) => (
        <div className="flex h-full flex-col bg-white">
          <CabeceraArca />
          <div className="flex flex-1 items-center justify-center">
            <div className="flex w-[760px] flex-col gap-4 rounded-[10px] border-2 border-[#1E9E63] bg-[#F3FBF7] p-9" style={{ opacity: prog(t, 0.2, 0.9), transform: `scale(${0.96 + 0.04 * prog(t, 0.2, 0.9)})` }}>
              <div className="flex items-center gap-4 text-[30px] font-bold text-[#0E5C38]">
                <span className="flex h-14 w-14 items-center justify-center rounded-full bg-[#1E9E63] text-[30px] text-white">✓</span>
                Relación generada
              </div>
              <div className="text-[19px] leading-relaxed text-[#3C4268]">
                <div><b>Formulario:</b> F. 3283 – Autorización de relación</div>
                <div><b>Servicio:</b> Facturación Electrónica</div>
                <div><b>Representante:</b> Computador fiscal · facti (CUIT {CUIT_EJEMPLO})</div>
              </div>
            </div>
          </div>
        </div>
      ),
    },

    // 12. Exportación (opcional)
    {
      dur: 7,
      url: null,
      paso: 'Solo si vendés al exterior',
      texto: 'Si hacés Factura E, repetí los pasos 8 a 10 eligiendo "Factura Electrónica de Exportación".',
      pose: 'pensando',
      dibujar: (t) => (
        <div className="flex h-full items-center justify-center gap-10 bg-[#F2F5F9] px-20">
          <div className="flex w-[640px] flex-col gap-4 rounded-[24px] bg-white p-9 shadow-[0_20px_50px_rgba(21,25,58,0.12)]" style={{ opacity: prog(t, 0, 0.8) }}>
            <span className="text-[20px] font-semibold text-[#6B7394]">Servicios para tu certificado</span>
            <div className="flex items-center justify-between rounded-[14px] bg-[#EAF8F0] px-5 py-4 text-[22px]"><b>Facturación Electrónica</b><span className="font-bold text-[#0E5C38]">✓ Hecho</span></div>
            <div className={`flex items-center justify-between rounded-[14px] px-5 py-4 text-[22px] ${t > 1.6 ? 'bg-[#FFF3D1]' : 'bg-[#F4F5F8]'}`}><b>Factura Electrónica de Exportación</b><span className="font-bold text-[#7A5200]">Solo para Factura E</span></div>
          </div>
          <Facti pose="pensando" size={200} animated={false} />
        </div>
      ),
    },

    // 13. Punto de venta
    {
      dur: 16,
      url: 'serviciosweb.afip.gob.ar/genericos/puntosDeVenta',
      paso: 'Paso 11 · Creá un punto de venta Web Services',
      texto: 'Buscá "Administración de puntos de venta", tocá "Agregar" y elegí "Factura Electrónica - Monotributo - Web Services".',
      pose: 'senalando',
      cursor: [
        { t: 0, x: 640, y: 500 },
        { t: 1.6, x: 1080, y: 230, click: true },
        { t: 3.4, x: 1080, y: 230 },
        { t: 4.4, x: 640, y: 300, click: true },
        { t: 7.6, x: 640, y: 300 },
        { t: 8.6, x: 640, y: 386, click: true },
        { t: 10.4, x: 640, y: 386 },
        { t: 11.2, x: 640, y: 442, click: true },
        { t: 13, x: 640, y: 442 },
        { t: 13.8, x: 1040, y: 560, click: true },
      ],
      dibujar: (t) => {
        const formulario = t > 2;
        const sistemaAbierto = t > 8.8 && t < 11.4;
        const sistema = t > 11.4 ? 'Factura Electrónica - Monotributo - Web Services' : '';
        return (
          <div className="relative flex h-full flex-col bg-white">
            <CabeceraArca />
            <div className="flex flex-col gap-5 px-16 pt-7">
              <div className="flex items-center justify-between">
                <h2 className="text-[28px] font-bold text-[#1F2A5C]">Administración de puntos de venta y domicilios</h2>
                {!formulario && <Boton celeste activo={t > 1.5}>Agregar</Boton>}
              </div>
              {formulario && (
                <div className="flex flex-col gap-4" style={{ opacity: prog(t, 2, 2.6) }}>
                  <div className="flex items-center gap-4 text-[20px]">
                    <b className="w-[200px] text-[#3C4268]">Número</b>
                    <span className={`flex h-12 w-[200px] items-center rounded-[6px] border px-4 ${t > 4.3 && t < 8.5 ? 'border-[#1C9AD6] ring-4 ring-[#1C9AD6]/20' : 'border-[#B8C0D6]'}`}>{tipear('00002', t, 4.8, 4)}</span>
                    <span className="text-[16px] text-[#6B7394]">Uno que no uses en otro sistema</span>
                  </div>
                  <div className="relative flex items-center gap-4 text-[20px]">
                    <b className="w-[200px] text-[#3C4268]">Sistema</b>
                    <span className={`flex h-12 w-[620px] items-center justify-between rounded-[6px] border px-4 ${sistema ? 'border-[#1E9E63] bg-[#EAF8F0] font-semibold text-[#0E5C38]' : 'border-[#B8C0D6] text-[#9AA3BF]'}`}>
                      {sistema || 'Elegí el sistema de facturación'} <span>▾</span>
                    </span>
                    {sistemaAbierto && (
                      <div className="absolute left-[216px] top-[54px] z-10 w-[620px] rounded-[6px] border border-[#D9DEE8] bg-white text-[18px] shadow-xl">
                        <div className="px-4 py-2.5 text-[#6B7394]">Comprobantes en línea</div>
                        <div className={`px-4 py-2.5 font-bold ${t > 11 ? 'bg-[#FFD25E]' : 'bg-[#F4F5F8]'}`}>Factura Electrónica - Monotributo - Web Services</div>
                        <div className="px-4 py-2.5 text-[#6B7394]">RECE para aplicativo y web services (responsable inscripto)</div>
                      </div>
                    )}
                  </div>
                  <div className="flex items-center gap-4 text-[20px]">
                    <b className="w-[200px] text-[#3C4268]">Domicilio</b>
                    <span className="flex h-12 w-[620px] items-center rounded-[6px] border border-[#B8C0D6] px-4 text-[#3C4268]">Tu domicilio fiscal</span>
                  </div>
                  <div className="flex justify-end pr-[72px]">
                    <Boton celeste activo={t > 13.7}>Aceptar</Boton>
                  </div>
                </div>
              )}
            </div>
          </div>
        );
      },
    },

    // 14. Volver a Facti
    {
      dur: 9,
      url: 'facti · Conectá Facti con ARCA',
      paso: 'Último paso · Volvé a Facti',
      texto: 'Volvé a Facti y tocá "Verificar y seguir". Facti revisa con ARCA que todo quedó bien. ¡Listo para facturar!',
      pose: 'festejo',
      cursor: [
        { t: 0, x: 640, y: 560 },
        { t: 2, x: 506, y: 342, click: true },
      ],
      dibujar: (t) => {
        const ok = t > 3.2;
        return (
          <div className="flex h-full items-center justify-center gap-12 bg-[#F2F5F9] px-20">
            <div className="flex w-[620px] flex-col items-center gap-6 rounded-[28px] bg-white p-10 text-center shadow-[0_20px_50px_rgba(21,25,58,0.12)]">
              {!ok ? (
                <>
                  <h2 className="text-[36px] font-bold text-[#15193A]">Conectá Facti con ARCA</h2>
                  <span className={botonFacti(t > 1.9)}>Verificar y seguir</span>
                </>
              ) : (
                <div className="flex flex-col items-center gap-4" style={{ opacity: prog(t, 3.2, 4), transform: `scale(${0.94 + 0.06 * prog(t, 3.2, 4)})` }}>
                  <span className="flex h-20 w-20 items-center justify-center rounded-full bg-[#1E9E63] text-[44px] text-white">✓</span>
                  <h2 className="text-[40px] font-bold text-[#0E5C38]">¡Todo conectado!</h2>
                  <p className="text-[22px] text-[#3C4268]">Ya podés emitir tu primera factura desde Facti.</p>
                </div>
              )}
            </div>
            <Facti pose={ok ? 'festejo' : 'senalando'} size={220} animated={false} />
          </div>
        );
      },
    },
  ];
}

export function duracionConectarArca() {
  return escenas().reduce((a, e) => a + e.dur, 0);
}

export function EscenarioConectarArca({ t }: { t: number }) {
  return <Cuadro t={t} lista={escenas()} />;
}
