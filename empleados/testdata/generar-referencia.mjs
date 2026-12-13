// Genera referencia-ts.json: resultados de arca-sdks (TypeScript) para los
// tests de paridad de empleados. Se corre a mano, con Node, contra empleados
// compilado de arca-sdks:
//
//   cd arca-sdks/packages/empleados && npx tsc -p tsconfig.build.json --outDir DIR
//   node generar-referencia.mjs DIR > referencia-ts.json
//
// Los casos salen de un generador pseudoaleatorio con semilla fija: el
// resultado es siempre el mismo para el mismo arca-sdks. Los datos son ficticios.
import { pathToFileURL } from 'node:url';
import { join } from 'node:path';

const dir = process.argv[2];
if (!dir) throw new Error('uso: node generar-referencia.mjs DIR_COMPILADO');
const { ArcaEmpleados, serializarRegistro, validateRegistro, DISENO_REGISTRO, CAMPOS_OBLIGATORIOS } = await import(
  pathToFileURL(join(dir, 'index.js')).href
);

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

const MOVIMIENTOS = ['AT', 'BT', 'MR', 'NA', 'NB'];
const CUILES = ['20-12345678-6', '20123456786', '27.11111111.7', '27 11111111 7', '23987654325', '20345678906'];
const CUILES_MALOS = ['20123456787', '30-71234567-1', '2012345678', '201234567861', '2012345678A', '99123456786'];
const digitos = (n) => Array.from({ length: n }, () => int(0, 9)).join('');
const codigo = (n) => digitos(int(1, n));
const fecha = () => `${int(2024, 2027)}-${String(int(1, 12)).padStart(2, '0')}-${String(int(1, 28)).padStart(2, '0')}`;
const TILDE = String.fromCodePoint(0x303); // combinante
const AGUDO = String.fromCodePoint(0x301);
const PUNTO = String.fromCodePoint(0x323);
const ANGSTROM = String.fromCodePoint(0x212b);
const TEXTOS = ['A', 'ab', 'ÑU', 'ñ', `n${TILDE}`, `N${TILDE}u${AGUDO}`, 'ÿ', '9/9', 'a b', ' x', `e${AGUDO}${PUNTO}`];
const RAROS = ['ő', `x${TILDE}`, ANGSTROM, '€', '😀', 'ß', 'ﬁ', 'ệ', 'Σ', 'Ά', '한', '1\t', '\n', String.fromCodePoint(0x85), String.fromCodePoint(0x7f)];
const texto = (n) => {
  const s = p(0.75) ? pick(TEXTOS) : pick(RAROS);
  return p(0.5) ? s : s + digitos(int(0, Math.max(0, n - s.length)));
};
const importe = () =>
  pick([
    () => int(0, 5_000_000),
    () => int(0, 500_000_000) / 100,
    () => int(0, 999_999_999_999_999) / 100,
    () => Number(`${int(0, 9999)}.${digitos(3)}`),
    () => Number(`${int(0, 9_999_999)}.${digitos(3)}`),
    () => pick([0, 0.01, 1.005, 9999999999999.99, 9999999999999.996, 10000000000000, -1, -0.01]),
  ])();

function registro(prob) {
  const r = { movimiento: pick(MOVIMIENTOS), cuil: p(0.97) ? pick(CUILES) : pick(CUILES_MALOS) };
  for (const c of DISENO_REGISTRO.slice(3)) {
    if (!p(prob)) continue;
    if (c.campo === 'retribucion') r.retribucion = importe();
    else if (c.tipo === 'F') r[c.campo] = fecha();
    else if (c.tipo === 'A') r[c.campo] = texto(c.longitud);
    else if (c.campo === 'rectificacion') r[c.campo] = pick(['0', '1', '05', '5', '6', '99']);
    else r[c.campo] = p(0.97) ? codigo(c.longitud) : pick(['-1', '1.5', ' 1', 'A', '٣', digitos(c.longitud + 1)]);
  }
  return r;
}

// Cada opción va con el valor de TypeScript y el nombre del campo en Go.
function formato() {
  const go = { LF: p(0.3), SinFinDeLineaFinal: p(0.3), ASCII: p(0.3), Transliterar: p(0.5), NumericosEnBlanco: p(0.3) };
  const ts = {
    eol: go.LF ? '\n' : '\r\n',
    eolFinal: !go.SinFinDeLineaFinal,
    encoding: go.ASCII ? 'ascii' : 'latin1',
    noRepresentables: go.Transliterar ? 'transliterar' : 'error',
    numericoVacio: go.NumericosEnBlanco ? 'espacios' : 'ceros',
  };
  return { go, ts };
}

const lineas = Array.from({ length: 600 }, () => {
  const r = registro(pick([0.1, 0.3, 0.6]));
  const f = formato();
  try {
    return { r, f: f.go, linea: serializarRegistro(r, f.ts) };
  } catch (e) {
    if (!e.field) throw e;
    return { r, f: f.go, field: e.field, error: e.message, desde: e.desde, hasta: e.hasta };
  }
});

const hoy = '2026-01-15';
const validaciones = Array.from({ length: 400 }, () => {
  const r = registro(pick([0.3, 0.5, 0.9]));
  const f = formato();
  f.ts.noRepresentables = 'transliterar';
  f.go.Transliterar = true;
  try {
    validateRegistro(r, f.ts, { fechaReferencia: hoy });
    return { r, f: f.go };
  } catch (e) {
    if (!e.details) throw e;
    return { r, f: f.go, error: e.message, details: e.details.map((d) => [d.field, d.message]) };
  }
});

const archivos = Array.from({ length: 60 }, () => {
  const f = formato();
  const strict = p(0.5);
  const sr = new ArcaEmpleados({ strict, serializacion: f.ts, fechaReferencia: hoy });
  const registros = [];
  const n = int(1, 4);
  while (registros.length < n) {
    const r = registro(strict ? 0.9 : 0.4);
    try {
      sr.novedad(r);
      registros.push(r);
    } catch (e) {
      if (!e.field) throw e;
    }
  }
  return { registros, f: f.go, soloFormato: !strict, base64: sr.generar().buffer.toString('base64') };
});

const diseno = DISENO_REGISTRO.map((c) => ({
  Nombre: c.campo,
  Descripcion: c.descripcion,
  Desde: c.desde,
  Hasta: c.hasta,
  Tipo: c.tipo,
}));
process.stdout.write(
  `${JSON.stringify({ hoy, diseno, obligatorios: CAMPOS_OBLIGATORIOS, lineas, validaciones, archivos })}\n`,
);
