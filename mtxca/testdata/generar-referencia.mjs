// Genera referencia-ts.json: resultados de arca-sdks (TypeScript) para los
// tests de paridad de mtxca. Se corre a mano, con Node, contra mtxca compilado
// de arca-sdks:
//
//   cd arca-sdks/packages/mtxca && npx tsc -p tsconfig.build.json --outDir DIR
//   node generar-referencia.mjs DIR > referencia-ts.json
//
// Los casos salen de un generador pseudoaleatorio con semilla fija: el
// resultado es siempre el mismo para el mismo arca-sdks. No usan el 0 en los
// campos opcionales que en Go no se distinguen de "no informado".
import { pathToFileURL } from 'node:url';
import { join } from 'node:path';

const dir = process.argv[2];
if (!dir) throw new Error('uso: node generar-referencia.mjs DIR_COMPILADO');
const load = (m) => import(pathToFileURL(join(dir, `${m}.js`)).href);
const { buildComprobante } = await load('serialize');
const V = await load('validation');

// mulberry32
let seed = 20261213;
const rnd = () => {
  seed |= 0;
  seed = (seed + 0x6d2b79f5) | 0;
  let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};
const int = (a, b) => a + Math.floor(rnd() * (b - a + 1));
const pick = (l) => l[int(0, l.length - 1)];
const p = (prob) => rnd() < prob;
const r2 = (v) => Math.round(v * 100) / 100;

const EMISOR = '20123456786';
const CUITS = ['30500010912', '30714519715', '20111111112', '27111111117'];
const TIPOS = [1, 2, 3, 6, 7, 8, 51, 52, 53, 201, 202, 203, 206, 207, 208];
const ALIC = { 1: 0, 2: 0, 3: 0, 4: 0.105, 5: 0.21, 6: 0.27, 8: 0.05, 9: 0.025 };
const esA = (t) => [1, 2, 3, 51, 52, 53].includes(t);
const esB = (t) => [6, 7, 8].includes(t);
const esFCE = (t) => t > 200;
const importe = () => Number(`${pick([int(1, 99), int(1, 9999), int(1, 99_999)])}.${pick(['0', int(10, 99), int(1000, 9999), '005', '125'])}`);

function item(t) {
  const it = { descripcion: 'Producto', codigoUnidadMedida: pick([7, 7, 7, 1, 95]), codigoCondicionIVA: pick([1, 2, 3, 4, 5, 5, 5, 6, 8, 9]) };
  Object.assign(it, { unidadesMtx: int(1, 999), codigoMtx: '7790001000012', cantidad: pick([1, 2, 3, 1.5, 0.333333, 12]), precioUnitario: importe() });
  if (p(0.2)) it.codigo = 'P1';
  if (p(0.2)) it.importeBonificacion = Math.min(importe(), it.precioUnitario * it.cantidad);
  const a = ALIC[it.codigoCondicionIVA];
  const signo = it.codigoUnidadMedida === 95 ? -1 : 1;
  const base = signo * (it.precioUnitario * it.cantidad - (it.importeBonificacion ?? 0));
  it.importeItem = r2(esB(t) || t > 205 ? base : base * (1 + a));
  if (esA(t) || (t > 200 && t < 204)) it.importeIVA = r2(base * a);
  return it;
}

function especial(t, otro, unidad) {
  const it = { descripcion: 'Ajuste', codigoUnidadMedida: unidad, codigoCondicionIVA: otro.codigoCondicionIVA };
  it.importeItem = r2((unidad === 99 ? -0.1 : pick([0.2, -0.05])) * Math.abs(otro.importeItem)) || -0.01;
  const a = ALIC[it.codigoCondicionIVA];
  if (esA(t) || (t > 200 && t < 204)) it.importeIVA = r2(it.importeItem - it.importeItem / (1 + a));
  return it;
}

/** Calcula los totales de un comprobante a partir de sus ítems. */
function totalizar(o) {
  const claseB = esB(o.codigoTipoComprobante) || o.codigoTipoComprobante > 205;
  const iva = (it) => (claseB ? it.importeItem - it.importeItem / (1 + (ALIC[it.codigoCondicionIVA] ?? 0)) : (it.importeIVA ?? 0));
  const sub = new Map();
  const s = { g: 0, n: 0, e: 0 };
  for (const it of o.items) {
    const c = it.codigoCondicionIVA;
    if (c > 3) sub.set(c, (sub.get(c) ?? 0) + iva(it));
    if (c === 1) s.n += it.importeItem;
    else if (c === 2) s.e += it.importeItem;
    else s.g += it.importeItem - iva(it);
  }
  const poner = (k, v) => (r2(v) ? (o[k] = r2(v)) : delete o[k]);
  poner('importeGravado', s.g);
  poner('importeNoGravado', s.n);
  poner('importeExento', s.e);
  o.importeSubtotal = r2((o.importeGravado ?? 0) + (o.importeNoGravado ?? 0) + (o.importeExento ?? 0)) || 0.01;
  if (sub.size) o.subtotalesIVA = [...sub].map(([codigo, v]) => ({ codigo, importe: r2(v) || 0.01 }));
  else delete o.subtotalesIVA;
  poner('importeOtrosTributos', (o.otrosTributos ?? []).reduce((a, x) => a + r2(x.importe), 0));
  o.importeTotal = Math.abs(
    r2(o.importeSubtotal + (o.importeOtrosTributos ?? 0) + (o.subtotalesIVA ?? []).reduce((a, x) => a + x.importe, 0)),
  );
}

/** Un comprobante válido, o casi. */
function comprobante(caea) {
  const t = pick(TIPOS);
  const nota = t % 5 !== 1 && t !== 6;
  const o = { codigoTipoComprobante: t, numeroPuntoVenta: int(1, 5), numeroComprobante: int(1, 99_999) };
  if (p(0.7)) o.fechaEmision = '2026-12-10';
  if (esA(t) || esFCE(t) || p(0.5)) {
    o.codigoTipoDocumento = esA(t) || esFCE(t) ? 80 : pick([80, 86, 87, 96]);
    o.numeroDocumento = pick(CUITS);
    if (p(0.2)) o.numeroDocumento = o.numeroDocumento.replace(/^(..)(.*)(.)$/, '$1-$2-$3');
  } else if (p(0.4)) Object.assign(o, { codigoTipoDocumento: 99, numeroDocumento: '0' });
  o.condicionIVAReceptor = pick([1, 4, 5, 6]);
  o.codigoMoneda = pick(['PES', 'PES', 'PES', 'DOL']);
  o.cotizacionMoneda = o.codigoMoneda === 'PES' ? 1 : pick([1450.5, 1390.1234565]);
  if (!nota && o.codigoMoneda === 'DOL' && p(0.4)) {
    o.cancelaEnMismaMonedaExtranjera = 'S';
    if (p(0.5)) delete o.cotizacionMoneda;
  }
  if (p(0.2)) o.observaciones = 'Ñandú & <cía>';
  o.codigoConcepto = pick([1, 1, 1, 2, 3]);
  if (o.codigoConcepto > 1) Object.assign(o, { fechaServicioDesde: '2026-11-01', fechaServicioHasta: '20261130' });
  if (esFCE(t) ? !nota : o.codigoConcepto > 1) o.fechaVencimientoPago = '2026-12-20';
  if (p(0.3))
    o.otrosTributos = Array.from({ length: int(1, 2) }, () => ({
      codigo: pick([1, 4, 7, 13, 99]),
      descripcion: 'Percepción',
      baseImponible: importe(),
      importe: importe(),
    }));
  o.items = Array.from({ length: int(1, 4) }, () => item(t));
  if (p(0.2)) o.items.push(especial(t, o.items[0], pick([97, 99])));
  if (p(0.1)) o.actividades = [int(1, 999_999)];
  const anula = p(0.5);
  if (esFCE(t)) {
    o.datosAdicionales = nota
      ? [{ t: 22, c1: anula ? 'S' : 'N' }]
      : [{ t: 21, c1: '0720000788000012345678', c2: 'ALIAS' }, { t: 27, c1: pick(['SCA', 'ADC']) }];
    if (nota) {
      const asoc = !anula ? [201, 206] : t % 5 === 3 ? [201, 202, 206, 207] : [203, 208];
      o.comprobantesAsociados = [{ codigoTipoComprobante: pick(asoc), numeroPuntoVenta: 1, numeroComprobante: 7, cuit: pick([EMISOR, '20-12345678-6']) }];
    }
  } else if (nota) {
    if (p(0.3)) o.periodoComprobantesAsociados = { fechaDesde: '2026-11-01', fechaHasta: '2026-11-30' };
    else o.comprobantesAsociados = [{ codigoTipoComprobante: pick([1, 6]), numeroPuntoVenta: 1, numeroComprobante: 9, fechaEmision: '2026-11-03' }];
  }
  if (!caea && o.codigoTipoDocumento === 80 && o.codigoConcepto === 1 && !esFCE(t) && p(0.3)) {
    const x = pick([50, 60.5, 66.667]);
    o.compradores = [
      { codigoTipoDocumento: 80, numeroDocumento: o.numeroDocumento, porcentaje: x },
      { codigoTipoDocumento: 87, numeroDocumento: '20333333334', porcentaje: r2(100 - r2(x)) },
    ];
  }
  if (caea) {
    o.caea = '36451234567890';
    if (p(0.3)) o.codigoTipoAutorizacion = 'A';
    if (p(0.3)) o.fechaVencimiento = '2026-12-15';
    o.fechaHoraGen = '2026-12-10T10:20:30';
  }
  totalizar(o);
  return o;
}

const it = (o) => pick(o.items);
const IMPORTES = ['importeGravado', 'importeNoGravado', 'importeExento', 'importeSubtotal', 'importeOtrosTributos', 'importeTotal'];
/** Cambios que suelen romper una validación. */
const MUTACIONES = [
  (o) => (o.codigoTipoComprobante = pick(TIPOS)),
  (o) => (o.codigoTipoComprobante = pick(TIPOS)),
  (o) => (o.codigoTipoComprobante = 11),
  (o) => (o[pick(IMPORTES)] = importe()),
  (o) => (o[pick(IMPORTES)] = importe()),
  (o) => { const k = pick(IMPORTES); if (o[k]) o[k] += pick([0.01, 0.02, 0.011, 1, -0.01, -0.02, 0.005]); },
  (o) => { const k = pick(IMPORTES); if (o[k]) o[k] *= pick([1.00005, 1.0002]); },
  (o) => delete o[pick(IMPORTES.filter((k) => !/Subt|Total/.test(k)))],
  (o) => (o.importeTotal = -1),
  (o) => (o.importeSubtotal = 1e14),
  (o) => (it(o).importeItem += pick([0.01, 0.02, 5, -5])),
  (o) => (it(o).importeItem *= -1),
  (o) => (it(o).importeItem *= pick([1.00005, 1.0002])),
  (o) => (it(o).importeIVA = pick([0, -1, 21, importe()])),
  (o) => { const x = it(o); if (x.importeIVA) x.importeIVA += pick([0.01, 0.02, -0.02]); },
  (o) => { const x = it(o); if (x.importeIVA) x.importeIVA *= -1; },
  (o) => delete it(o).importeIVA,
  (o) => delete it(o)[pick(['unidadesMtx', 'codigoMtx', 'cantidad', 'precioUnitario'])],
  (o) => (it(o).codigoUnidadMedida = pick([7, 95, 97, 99])),
  (o) => (it(o).codigoUnidadMedida = pick([97, 99])),
  (o) => (it(o).codigoCondicionIVA = pick([1, 2, 3, 4, 5, 6, 7, 8, 9])),
  (o) => (it(o).importeBonificacion = importe()),
  (o) => (it(o).precioUnitario = 0),
  (o) => (it(o).descripcion = ' '),
  (o) => { const b = especial(o.codigoTipoComprobante, o.items[0], pick([97, 99])); b.importeIVA = pick([-5000, -1, 1]); o.items.push(b); totalizar(o); },
  (o) => { const b = especial(o.codigoTipoComprobante, o.items[0], 99); b.importeIVA = -9000; o.items.push(b, { ...b, importeIVA: 10 }); },
  (o) => o.items.push({ ...especial(o.codigoTipoComprobante, o.items[0], 97), codigoMtx: '1' }),
  (o) => (o.items = []),
  (o) => delete o.subtotalesIVA,
  (o) => (o.subtotalesIVA = [{ codigo: pick([1, 3, 4, 5, 7]), importe: pick([21, -21]) }]),
  (o) => { const s = o.subtotalesIVA; if (s) s.push({ ...s[0] }); },
  (o) => { const s = o.subtotalesIVA; if (s) s[0].importe += pick([0.01, 0.03, 0.05, -500]); },
  (o) => (o.codigoConcepto = pick([1, 2, 3, 4])),
  (o) => Object.assign(o, { fechaServicioDesde: '2026-11-30', fechaServicioHasta: '2026-11-01' }),
  (o) => delete o.fechaServicioDesde,
  (o) => (o.fechaVencimientoPago = pick(['2026-12-01', '2026-12-10', '2026-12-30'])),
  (o) => delete o.fechaVencimientoPago,
  (o) => (o.codigoTipoDocumento = pick([80, 86, 96, 99])),
  (o) => delete o.codigoTipoDocumento,
  (o) => delete o.numeroDocumento,
  (o) => (o.numeroDocumento = pick(['12345678', EMISOR, '20123456780', 'ABC', '1234567890123456789'])),
  (o) => Object.assign(o, { codigoTipoDocumento: 80, numeroDocumento: '23000000000', condicionIVAReceptor: pick([7, 7, 5]) }),
  (o) => Object.assign(o, { codigoTipoComprobante: 6, codigoTipoDocumento: 80, numeroDocumento: '23000000000', condicionIVAReceptor: 7 }),
  (o) => delete o.condicionIVAReceptor,
  (o) => (o.codigoMoneda = pick(['PES', 'DOL', 'PESO'])),
  (o) => (o.cotizacionMoneda = pick([1, 2, -1, 10000, 1500])),
  (o) => delete o.cotizacionMoneda,
  (o) => (o.cancelaEnMismaMonedaExtranjera = pick(['S', 'S', 'N', 'X'])),
  (o) => { if (!esA(o.codigoTipoComprobante) && !esFCE(o.codigoTipoComprobante)) { delete o.codigoTipoDocumento; delete o.numeroDocumento; } o.importeTotal = pick([9999999.99, 1e7, 6894.17, 6894.18, 12345678.9]); },
  (o) => (o.otrosTributos = [{ codigo: pick([1, 99]), baseImponible: pick([100, -1]), importe: pick([0, 0.01, 5]) }]),
  (o) => delete o.otrosTributos,
  (o) => (o.comprobantesAsociados = [{ codigoTipoComprobante: pick([...TIPOS, 88, 91, 990, 995]), numeroPuntoVenta: 1, numeroComprobante: 1 }]),
  (o) => (o.comprobantesAsociados = [{ codigoTipoComprobante: pick([201, 202, 203, 206]), numeroPuntoVenta: 1, numeroComprobante: 1, cuit: pick([EMISOR, CUITS[0], '20123456780']) }]),
  (o) => { const a = o.comprobantesAsociados; if (a) a.push({ ...a[0], codigoTipoComprobante: pick(TIPOS) }); },
  (o) => delete o.comprobantesAsociados,
  (o) => (o.periodoComprobantesAsociados = { fechaDesde: '2026-11-01', fechaHasta: '2026-11-30' }),
  (o) => delete o.periodoComprobantesAsociados,
  (o) => (o.datosAdicionales = [{ t: pick([5, 21, 22, 23, 27]), c1: pick(['S', 'N', 'X', '1', '6', '7', '0', '11', 'SCA', 'ADC']) }]),
  (o) => (o.datosAdicionales = [{ t: 5, c1: pick(['1', '7']), [pick(['c2', 'c4', 'c6'])]: 'x' }]),
  (o) => (o.datosAdicionales ??= []).push({ t: pick([5, 21, 22, 23, 27]), ...(p(0.7) && { c1: pick(['S', '1', 'SCA']) }) }),
  (o) => delete o.datosAdicionales,
  (o) =>
    (o.compradores = [
      { codigoTipoDocumento: pick([80, 80, 96]), numeroDocumento: pick([CUITS[0], o.numeroDocumento ?? '5', EMISOR, '20123456780']), porcentaje: pick([50, 0, 101, 33.335, 60]) },
      { codigoTipoDocumento: 80, numeroDocumento: pick([CUITS[1], CUITS[0]]), porcentaje: pick([50, 40, 66.665]) },
    ]),
  (o) => o.compradores?.pop(),
  (o) => { const k = o.compradores; if (k) [k[0].porcentaje, k[1].porcentaje] = [k[1].porcentaje, k[0].porcentaje]; },
  (o) => (o.actividades = [pick([5, 1_000_000])]),
  (o) => (o.numeroComprobante = pick([100_000_000, -1])),
  (o) => (o.numeroPuntoVenta = 99_999),
  (o, caea) => caea && delete o.fechaHoraGen,
];

/** "a(b(1) c(2))": los elementos del pedido en una línea, en orden. */
const plano = (o) =>
  Object.entries(o)
    .flatMap(([k, v]) => (Array.isArray(v) ? v : [v]).map((x) => `${k}(${x !== null && typeof x === 'object' ? plano(x) : x})`))
    .join(' ');

const casos = [];
const sinCeros = new Set(['cantidad', 'importeBonificacion', ...IMPORTES.filter((k) => !/Subt|Total/.test(k))]);
const limpiar = (o) => {
  for (const x of [o, ...o.items]) for (const k of sinCeros) if (x[k] === 0) delete x[k];
};
while (casos.length < 1500) {
  const modo = casos.length % 4 === 3 ? 'caea' : 'cae';
  const o = comprobante(modo === 'caea');
  if (casos.length % 5) for (let i = int(1, 3); i > 0; i--) if (o.items.length) pick(MUTACIONES)(o, modo === 'caea');
  if (!o.items.length && p(0.5)) continue;
  limpiar(o);
  const reglas = modo === 'caea' ? V.reglasComprobanteCAEA : V.reglasComprobanteCAE;
  const caso = { modo, o };
  try {
    caso.ok = plano(buildComprobante(o, modo, (c, errors) => reglas(c, errors, { cuitEmisor: EMISOR })));
  } catch (e) {
    if (!e.details) throw e;
    caso.errores = e.details.map((d) => [d.field, d.message]);
  }
  casos.push(caso);
}

process.stdout.write(`[\n${casos.map((c) => JSON.stringify(c)).join(',\n')}\n]\n`);
