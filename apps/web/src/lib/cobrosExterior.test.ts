import { describe, expect, it } from 'vitest';
import { descripcionSugerida, filasCsv, leerCobros, leerFecha, leerMonto } from './cobrosExterior';

describe('leerMonto', () => {
  it('entiende los formatos de miles y decimales', () => {
    expect(leerMonto('1,500.00')).toBe(1500);
    expect(leerMonto('1.500,50')).toBe(1500.5);
    expect(leerMonto('USD 2,000')).toBe(2000);
    expect(leerMonto('-35.20')).toBe(-35.2);
    expect(leerMonto('1500,5')).toBe(1500.5);
    expect(leerMonto('1.234.567')).toBe(1234567);
    expect(leerMonto('')).toBeNaN();
  });
});

describe('leerFecha', () => {
  it('lee los formatos de cada plataforma', () => {
    expect(leerFecha('2026-12-20 10:22:33')).toBe('2026-12-20');
    expect(leerFecha('20-12-2026')).toBe('2026-12-20');
    expect(leerFecha('03/04/2026', true)).toBe('2026-03-04');
    expect(leerFecha('03/04/2026')).toBe('2026-04-03');
    expect(leerFecha('Dec 20, 2026')).toBe('2026-12-20');
    expect(leerFecha('20 dic. 2026')).toBe('2026-12-20');
    expect(leerFecha('total')).toBe('');
  });
});

it('filasCsv respeta comillas y separadores', () => {
  expect(filasCsv('a;b\n"x;1";"di ""hola"""\n')).toEqual([['a', 'b'], ['x;1', 'di "hola"']]);
});

describe('leerCobros', () => {
  it('Wise (resumen de saldo): solo lo que entra, sin conversiones', () => {
    const csv = [
      '"TransferWise ID","Date","Amount","Currency","Description","Payment Reference","Running Balance","Payer Name"',
      '"TRANSFER-1","20-12-2026","1500.00","USD","Received money from ACME INC with reference INV-12","INV-12","1500.00","ACME INC"',
      '"CONVERSION-2","21-12-2026","-500.00","USD","Converted 500.00 USD to 480.00 EUR","","1000.00",""',
      '"CONVERSION-2","21-12-2026","480.00","EUR","Converted 500.00 USD to 480.00 EUR","","480.00",""',
      '"TRANSFER-3","05-11-2026","2000.00","USD","Received money from Globex LLC","","2000.00","Globex LLC"',
    ].join('\n');
    const l = leerCobros(csv);
    expect(l.origen).toBe('Wise');
    expect(l.cobros.map((c) => [c.fecha, c.monto, c.moneda, c.pagador])).toEqual([
      ['2026-12-20', 1500, 'USD', 'ACME INC'],
      ['2026-11-05', 2000, 'USD', 'Globex LLC'],
    ]);
    expect(l.descartados).toBe(2);
  });

  it('Wise (transferencias): dirección IN, monto y moneda de destino', () => {
    const csv = [
      'ID,Status,Direction,Created on,Finished on,Source name,Source amount (after fees),Source currency,Target name,Target amount (after fees),Target currency,Reference',
      'TRANSFER-9,COMPLETED,IN,2026-12-01 09:00:00,2026-12-02 10:00:00,Initech Corp,1000,USD,Nelson,995.5,USD,Nov work',
      'TRANSFER-8,COMPLETED,OUT,2026-12-03 09:00:00,2026-12-03 10:00:00,Nelson,300,USD,Landlord,300,USD,rent',
    ].join('\n');
    const l = leerCobros(csv);
    expect(l.cobros).toHaveLength(1);
    expect(l.cobros[0]).toMatchObject({ fecha: '2026-12-02', monto: 995.5, moneda: 'USD', pagador: 'Initech Corp', descripcion: 'Nov work' });
  });

  it('Payoneer: fechas de EE. UU. y pagador en la descripción', () => {
    const csv = [
      'Payoneer account statement',
      'Transaction Date,Description,Amount,Currency,Status',
      '12/05/2026,Payment from Umbrella Ltd,"2,500.00",USD,Completed',
      '12/06/2026,Withdrawal to bank account,"-2,000.00",USD,Completed',
      '12/07/2026,Payment from Hooli,300.00,USD,Cancelled',
    ].join('\n');
    const l = leerCobros(csv);
    expect(l.origen).toBe('Payoneer');
    expect(l.cobros).toEqual([
      expect.objectContaining({ fecha: '2026-12-05', monto: 2500, pagador: 'Umbrella Ltd', origen: 'Payoneer' }),
    ]);
    expect(l.descartados).toBe(2);
  });

  it('sin columnas de fecha y monto avisa', () => {
    expect(() => leerCobros('hola,chau\n1,2')).toThrow(/columnas/);
  });
});

it('descripcionSugerida usa el mes del cobro', () => {
  expect(descripcionSugerida({ id: 'x', fecha: '2026-12-20', monto: 1, moneda: 'USD', pagador: '', descripcion: '', origen: 'Wise' })).toBe(
    'Servicios profesionales - diciembre 2026',
  );
});

it('facturaDelCobro reconoce la E de ese cobro (con comisión descontada)', async () => {
  const { facturaDelCobro } = await import('./cobrosExterior');
  const c = { id: 'x', fecha: '2026-12-20', monto: 1480, moneda: 'USD', pagador: 'Acme', descripcion: '', origen: 'Wise' as const };
  const fs = [
    { id: 1, fecha: '2026-12-01', total: 1480, moneda: 'PES' },
    { id: 2, fecha: '2026-12-18', total: 1500, moneda: 'DOL' },
  ];
  expect(facturaDelCobro(c, fs)?.id).toBe(2);
  expect(facturaDelCobro({ ...c, fecha: '2027-03-01' }, fs)).toBeUndefined();
});
