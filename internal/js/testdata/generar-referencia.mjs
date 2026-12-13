// Genera referencia-ts.json: Number(s) y String(n) de JavaScript para los
// tests de paridad de internal/js. Se corre a mano con Node:
//
//   node generar-referencia.mjs > referencia-ts.json
//
// Los casos salen de un generador pseudoaleatorio con semilla fija.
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

// Un número como texto: lo devuelve como string porque JSON no admite NaN ni Infinity.
const num = (n) => (Number.isNaN(n) ? 'NaN' : n === Infinity ? 'Infinity' : n === -Infinity ? '-Infinity' : Object.is(n, -0) ? '-0' : n);

const fijos = [
  '', ' ', '0', '-0', '+0', '00', '007', '1.50', '.5', '5.', '.', '+', '-', 'e5', '1e', '1e+', '1e-7', '1E3',
  '0x10', '0X1f', '-0x10', '0o17', '0b101', '0x', '0b2', '0x1fffffffffffffffff', 'Infinity', '+Infinity',
  '-Infinity', 'infinity', 'inf', 'NaN', '1_000', '1,5', ' 12 ', '\u00a012\u3000', '\ufeff7', '1e400', '-1e400',
  '1e-400', '12345678901234567890', '0.1e1', '00.5', '0.000001', '0.0000001', '123456789012345678901234',
  '9007199254740993', '1.7976931348623157e308', '5e-324', '2.5e-324', '0x1p3', '1d', '1f', '١٢', 'abc',
];
const number = fijos.map((s) => ({ s, n: num(Number(s)) }));
for (let i = 0; i < 3000; i++) {
  const sign = pick(['', '', '-', '+', ' ']);
  const zeros = '0'.repeat(int(0, 2));
  const ent = String(int(0, 10 ** int(0, 9)));
  const frac = rnd() < 0.5 ? '' : '.' + String(int(0, 10 ** int(0, 6))).padStart(int(0, 6), '0');
  const exp = rnd() < 0.7 ? '' : pick(['e', 'E']) + pick(['', '+', '-']) + int(0, 330);
  const pad = rnd() < 0.2 ? pick([' ', '\t', '\n', '\u00a0']) : '';
  const s = pad + sign + zeros + ent + frac + exp + pad;
  number.push({ s, n: num(Number(s)) });
}

// String(n): extremos, potencias de 10 y valores al azar en todo el rango.
const valores = [0, 1, -1, 0.1, 0.2, 0.3, 1e21, 1e-7, 1e-6, 123e-20, 1.5e300, -1e21, 2 ** 53, 2 ** 53 + 2, 5e-324,
  1.7976931348623157e308, 999999999999999900000, 0.000001234, 100, 1e20, 123456789.123456789];
for (let e = -30; e <= 30; e++) valores.push(10 ** e, 1.5 * 10 ** e, -7.25 * 10 ** e);
const buf = new DataView(new ArrayBuffer(8));
for (let i = 0; i < 3000; i++) {
  if (rnd() < 0.5) {
    buf.setUint32(0, Math.floor(rnd() * 2 ** 32));
    buf.setUint32(4, Math.floor(rnd() * 2 ** 32));
    const v = buf.getFloat64(0);
    if (Number.isFinite(v)) valores.push(v);
  } else {
    valores.push((rnd() - 0.5) * 10 ** int(-12, 25));
  }
}
const string = valores.map((v) => {
  buf.setFloat64(0, v);
  return { bits: buf.getBigUint64(0).toString(16).padStart(16, '0'), s: String(v) };
});

// Largo UTF-16 y JSON.stringify de strings.
const textos = ['', 'Peña', '😀', 'a😀b', 'año ñandú', '\u0000\u001f"\\', '<>&', '\u2028\u2029', 'tab\tnl\n'];
const len16 = textos.map((s) => ({ s, n: s.length, q: JSON.stringify(s) }));

// toFixed(d): empates exactos (0.25, 2.5), valores grandes y al azar.
const fixedVals = [0, -0, 0.25, 2.5, -2.5, 0.5, 1.5, 1.005, 1.045, 0.125, 1e21, -1e21, 9.999e20, 1e-10, 123.456,
  2 ** 53, 2 ** 60 + 2 ** 8, 4503599627370495.5, 1e15 + 0.25, -0.001, 5e-324];
for (let i = 0; i < 500; i++) fixedVals.push((rnd() - 0.5) * 10 ** int(-6, 22));
for (let i = 0; i < 100; i++) fixedVals.push(int(-1e6, 1e6) / 8);
const toFixed = [];
for (const v of fixedVals) {
  buf.setFloat64(0, v);
  const bits = buf.getBigUint64(0).toString(16).padStart(16, '0');
  for (const d of [0, 1, 2, 3, int(4, 20)]) toFixed.push({ bits, d, s: v.toFixed(d) });
}

process.stdout.write(JSON.stringify({ number, string, len16, toFixed }) + '\n');
