// Genera referencia-ts.json: resultados de arca-sdks (TypeScript) para los
// tests de paridad de common. Se corre a mano, con Node, contra common
// compilado de arca-sdks:
//
//   cd arca-sdks/packages/common && npx tsc -p tsconfig.build.json --outDir DIR
//   node generar-referencia.mjs DIR > referencia-ts.json
//
// Los casos salen de un generador pseudoaleatorio con semilla fija: el
// resultado es siempre el mismo para el mismo arca-sdks.
import { pathToFileURL } from 'node:url';
import { join } from 'node:path';

const dir = process.argv[2];
if (!dir) throw new Error('uso: node generar-referencia.mjs DIR_COMPILADO');
const load = (m) => import(pathToFileURL(join(dir, `${m}.js`)).href);
const { roundHalfUp, roundHalfEven } = await load('rounding');
const { formatDate, validateCuit, validateCBU, parseArcaDate, diasEntre } = await load('validators');
const { formatDateTimeAR } = await load('dates');
const { generarUrlQR } = await load('qr');
const { alcanzaMontoIdentificacion, sumarTransparenciaFiscal } = await load('normativa');
const { validateEndpoint } = await load('endpoint');

// mulberry32
let seed = 20261212;
const rnd = () => {
  seed |= 0;
  seed = (seed + 0x6d2b79f5) | 0;
  let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};
const int = (a, b) => a + Math.floor(rnd() * (b - a + 1));
const err = (fn) => {
  try {
    return { ok: fn() };
  } catch (e) {
    return { error: e.message, field: e.field, details: e.details?.map((d) => d.message) };
  }
};

// Redondeo: decimales escritos con 0 a 9 cifras, con medios exactos y negativos.
const redondeo = [];
for (let i = 0; i < 4000; i++) {
  const dec = int(0, 9);
  const entero = int(0, 1) ? int(0, 999) : int(0, 9_999_999_999);
  let frac = int(0, 10 ** Math.min(dec, 9) - 1);
  let v = Number(`${entero}.${String(frac).padStart(dec, '0') || '0'}`);
  if (i % 4 === 0) v = Number(`${entero}.${String(int(0, 10 ** 3 - 1)).padStart(3, '0')}5`);
  if (i % 7 === 0) v = -v;
  if (i % 97 === 0) v = rnd() * 10 ** int(-8, 15);
  const d = int(0, 6);
  redondeo.push([v, d, roundHalfUp(v, d), roundHalfEven(v, d)]);
}

// Fechas: instantes de 1900 a 2100, con los años de horario de verano.
const fechas = [];
const desde = Date.UTC(1900, 0, 1);
const hasta = Date.UTC(2100, 0, 1);
for (let i = 0; i < 3000; i++) {
  let ms = desde + Math.floor(rnd() * (hasta - desde));
  if (i % 3 === 0) ms = Date.UTC(int(2007, 2009), int(0, 11), int(1, 28), int(0, 23), int(0, 59), int(0, 59), int(0, 999));
  const d = new Date(ms);
  fechas.push([ms, formatDate(d), formatDateTimeAR(d), formatDateTimeAR(d, { millis: true })]);
}

// Días entre fechas YYYYMMDD.
const dias = [];
for (let i = 0; i < 500; i++) {
  const f = () => `${String(int(1, 9999)).padStart(4, '0')}${String(int(1, 12)).padStart(2, '0')}${String(int(1, 28)).padStart(2, '0')}`;
  const a = f();
  const b = f();
  dias.push([a, b, diasEntre(a, b)]);
}

// Fechas como texto: válidas, inexistentes y con formato incorrecto.
const textos = ['20240229', '20230229', '2024-02-29', '00010101', '00000101', '99991231', '2026-0315', '2026/03/15', ' 20260315', '20261301', '20261232', '2026-13-01', '', '2026-03-15T10:00:00Z'];
for (let i = 0; i < 300; i++) {
  const a = String(int(0, 9999)).padStart(4, '0');
  const m = String(int(0, 13)).padStart(2, '0');
  const d = String(int(0, 32)).padStart(2, '0');
  textos.push(int(0, 1) ? `${a}${m}${d}` : `${a}-${m}-${d}`);
}
const fechasTexto = textos.map((s) => [s, err(() => formatDate(s)), err(() => parseArcaDate(s).toISOString())]);

// CUIT y CBU.
const cuits = ['20-12345678-6', '20.123.456.78-6', ' 20 12345678 6 ', '30710158246', '50100000005', '52100000004', '20123456789', '2012345678a', '123', '', '20 12345678 6'];
for (let i = 0; i < 400; i++) cuits.push(`${[20, 23, 24, 27, 30, 33, 34, 50, 51, 55, 10, 99][int(0, 11)]}${String(int(0, 99_999_999)).padStart(8, '0')}${int(0, 9)}`);
const cuit = cuits.map((s) => [s, err(() => validateCuit(s))]);
const cbus = ['0110599500000041817221', ' 0110599-5 00000041817221 ', '0110599600000041817221', '0110599500000041817222', 'short', '011059950000004181722a'];
for (let i = 0; i < 200; i++) cbus.push(Array.from({ length: 22 }, () => int(0, 9)).join(''));
const cbu = cbus.map((s) => [s, err(() => validateCBU(s))]);

// QR: la mayoría válidos; en un tercio, un solo campo inválido.
const qr = [];
const validos = {
  cuit: ['20123456786', '30710158246', '20-12345678-6'],
  ptoVta: [1, 10, 99999],
  tipoCmp: [1, 6, 11, 201],
  nroCmp: [1, 150, 99999999],
  importe: [121, 1.005, 1.015, 9_999_999_999_999.99, -50.255, 0, 0.1, 1234.5],
  moneda: ['PES', 'DOL', '€ab', '<&>', 'a"b', 'X\nY'],
  ctz: [1, 65, 1234.5678905, 1234.5678915, 0.000001, 0.0000015],
  codAut: ['74512345678901', '04512345678901', ' 70417054367476 '],
  tipoDocRec: [80, 96, 99, 0],
  nroDocRec: ['20123456786', '0020', '000', '12345678901234567890', '   '],
  tipoCodAut: ['A', 'E'],
};
const invalidos = {
  cuit: ['20123456789', '123'],
  ptoVta: [0, 100000],
  tipoCmp: [0, 1000],
  nroCmp: [0, 100000000],
  importe: [1e13],
  moneda: ['DOLAR', '', 'AB'],
  ctz: [0, 0.0000001, 1e13, -1],
  codAut: ['123', '7451234567890a'],
  tipoDocRec: [100, -1],
  nroDocRec: ['123456789012345678901', '1.5', '-1', '12 34'],
  tipoCodAut: ['X'],
};
const pick = (a) => a[int(0, a.length - 1)];
for (let i = 0; i < 400; i++) {
  const input = {
    fecha: `${int(2000, 2030)}${String(int(1, 12)).padStart(2, '0')}${String(int(1, 28)).padStart(2, '0')}`,
    cuit: pick(validos.cuit),
    ptoVta: pick(validos.ptoVta),
    tipoCmp: pick(validos.tipoCmp),
    nroCmp: pick(validos.nroCmp),
    importe: int(0, 1) ? pick(validos.importe) : Number((rnd() * 10 ** int(0, 12)).toFixed(int(0, 4))),
    moneda: pick(validos.moneda),
    ctz: int(0, 1) ? pick(validos.ctz) : Number((rnd() * 2000).toFixed(int(0, 8))),
    codAut: pick(validos.codAut),
  };
  if (int(0, 1)) input.tipoDocRec = pick(validos.tipoDocRec);
  if (int(0, 1)) input.nroDocRec = pick(validos.nroDocRec);
  if (int(0, 2) === 0) input.tipoCodAut = pick(validos.tipoCodAut);
  if (i % 3 === 0) {
    const campo = pick(Object.keys(invalidos));
    input[campo] = pick(invalidos[campo]);
  }
  const base = int(0, 4) === 0 ? { baseUrl: 'https://www.afip.gob.ar/fe/qr/' } : undefined;
  qr.push([input, base?.baseUrl ?? '', err(() => generarUrlQR(input, base))]);
}

// Normativa.
const alcanza = [];
for (let i = 0; i < 1000; i++) {
  const total = [10_000_000, 9_999_999.99, 9999.99, 0.1, 10_000][int(0, 4)] * (int(0, 3) === 0 ? rnd() * 3 : 1);
  const cotiz = [1, 1000.000999, 999.999999, 1000, 3][int(0, 4)] * (int(0, 3) === 0 ? rnd() * 3 : 1);
  const tope = [10_000_000, 0.3, 1e12][int(0, 2)];
  alcanza.push([total, cotiz, tope, alcanzaMontoIdentificacion(total, cotiz, tope)]);
}
const sumar = [];
for (let i = 0; i < 300; i++) {
  const ivas = Array.from({ length: int(0, 5) }, () => Number((rnd() * 10000).toFixed(int(0, 4))));
  const tributos = Array.from({ length: int(0, 5) }, () => {
    const t = { importe: Number((rnd() * 1000).toFixed(int(0, 4))) };
    if (int(0, 4) > 0) t.codigo = int(1, 8);
    return t;
  });
  const codigos = int(0, 2) === 0 ? undefined : Array.from({ length: int(0, 3) }, () => int(1, 8));
  sumar.push([ivas, tributos, codigos ?? null, sumarTransparenciaFiscal(ivas, tributos, codigos)]);
}

// Endpoints.
const urls = [
  'https://wsaa.afip.gov.ar/ws/services/LoginCms', 'https://proxy.interno:8443/ws', 'http://localhost:8080/ws',
  'http://127.0.0.1/ws', 'http://127.10.0.3:9000/ws', 'http://[::1]:3000/ws', 'http://wsaa.afip.gov.ar/ws',
  'http://localhost.evil.test/ws', 'http://127.0.0.1.evil.test/ws', 'ftp://example.test/ws', 'file:///etc/passwd',
  'no es una url', '', 'https://user:clave@example.test/ruta?token=x', 'https://user@example.test/ws',
  'HTTPS://WSAA.AFIP.GOV.AR/ws', 'http://LOCALHOST/ws', 'http://example.test:80/ws', 'https://example.test:443/ws',
  'http://example.test:8080/ws', 'mailto:a@b.c',
];
const endpoints = urls.map((u) => [u, err(() => validateEndpoint(u, 'endpoint').href)]);

process.stdout.write(
  `${JSON.stringify({ redondeo, fechas, dias, fechasTexto, cuit, cbu, qr, alcanza, sumar, endpoints })}\n`,
);
