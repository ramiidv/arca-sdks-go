// Genera referencia-ts.json: cómo valida, codifica y decodifica cada escalar
// el schema del SDK de TypeScript, para los tests de paridad de
// internal/schema. Se corre a mano con Node contra common compilado de
// arca-sdks:
//
//   cd arca-sdks/packages/common && npx tsc -p tsconfig.build.json --outDir DIR
//   node generar-referencia.mjs DIR > referencia-ts.json
//
// Los casos salen de un generador pseudoaleatorio con semilla fija.
import { pathToFileURL } from 'node:url';
import { join } from 'node:path';

const dir = process.argv[2];
if (!dir) throw new Error('uso: node generar-referencia.mjs DIR_COMPILADO');
const s = await import(pathToFileURL(join(dir, 'schema.js')).href);

let seed = 20261212;
const rnd = () => {
  seed |= 0;
  seed = (seed + 0x6d2b79f5) | 0;
  let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};
const int = (a, b) => a + Math.floor(rnd() * (b - a + 1));
const pick = (arr) => arr[int(0, arr.length - 1)];
const buf = new DataView(new ArrayBuffer(8));
const bits = (v) => {
  buf.setFloat64(0, v);
  return buf.getBigUint64(0).toString(16).padStart(16, '0');
};

// Los mismos schemas que los structs de paridad_test.go (por nombre).
const SCHEMAS = {
  str: s.str({ minLen: 2, maxLen: 5 }),
  values: s.str({ values: ['A', 'BB'] }),
  noVacio: s.nonEmptyStr({ max: 4 }),
  pattern: s.str({ pattern: /^\d{2}-\d{3}$/ }),
  int: s.int(0, 100, true),
  int2: s.int(-5, 5),
  id: s.id(),
  dec2: s.dec(2, 0, 1000),
  dec0: s.dec(0),
  dec4: s.dec(4, -10, 10, true),
  dec6: s.dec(6),
  double: s.double(0),
  cuit: s.cuit(),
  date: s.date(),
  date8: s.date8(),
  datetime: s.datetime(),
  bool: s.bool(),
  siNo: s.siNo(),
};

const encodeOne = (name, v) => {
  try {
    const out = s.encodeRequest({ a: v }, { a: SCHEMAS[name] }, 't');
    return { out: String(out.a) };
  } catch (e) {
    return { err: e.message };
  }
};

const decodeOne = (name, text) => {
  try {
    const out = s.decodeResponse({ a: text }, { a: SCHEMAS[name] }, 'r');
    return out.a === undefined ? { absent: true } : { out: String(out.a) };
  } catch (e) {
    return { err: e.message };
  }
};

const letras = ['a', 'Z', '0', '9', ' ', 'ñ', '😀', ' ', '　', '\t', '\n', '\u0001', '\u001f', '￿', '-', '.'];
const randStr = (max) => Array.from({ length: int(0, max) }, () => pick(letras)).join('');
const digits = (n) => Array.from({ length: n }, () => String(int(0, 9))).join('');
const randFloat = () =>
  pick([
    () => (rnd() - 0.5) * 10 ** int(-8, 6),
    () => int(-100000, 100000) / pick([1, 2, 4, 8, 100, 200, 1000, 2000]),
    () => int(-2000, 2000) / 1000 + pick([0, 0.005, 0.0005, 0.00005, 0.0000005]),
    () => pick([0, -0, 1e21, -1e21, 1e-7, 10, 9.99999, 1000.004, 1000.005, 1000.006, 1e300, 5e-324]),
  ])();
const randDateTime = () => {
  const p = (n, w) => String(n).padStart(w, '0');
  let v = `${p(int(0, 2030), 4)}-${p(int(0, 13), 2)}-${p(int(0, 32), 2)}T${p(int(0, 25), 2)}:${p(int(0, 61), 2)}:${p(int(0, 61), 2)}`;
  if (rnd() < 0.3) v += '.' + digits(int(0, 4));
  if (rnd() < 0.6) v += pick(['Z', `${pick(['+', '-'])}${p(int(0, 25), 2)}:${p(int(0, 61), 2)}`, 'z', '-03']);
  if (rnd() < 0.05) v = v.slice(0, int(0, v.length));
  return v;
};
const randDate = () =>
  pick([
    () => `${digits(4)}${String(int(0, 13)).padStart(2, '0')}${String(int(0, 32)).padStart(2, '0')}`,
    () => `20${digits(2)}-${String(int(0, 13)).padStart(2, '0')}-${String(int(0, 32)).padStart(2, '0')}`,
    () => randStr(10),
    () => pick(['20240229', '20230229', '2026-02-29', '2028-02-29', '00000101', '99991231', ' 20260101']),
  ])();
const randCuit = () =>
  pick([
    () => `20${digits(8)}${int(0, 9)}`,
    () => `${pick(['20', '23', '24', '27', '30', '33', '34', '50', '55'])}-${digits(8)}-${int(0, 9)}`,
    () => pick(['20123456786', '20-12345678-6', '30-71234567-1', '20 12345678 6', '2012345678', 'abc']),
  ])();
const randNumText = () =>
  pick([
    () => String(int(-1000, 1000)),
    () => String(randFloat()),
    () => pick(['', ' ', '0x10', '1e3', ' 12 ', '1_0', 'abc', 'Infinity', '-0', '007', '1.', '.5', '1e400', '9007199254740993', ' 7']),
    () => (rnd() < 0.5 ? '-' : '') + digits(int(1, 12)) + (rnd() < 0.5 ? '.' + digits(int(1, 4)) : ''),
  ])();

const encode = [];
const decode = [];
const add = (name, kind, v) => encode.push({ schema: name, kind, in: kind === 'float' ? bits(v) : v, ...encodeOne(name, v) });

// Bordes fijos: límites de rango, espacios de JS y offsets extremos.
for (const v of [0, 1, 100, 101, -1]) add('int', 'int', v);
for (const v of [-5, -6, 5, 6]) add('int2', 'int', v);
for (const v of [-10, -9.99995, -9.99994, 10, 10.00004, 10.00005]) add('dec4', 'float', v);
for (const v of [0, -0, -0.004, -0.005, -0.006, 1000.004, 1000.005]) add('dec2', 'float', v);
for (const v of ['\ufeff', '\u0085', '\u180e', '\u200b', '\u2028', '\u00a0\u00a0', ' x ', '']) add('noVacio', 'string', v);
for (const v of ['2026-11-01T10:00:00+23:59', '2026-11-01T10:00:00+24:00', '2026-11-01T10:00:00-23:60',
  '2026-11-01T24:00:00', '2026-11-01T24:00:00.0000', '2026-11-01T24:00:00.0001', '2026-11-01T24:01:00',
  '2026-11-01T23:59:59.999999999999Z', '2026-11-01T10:00:00.', '2026-11-01T10:00:00.Z']) add('datetime', 'string', v);

for (let i = 0; i < 200; i++) {
  for (const n of ['str', 'values', 'noVacio', 'pattern']) {
    add(n, 'string', n === 'pattern' && rnd() < 0.5 ? `${digits(2)}-${digits(int(2, 4))}` : n === 'values' ? pick(['A', 'BB', 'a', '', 'B']) : randStr(7));
  }
  add('int', 'int', pick([int(-3, 103), 2 ** 53, 2 ** 53 - 1, -(2 ** 53)]));
  add('int2', 'int', int(-8, 8));
  add('id', 'string', pick([digits(int(0, 20)), '0'.repeat(int(1, 3)), randStr(5), `0${digits(5)}`]));
  for (const n of ['dec2', 'dec0', 'dec4', 'dec6', 'double']) add(n, 'float', randFloat());
  add('cuit', 'string', randCuit());
  add('date', 'string', randDate());
  add('date8', 'string', randDate());
  add('datetime', 'string', randDateTime());
  add('bool', 'bool', rnd() < 0.5);
  add('siNo', 'bool', rnd() < 0.5);

  for (const n of ['int', 'dec2', 'double']) {
    const text = randNumText();
    decode.push({ schema: n, text, ...decodeOne(n, text) });
  }
  const t = pick(['S', 'N', 'true', 'false', '1', '0', '', 's', 'TRUE', 'x']);
  for (const n of ['bool', 'siNo']) decode.push({ schema: n, text: t, ...decodeOne(n, t) });
  const v = pick(['A', 'BB', '', 'C', ' A']);
  decode.push({ schema: 'values', text: v, ...decodeOne('values', v) });
}
process.stdout.write(JSON.stringify({ encode, decode }) + '\n');
