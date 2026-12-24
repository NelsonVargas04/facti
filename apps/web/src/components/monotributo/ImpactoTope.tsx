'use client';

import Link from 'next/link';
import { useEffect, useState } from 'react';
import { Icon, type IconName } from '@/components/Icon';
import { simularFactura, type SimulacionTope } from '@/lib/api';
import { pesos } from '@/lib/formato';

const ESTILO: Record<SimulacionTope['nivel'], { caja: string; icono: string; nombre: IconName }> = {
  '': { caja: 'bg-fondo', icono: 'text-exito', nombre: 'check-circulo' },
  info: { caja: 'bg-aviso-suave', icono: 'text-aviso-texto', nombre: 'info' },
  aviso: { caja: 'bg-aviso-suave', icono: 'text-aviso-texto', nombre: 'alerta' },
  peligro: { caja: 'bg-error-suave', icono: 'text-error', nombre: 'alerta-triangulo' },
};

/** "USD 3.180": cuánto es en la moneda de la factura (redondeado, es una referencia). */
function enMoneda(pesosArs: number, moneda: string, cotizacion: number): string {
  return `${moneda} ${Math.round(Math.abs(pesosArs) / cotizacion).toLocaleString('es-AR')}`;
}

/**
 * Antes de emitir: cómo queda tu monotributo con esta factura (qué parte del tope usás y cuánto te queda).
 * Con moneda extranjera, lo que te queda se muestra también en esa moneda.
 */
export function ImpactoTope({ montoPesos, moneda, cotizacion }: { montoPesos: number; moneda?: string; cotizacion?: number }) {
  const [sim, setSim] = useState<SimulacionTope | null>(null);

  useEffect(() => {
    if (!(montoPesos > 0)) {
      setSim(null);
      return;
    }
    let vivo = true;
    // Espera a que termine de escribir el precio.
    const id = setTimeout(() => {
      simularFactura(montoPesos).then((r) => {
        if (vivo) setSim(r.ok ? r.dato : null);
      });
    }, 450);
    return () => {
      vivo = false;
      clearTimeout(id);
    };
  }, [montoPesos]);

  if (!sim?.letra) return null;
  const e = ESTILO[sim.nivel] ?? ESTILO[''];
  const ext = moneda && moneda !== 'ARS' && cotizacion && cotizacion > 0;
  const queda = sim.falta >= 0
    ? `Te quedarían ${pesos(sim.falta)}${ext ? ` (${enMoneda(sim.falta, moneda, cotizacion)})` : ''} hasta el tope.`
    : null;

  return (
    <div className={`aviso-entra flex items-start gap-3 rounded-[16px] p-4 ${e.caja}`} role={sim.nivel === 'peligro' ? 'alert' : undefined} aria-live="polite">
      <Icon name={e.nombre} size={20} className={`mt-[3px] flex-none ${e.icono}`} />
      <div className="flex min-w-0 flex-col gap-1">
        <strong className="leading-snug">{sim.titulo}</strong>
        <span className="text-texto-suave">{sim.texto ?? queda}</span>
        {sim.nivel !== '' && (
          <Link href="/app/monotributo/pagos" className="font-bold text-primario">
            Ver mi monotributo
          </Link>
        )}
      </div>
    </div>
  );
}
