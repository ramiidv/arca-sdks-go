// Genera referencia-ts.json: resultados de arca-sdks (TypeScript) para los
// tests de paridad de facturacion. Se corre a mano, con Node, contra
// facturacion compilado de arca-sdks:
//
//   cd arca-sdks/packages/facturacion && npx tsc -p tsconfig.build.json --outDir DIR
//   node generar-referencia.mjs DIR > referencia-ts.json
//
// Los casos salen de un generador pseudoaleatorio con semilla fija: el
// resultado es siempre el mismo para el mismo arca-sdks.
import { pathToFileURL } from 'node:url';
import { join } from 'node:path';

const dir = process.argv[2];
if (!dir) throw new Error('uso: node generar-referencia.mjs DIR_COMPILADO');
const load = (m) => import(pathToFileURL(join(dir, `${m}.js`)).href);
const F = await load('facturacion');
const V = await load('validation');
const C = await load('constants');
const { resolverCbteTipo } = await load('cbte-tipo');
const { ArcaFacturacion } = await load('arca');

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
const err = (fn) => {
  try {
    return { ok: fn() };
  } catch (e) {
    if (!e.field) throw e;
    return { field: e.field, error: e.message };
  }
};
const ahora = new Date('2026-12-13T15:00:00Z');
const CUIT_EMISOR = 20123456786;
const CUITS = [30500010912, 30714519715, 20111111112, 27111111117, 23000000000];

const importe = () => {
  const entero = pick([() => int(0, 99), () => int(0, 9999), () => int(0, 999_999), () => int(1_000_000, 9_999_999)])();
  const dec = pick([0, 1, 2, 2, 2, 3, 4]);
  return Number(`${entero}.${dec ? String(int(0, 10 ** dec - 1)).padStart(dec, '0') : '0'}`) || 0.01;
};
const TIPOS = Object.values(C.CbteTipo).filter((v) => typeof v === 'number');
const fecha = () => pick(['20261201', '20261210', '20261213', '20261220', '20270115']);

/** Un comprobante válido, o casi, de un tipo cualquiera. */
function comprobante() {
  const t = pick(TIPOS.filter((x) => !C.isTipoE(x)));
  const o = { ptoVta: int(1, 5), cbteTipo: t, cbteNro: int(1, 99_999) };
  o.items = Array.from({ length: int(1, 6) }, () => {
    const it = { [pick(['neto', 'total'])]: importe() };
    const k = int(0, 9);
    if (k < 7) it.iva = pick([3, 4, 5, 5, 5, 6, 8, 9]);
    else if (k === 7) it.exento = true;
    return it;
  });
  if (p(0.4)) o.descuentoGlobal = p(0.9) ? Math.round(rnd() * 1000) / 100 : importe();
  const fce = C.isFCE(t);
  if (C.isTipoA(t) || fce || t === 49 || p(0.5)) {
    o.docTipo = C.isTipoA(t) || fce ? 80 : pick([80, 86, 87, 96, 94, 31, 0]);
    o.docNro = o.docTipo === 80 || o.docTipo === 86 ? pick(CUITS) : o.docTipo === 31 ? int(1, 9999) : 12345678;
    const adm = C.receptoresAdmitidos(t);
    o.condicionIva = o.docTipo === 31 ? 15 : pick(adm ? [...adm] : [1, 4, 5, 6]);
  } else if (p(0.3)) {
    o.docTipo = 99;
  }
  if (p(0.25)) {
    o.servicio = { desde: '20261101', hasta: '20261130' };
    o.vtoPago = pick(['20261220', '20270115']);
    if (p(0.5)) o.concepto = pick([2, 3]);
  } else if (C.isFacturaFCE(t)) o.vtoPago = '20270115';
  if (p(0.5)) o.fecha = pick(['20261210', '20261213']);
  if (p(0.2)) {
    o.moneda = pick(['DOL', '060']);
    if (p(0.7)) o.cotizacion = pick([1450.5, 1390.123456, 1.5]);
    else o.canMisMonExt = 'S';
  }
  if (p(0.25))
    o.tributos = Array.from({ length: int(1, 3) }, () => {
      const tr = { id: pick([1, 2, 3, 4, 5, 6, 7, 13, 99]), baseImp: importe(), alic: pick([0, 2.5, 3]), importe: importe() };
      if (p(0.5)) tr.desc = 'Percepción';
      return tr;
    });
  if (fce) {
    const nota = C.isNotaCreditoODebito(t);
    o.opcionales = nota
      ? [{ id: '22', valor: pick(['S', 'N']) }]
      : [
          { id: '2101', valor: '0720000788000012345678' },
          { id: '27', valor: pick(['SCA', 'ADC']) },
        ];
  }
  if (t === 49) o.opcionales = [{ id: '91', valor: 'Juan' }, { id: '93', valor: 'Calle 1' }];
  if (C.isNotaCreditoODebito(t)) {
    if (p(0.2) && !fce) o.periodoAsoc = { desde: '20261101', hasta: '20261130' };
    else {
      let tipos = C.CBTES_ASOCIABLES[t];
      const anula = o.opcionales?.[0]?.valor === 'S';
      if (fce) tipos = tipos.filter((x) => (anula ? (C.isNotaDebito(t) ? C.isNotaCredito(x) : !C.isRemito(x) && !C.isNotaCredito(x)) : C.isFacturaFCE(x)));
      o.cbtesAsoc = [{ tipo: pick(tipos), ptoVta: 1, nro: int(1, 999) }];
      if (fce || p(0.3)) Object.assign(o.cbtesAsoc[0], { cuit: pick(['20-12345678-6', '20123456786']), fecha: '20261201' });
    }
  }
  if (p(0.1) && o.docTipo === 80 && !o.servicio && !fce) {
    const x = pick([50, 60.5, 33.33]);
    o.compradores = [
      { docTipo: 80, docNro: o.docNro, porcentaje: Math.max(x, 100 - x) },
      { docTipo: 86, docNro: 20333333334, porcentaje: Math.round(Math.min(x, 100 - x) * 100) / 100 },
    ];
  }
  if (p(0.1)) o.actividades = [int(1, 999_999)];
  return o;
}

/** Cambios que suelen romper una validación. */
const MUTACIONES = [
  (o) => (o.ptoVta = pick([-1, 99999])),
  (o) => (o.cbteTipo = pick(TIPOS)),
  (o) => (o.cbteTipo = pick(TIPOS)),
  (o) => (o.cbteNro = -1),
  (o) => (o.items = []),
  (o) => (o.items[0] = { neto: 10, total: 12 }),
  (o) => (o.items[0] = { iva: 5 }),
  (o) => (o.items[0] = { neto: -5 }),
  (o) => (o.items[0] = { neto: 5, iva: 5, exento: true }),
  (o) => (o.items[0] = { neto: 5, iva: 7 }),
  (o) => (o.items[0] = { neto: 12_000_000 }),
  (o) => (o.descuentoGlobal = pick([-1, 1e9])),
  (o) => (o.concepto = pick([1, 2, 3, 4])),
  (o) => (o.servicio = { desde: '20261130', hasta: '20261101' }),
  (o) => (o.servicio = { desde: '20261101', hasta: '20261130' }),
  (o) => delete o.servicio,
  (o) => (o.vtoPago = fecha()),
  (o) => delete o.vtoPago,
  (o) => (o.fecha = fecha()),
  (o) => (o.moneda = pick(['PES', 'DOL'])),
  (o) => (o.cotizacion = pick([1, 2, -1, 10000, 1500])),
  (o) => (o.canMisMonExt = pick(['S', 'N', 'X'])),
  (o) => (o.docTipo = pick([80, 86, 96, 99, 31])),
  (o) => (o.docNro = pick([1, 20123456786, 20123456780, 23000000000, 10000, -1])),
  (o) => (o.condicionIva = pick([1, 4, 5, 6, 15, 99])),
  (o) => delete o.condicionIva,
  (o) => delete o.docNro,
  (o) => (o.tributos = [{ id: pick([1, 13]), baseImp: pick([1, -1]), alic: pick([1, -1]), importe: pick([0, 1, -1]) }]),
  (o) => delete o.tributos,
  (o) => (o.cbtesAsoc = [{ tipo: pick([...TIPOS, 88, 91, 991]), ptoVta: 1, nro: 1 }]),
  (o) => (o.cbtesAsoc = [{ tipo: pick([201, 203, 991]), ptoVta: 1, nro: 1, cuit: pick(['20123456786', '20123456780']), fecha: '20261201' }]),
  (o) => o.cbtesAsoc?.push({ ...o.cbtesAsoc[0], nro: 5 }),
  (o) => o.cbtesAsoc && delete o.cbtesAsoc[0].cuit,
  (o) => o.cbtesAsoc && delete o.cbtesAsoc[0].fecha,
  (o) => delete o.cbtesAsoc,
  (o) => (o.periodoAsoc = pick([{ desde: '20261101', hasta: '20261130' }, { desde: '20261130', hasta: '20261101' }])),
  (o) => (o.opcionales = [{ id: pick(['2101', '2102', '22', '27', '91', '93', '2901', '2902']), valor: pick(['S', 'N', 'SCA', 'ALIAS.OK', 'a b', '0720000788000012345678', ' x', '']) }]),
  (o) => (o.opcionales ??= []).push({ id: pick(['2101', '2102', '22', '27', '91', '93']), valor: pick(['S', 'SCA', 'ALIAS.OK', 'a b']) }),
  (o) => (o.opcionales = [{ id: '2901', valor: pick(['P1', 'x'.repeat(31)]) }, ...(p(0.7) ? [{ id: '2902', valor: 'E1' }] : [])]),
  (o) => delete o.opcionales,
  (o) => (o.compradores = [{ docTipo: pick([80, 96]), docNro: pick([CUITS[0], CUITS[0], 5, 20123456786]), porcentaje: pick([50, 0, 101, 33.333]) }, { docTipo: 80, docNro: pick([CUITS[1], CUITS[1], CUITS[0]]), porcentaje: pick([50, 40]) }]),
  (o) => o.compradores?.pop(),
  (o) => o.compradores?.reverse(),
  (o) => o.compradores && (o.docNro = pick(CUITS)),
  (o) => (o.actividades = [pick([0, 5])]),
];

const casos = [];
while (casos.length < 2400) {
  const o = comprobante();
  if (casos.length % 3) for (let i = int(1, 2); i > 0; i--) pick(MUTACIONES)(o);
  const opts = { ...(p(0.1) && { tributosTransparenciaFiscal: pick([[], [99], [5, 7]]) }) };
  casos.push({
    o,
    opts,
    r: err(() => {
      const totales = F.validarYTotalizar(o, { ...opts, cuitEmisor: CUIT_EMISOR, ahora });
      const { detail, importes } = F.buildInvoiceDetail(o, o.cbteNro, ahora, totales);
      return { detail, importes };
    }),
  });
}

// Solicitudes armadas a mano: un detalle válido con un importe o un campo cambiado.
const CAMPOS = ['impTotal', 'impTotConc', 'impNeto', 'impOpEx', 'impTrib', 'impIva'];
const MUT_DET = [
  (d) => (d[pick(CAMPOS)] += pick([0.01, 0.02, 0.011, 1, 100])),
  (d) => (d[pick(CAMPOS)] += pick([0.01, 0.02, 0.011, 1, 100])),
  (d) => (d[pick(CAMPOS)] *= pick([1.00005, 1.0002])),
  (d) => (d.monCotiz = pick([2, 10_000, -1])),
  (d) => delete d.monCotiz,
  (d) => (d.canMisMonExt = pick(['S', 'N', 'X'])),
  (d) => (d.monId = pick(['DOL', 'PES', ''])),
  (d) => delete d.condicionIvaReceptorId,
  (d) => (d.docTipo = 99),
  (d) => Object.assign(d, { docTipo: 99, impTotal: 1e7, impNeto: 1e7, impTotConc: 0, impOpEx: 0, impTrib: 0, impIva: 0, iva: [], tributos: [] }),
];
const detalles = [];
const buenos = casos.filter((c) => c.r.ok);
for (let i = 0; i < 500; i++) {
  const { o, r } = pick(buenos);
  const d = structuredClone(r.ok.detail);
  if (i % 4) pick(MUT_DET)(d);
  const v = err(() => V.validateInvoiceRequest({ ptoVta: o.ptoVta, cbteTipo: o.cbteTipo, invoices: [d] }));
  detalles.push({ t: o.cbteTipo, d, ...(v.field && { field: v.field, error: v.error }) });
}

// Tablas por tipo de comprobante.
const tipos = {};
for (let t = 0; t < 1000; t++) {
  const f = [C.isTipoA, C.isTipoB, C.isTipoC, C.isTipoE, C.isFCE, C.isNotaCredito, C.isNotaDebito, C.isRemito].map((g) => g(t));
  const asoc = C.CBTES_ASOCIABLES[t];
  const rec = C.receptoresAdmitidos(t);
  if (f.some(Boolean) || asoc || rec)
    tipos[t] = { f, asoc: asoc ?? null, rec: rec ? [...rec] : null, nc: C.NOTA_CREDITO_MAP[t] ?? 0, nd: C.NOTA_DEBITO_MAP[t] ?? 0 };
}
const resolver = [];
for (let e = 0; e <= 17; e++) for (let r = 0; r <= 17; r++) resolver.push([e, r, err(() => resolverCbteTipo(e, r))]);

// Exportación: lo que facturarExpo le pasa a FEXAuthorize.
const itemExpo = () => {
  const unidad = pick([1, 7, 7, 7, 0, 97, 99]);
  const it = { descripcion: pick(['Vino', 'Servicio', 'Ñandú']), unidad, cantidad: 0, precioUnitario: 0 };
  if (p(0.5)) it.codigo = 'A1';
  if (unidad === 0) it.total = pick([0.5, 10, 33.335]);
  else if (unidad === 97) it.total = pick([-20, 15.005]);
  else if (unidad === 99) it.total = pick([-5.5, -0.125]);
  else {
    Object.assign(it, { cantidad: pick([1, 3, 2.5, 0.333333, 1000]), precioUnitario: importe() });
    if (p(0.3)) it.bonificacion = pick([0.01, 0.5, 0.125]);
  }
  return it;
};

function expo() {
  const t = pick([19, 19, 19, 20, 21]);
  const tipoExpo = pick([1, 1, 2, 2, 4]);
  const o = { ptoVta: int(1, 5), cbteTipo: t, tipoExpo, pais: pick([203, 212]), id: int(1, 99_999), cbteNro: int(1, 99_999) };
  o.cliente = { nombre: 'ACME', domicilio: 'Rua 1' };
  if (p(0.6)) o.cliente.cuitPais = 50000000059;
  if (p(0.5) || !o.cliente.cuitPais) o.cliente.idImpositivo = '12-34';
  o.moneda = pick(['DOL', 'DOL', '060', 'PES']);
  if (o.moneda !== 'PES' && t === 19 && p(0.3)) {
    o.canMisMonExt = pick(['S', 'S', 'N']);
    if (o.canMisMonExt === 'N' || p(0.5)) o.cotizacion = 1015.5;
  } else o.cotizacion = o.moneda === 'PES' ? 1 : pick([1015.5, 1390.1234567]);
  o.items = Array.from({ length: int(1, 4) }, itemExpo);
  if (t === 19 || p(0.5)) o.formaPago = 'Transferencia';
  if ((t === 19 && tipoExpo === 1) || p(0.3)) o.incoterms = 'FOB';
  if (o.incoterms && p(0.3)) o.incotermsDes = 'Free on board';
  if (p(0.4)) o.idioma = int(1, 3);
  const permisos = () => (o.permisos = Array.from({ length: int(1, 2) }, (_, i) => ({ idPermiso: `P${i}`, dstMerc: 203 })));
  if (t === 19 && tipoExpo === 1) {
    if (p(0.3)) o.permisoExistente = 'N';
    else if (p(0.4)) (o.permisoExistente = 'S'), permisos();
  } else if (tipoExpo === 1 && p(0.3)) permisos();
  const asoc = (tipo) => ({ cbteTipo: tipo, cbtePuntoVta: 1, cbteNro: int(1, 99), cbteCuit: 20123456786 });
  if (t !== 19 && (tipoExpo === 2 || p(0.5))) o.cbtesAsoc = [asoc(19)];
  else if (t === 19 && p(0.2)) o.cbtesAsoc = [asoc(88), asoc(89)].slice(0, int(1, 2));
  if (p(0.5)) o.fecha = '20261210';
  if (t === 19 && p(0.3)) o.fechaPago = pick(['20261210', '20261220']);
  if (p(0.1)) o.obsComerciales = 'obs com';
  if (p(0.1)) o.obs = 'obs';
  if (p(0.1)) o.opcionales = [{ id: '1', valor: 'x' }];
  if (p(0.1)) o.actividades = [int(1, 999_999)];
  return o;
}

const MUT_EXPO = [
  (o) => (o.ptoVta = 0),
  (o) => (o.cbteTipo = pick([0, 1, 19, 20, 21])),
  (o) => (o.cbteTipo = pick([19, 20, 21])),
  (o) => (o.tipoExpo = pick([0, 1, 2, 3, 4])),
  (o) => (o.items = []),
  (o) => (o.cliente.nombre = ''),
  (o) => (o.cliente.domicilio = ''),
  (o) => (o.cliente = { nombre: 'A', domicilio: 'B' }),
  (o) => (o.cliente.cuitPais = -1),
  (o) => (o.moneda = pick(['', 'PES', 'DOL'])),
  (o) => (o.cotizacion = pick([1, 2, -1, 10_000, 9999.99])),
  (o) => delete o.cotizacion,
  (o) => (o.canMisMonExt = pick(['S', 'N', 'X'])),
  (o) => (o.cbtesAsoc = Array.from({ length: int(1, 2) }, () => ({ cbteTipo: pick([19, 88, 89, 91, 993]), cbtePuntoVta: 1, cbteNro: 1, cbteCuit: 20123456786 }))),
  (o) => delete o.cbtesAsoc,
  (o) => delete o.formaPago,
  (o) => delete o.incoterms,
  (o) => (o.incotermsDes = 'x'),
  (o) => (o.pais = 0),
  (o) => (o.id = -1),
  (o) => (o.cbteNro = -1),
  (o) => (o.permisoExistente = pick(['S', 'N', 'X'])),
  (o) => (o.permisos = [{ idPermiso: pick(['P1', '']), dstMerc: pick([203, -1]) }]),
  (o) => delete o.permisos,
  (o) => (o.fechaPago = pick(['20261201', '20261220'])),
  (o) => (o.actividades = [0]),
  (o) => o.items.length && (o.items[0].descripcion = ''),
  (o) => o.items.length && (o.items[0].unidad = pick([0, 7, 97, 99])),
  (o) => o.items.length && (o.items[0].cantidad = pick([0, -1, 1])),
  (o) => o.items.length && (o.items[0].precioUnitario = pick([0, -1, 1])),
  (o) => o.items.length && (o.items[0].bonificacion = pick([0, -1, 1, 1e7])),
  (o) => o.items.length && (o.items[0].total = pick([-5, 5])),
];

const expos = [];
while (expos.length < 1200) {
  const o = expo();
  if (expos.length % 3) for (let i = int(1, 2); i > 0; i--) pick(MUT_EXPO)(o);
  const sdk = Object.assign(Object.create(ArcaFacturacion.prototype), {
    wsaa: { now: () => ahora },
    opts: (x) => x,
    getAuth: async () => ({}),
    wsfex: {
      authorize: async (_, invoice) => {
        expos.push({ o, ok: invoice });
        return { fexResultAuth: { ...invoice, cae: '1', resultado: 'A' } };
      },
    },
  });
  try {
    await sdk.facturarExpo(o);
  } catch (e) {
    if (!e.field) throw e;
    expos.push({ o, field: e.field, error: e.message });
  }
}

process.stdout.write(JSON.stringify({ casos, detalles, tipos, resolver, expos }) + '\n');
