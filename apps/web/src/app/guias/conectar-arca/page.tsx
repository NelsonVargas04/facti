'use client';

import { Suspense } from 'react';
import { PaginaGuia } from '@/components/guia/PaginaGuia';
import { EscenarioConectarArca, duracionConectarArca } from '@/components/guia/RecorridoConectarArca';

export default function GuiaConectarArca() {
  return (
    <Suspense>
      <PaginaGuia
        titulo="Cómo conectar Facti con ARCA"
        bajada="Creás en ARCA un certificado a tu nombre y lo subís a Facti. Se hace una sola vez y Facti nunca te pide tu clave fiscal. Podés pausarlo y verlo más lento."
        total={duracionConectarArca()}
        cuadro={(t) => <EscenarioConectarArca t={t} />}
        mp4="/videos/conectar-arca.mp4"
        volver={{ href: '/onboarding/arca', texto: 'Volver a conectar ARCA' }}
      />
    </Suspense>
  );
}
