import type { Metadata } from 'next';
import { Figtree } from 'next/font/google';
import './globals.css';

// Una sola familia para títulos y texto (variable: todos los pesos de 300 a 900). Figtree reemplazó a
// Plus Jakarta Sans (24/12/2026): más aire entre letras y números más legibles.
const figtree = Figtree({
  subsets: ['latin'],
  variable: '--font-figtree',
  display: 'swap',
});

export const metadata: Metadata = {
  title: 'Facti — Facturación electrónica conectada con ARCA',
  description:
    'Facti hace la facturación electrónica de ARCA más simple y amigable, todo desde un solo lugar. No es ARCA ni un organismo oficial.',
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="es" className={figtree.variable}>
      <body>{children}</body>
    </html>
  );
}
