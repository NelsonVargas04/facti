'use client';

import { useEffect, useId, useRef, useState } from 'react';
import { Icon } from '@/components/Icon';

/**
 * Formulario de tarjeta de Mercado Pago ("Card Payment Brick") dentro de Facti. Los datos de la tarjeta
 * van directo a Mercado Pago en sus propios campos seguros: Facti solo recibe una ficha (token) para
 * crear la suscripción mensual, que después se cobra sola. Sirve con cualquier tarjeta de crédito o
 * débito y sin cuenta de Mercado Pago.
 */

const CLAVE_PUBLICA = process.env.NEXT_PUBLIC_MP_PUBLIC_KEY ?? '';
const SDK = 'https://sdk.mercadopago.com/js/v2';

/** Si no está la clave pública, se paga solo con el checkout de Mercado Pago. */
export const conTarjeta = CLAVE_PUBLICA !== '';

type Brick = { unmount: () => void };
type DatosTarjeta = { token: string };
type MercadoPagoSDK = new (clave: string, op: { locale: string }) => {
  bricks: () => { create: (tipo: string, contenedor: string, config: unknown) => Promise<Brick> };
};

declare global {
  interface Window {
    MercadoPago?: MercadoPagoSDK;
  }
}

let cargando: Promise<void> | null = null;
function cargarSdk(): Promise<void> {
  if (window.MercadoPago) return Promise.resolve();
  cargando ??= new Promise<void>((ok, mal) => {
    const s = document.createElement('script');
    s.src = SDK;
    s.async = true;
    s.onload = () => ok();
    s.onerror = () => {
      cargando = null;
      mal(new Error('sdk'));
    };
    document.head.appendChild(s);
  });
  return cargando;
}

export function TarjetaMercadoPago({ importe, email, onFicha }: { importe: number; email?: string; onFicha: (token: string) => Promise<string | null> }) {
  const id = `mp-tarjeta-${useId().replace(/[^a-zA-Z0-9]/g, '')}`;
  const brick = useRef<Brick | null>(null);
  const [listo, setListo] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let vivo = true;
    setListo(false);
    setError(null);
    cargarSdk()
      .then(async () => {
        if (!vivo || !window.MercadoPago) return;
        const mp = new window.MercadoPago(CLAVE_PUBLICA, { locale: 'es-AR' });
        const b = await mp.bricks().create('cardPayment', id, {
          initialization: { amount: importe, ...(email ? { payer: { email } } : {}) },
          customization: {
            paymentMethods: { maxInstallments: 1 },
            visual: {
              hideFormTitle: true,
              style: {
                customVariables: {
                  baseColor: '#3B3FD8',
                  borderRadiusMedium: '14px',
                  borderRadiusLarge: '18px',
                  fontSizeExtraSmall: '16px',
                  fontSizeSmall: '16px',
                  fontSizeMedium: '16px',
                },
              },
            },
          },
          callbacks: {
            onReady: () => vivo && setListo(true),
            // Mercado Pago espera una promesa: si Facti no pudo crear la suscripción, se rechaza y el
            // formulario queda para corregir o probar con otra tarjeta.
            onSubmit: (datos: DatosTarjeta) =>
              new Promise<void>((ok, mal) => {
                setError(null);
                void onFicha(datos.token).then((err) => {
                  if (err) {
                    setError(err);
                    mal();
                  } else ok();
                });
              }),
            onError: () => vivo && setError('Revisá los datos de la tarjeta o probá con otra.'),
          },
        });
        if (vivo) brick.current = b;
        else b.unmount();
      })
      .catch(() => vivo && setError('No pudimos cargar el formulario de Mercado Pago. Revisá tu conexión y probá de nuevo.'));
    return () => {
      vivo = false;
      brick.current?.unmount();
      brick.current = null;
    };
  }, [id, importe, email]);

  return (
    <div className="flex flex-col gap-3">
      {!listo && !error && <div className="skeleton h-[300px] rounded-[18px]" />}
      <div id={id} className={listo ? '' : 'hidden'} />
      {error && (
        <p role="alert" className="flex items-start gap-2 rounded-[14px] bg-error-suave px-4 py-3 text-error">
          <Icon name="alerta" size={20} className="mt-0.5 flex-none" />
          {error}
        </p>
      )}
      <p className="flex items-start gap-2 text-texto-tenue">
        <Icon name="candado" size={18} className="mt-1 flex-none" />
        Los datos de la tarjeta van directo a Mercado Pago: Facti no los ve ni los guarda. Se cobra solo cada mes y das de baja cuando quieras.
      </p>
    </div>
  );
}
