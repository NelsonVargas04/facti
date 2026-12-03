import { ResumenPerfil } from '@/components/ResumenPerfil';
import { Facti } from '@/components/Facti';
import { Stepper } from '@/components/Stepper';
import { ConectarArca } from '@/components/ConectarArca';
import { FacturacionPrevia } from '@/components/monotributo/FacturacionPrevia';

export default function AutorizarArca() {
  return (
    <>
      <Stepper actual={3} />

      <div className="flex flex-wrap items-start gap-7">
        <section className="flex min-w-0 flex-[999_1_560px] flex-col gap-[22px] rounded-tarjeta bg-superficie p-9 shadow-tarjeta">
          <div className="flex flex-col gap-1.5">
            <span className="text-base font-semibold text-texto-tenue">Paso 3 de 5</span>
            <h1 className="text-[34px] font-bold leading-tight">Conectá Facti con ARCA</h1>
            <p className="text-[17px] text-texto-suave">
              Se hace una sola vez. Creás en ARCA un certificado a tu nombre y Facti factura con él. <strong className="text-texto">Nunca te vamos a pedir tu clave fiscal</strong>: la escribís solo vos, en la web de ARCA.
            </p>
          </div>

          {/* Video con los pasos, lento y con subtítulos. Se graba con apps/web/scripts/grabar-guia-arca.mjs. */}
          <div className="flex flex-col gap-2">
            <video
              controls
              preload="metadata"
              playsInline
              className="aspect-video w-full rounded-[18px] bg-[#0F1330] shadow-tarjeta"
              src="/videos/conectar-arca.mp4"
              poster="/videos/conectar-arca.jpg"
            >
              Tu navegador no puede mostrar el video. <a href="/guias/conectar-arca">Mirá la guía paso a paso</a>.
            </video>
            <p className="text-base text-texto-tenue">
              Mirá el video paso a paso. También está la{' '}
              <a href="/guias/conectar-arca" target="_blank" rel="noopener noreferrer" className="font-semibold text-primario-oscuro underline-offset-2 hover:underline">
                guía interactiva
              </a>
              , que podés pausar y ver más lenta.
            </p>
          </div>

          <ConectarArca />

          {/* ARCA no da por web service lo facturado desde su web: se carga una sola vez, en esta misma visita. */}
          <div className="flex flex-col gap-3 rounded-[18px] bg-fondo p-5">
            <p className="text-base text-texto-suave">
              Ya que estás en ARCA: así Facti sabe cuánto llevás facturado y cuánto te falta para el tope. Se hace <strong className="text-texto">una sola vez</strong>; lo que factures con Facti se suma solo.
            </p>
            <FacturacionPrevia preguntar />
          </div>
        </section>

        <aside className="flex min-w-0 flex-1 basis-[320px] flex-col gap-5">
          <div className="flex flex-col items-center gap-2 rounded-tarjeta bg-superficie p-7 text-center shadow-tarjeta">
            <div className="f-pop rounded-[20px_20px_20px_6px] bg-texto px-4 py-3 text-base font-bold leading-snug text-white">
              Tranqui, te acompaño.<br /><span className="text-acento">Yo reviso que quede bien.</span>
            </div>
            <Facti pose="senalando" size={190} animated={false} />
          </div>
          <div className="flex flex-col gap-2.5 rounded-tarjeta bg-superficie p-7 shadow-tarjeta">
            <h2 className="text-[18px] font-bold">¿Por qué un certificado?</h2>
            <p className="text-base text-texto-suave">Es la forma que da ARCA para que una app facture <strong className="text-texto">a tu nombre, sin intermediarios</strong>. Queda guardado cifrado y solo se usa para lo que le pidas a Facti.</p>
          </div>
          <ResumenPerfil />
        </aside>
      </div>
    </>
  );
}
