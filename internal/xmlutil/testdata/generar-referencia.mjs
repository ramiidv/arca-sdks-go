// Genera referencia-ts.json: cómo parsea y cómo arma el XML el SDK de
// TypeScript (fast-xml-parser con sus opciones), para los tests de paridad de
// internal/xmlutil. Se corre a mano con Node contra common compilado de
// arca-sdks, con node_modules de arca-sdks al alcance:
//
//   cd arca-sdks/packages/common && npx tsc -p tsconfig.build.json --outDir DIR
//   node generar-referencia.mjs DIR > referencia-ts.json
//
// Los casos salen de un generador pseudoaleatorio con semilla fija.
import { pathToFileURL } from 'node:url';
import { join } from 'node:path';
import { XMLParser } from 'fast-xml-parser';

const dir = process.argv[2];
if (!dir) throw new Error('uso: node generar-referencia.mjs DIR_COMPILADO');
const { parseXml, buildXml, soapCall } = await import(pathToFileURL(join(dir, 'soap-client.js')).href);

// Las mismas opciones que soapResponseParser y soapResponseTextParser de
// soap-client.ts (no se exportan). Más abajo se comparan con soapCall.
const OPTS = {
  ignoreAttributes: false,
  attributeNamePrefix: '@_',
  textNodeName: '#text',
  parseTagValue: true,
  trimValues: true,
  htmlEntities: true,
  numberParseOptions: { hex: false, leadingZeros: false, skipLike: /^\d{8,}$/ },
  removeNSPrefix: true,
};
const stripNum = new XMLParser(OPTS);
const stripText = new XMLParser({ ...OPTS, parseTagValue: false });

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

const run = (fn) => {
  try {
    const v = fn();
    delete v['?xml'];
    return { ok: v };
  } catch {
    return { error: true };
  }
};

const fijos = [
  '<a>&aacute;&nbsp;&euro;&foo;&#243;&#x1F600;&#0;&#xD800;&#x7;&#9;&#-5;&#x110000;&amp</a>',
  '<a>&nbsp;x&nbsp;</a>', '<a> &#32;5 </a>', '<a><b>1</b>', '<a><b>1</c></a>', '<a b="1>', '<a>x</a><b>y</b>',
  '<a>1<b/>2</a>', '<a>  <b> x </b>  </a>', '<a><![CDATA[ <hola> ]]></a>', '<a><![CDATA[]]></a>',
  '<a>x<![CDATA[ 5 ]]>y</a>', '<a><![CDATA[007]]></a>', '<a><!-- c -->x</a>', '<a>x<!-- c -->y</a>',
  '<a b=1>x</a>', '<a b>x</a>', '<a>x & y</a>', '<a>x < y</a>', '<a xmlns:p="u"><p:b p:c="1">2</p:b><b>3</b></a>',
  '<?xml version="1.0"?><a>1</a>', '<?xml version="1.1"?><a>&#x7;</a>', '<a>007</a>', '<a> 12 </a>', '<a>0x10</a>',
  '<a>true</a>', '<a> false </a>', '<a>1e3</a>', '<a>-0</a>', '<a>.5</a>', '<a>5.</a>', '<a>+5</a>', '<a>1.50</a>',
  '<a>123456789</a>', '<a>1234567.89</a>', '<a>Infinity</a>', '<a>1e400</a>', '<a>0.1e1</a>', '<a>00.5</a>',
  '<a>0.0000001</a>', '<a x="  y &amp; z  " x2=\'q\'>t</a>', '<a x="1" x="2"/>', '<a\tb="1"\t/>', '<a/>',
  '<a></a>', '<a b="1"/>', '<a b="1"></a>', '<a xmlns="u"/>', '<s:a xmlns:s="u" s:b="1" xsi:nil="true"/>',
  '<a:b:c>1</a:b:c>', 'texto<a>1</a>resto', '</a><b>1</b>', '<a>x</a></a>y', '<a>\r\n  1\r\n</a>',
  '<a><b>1</b><c>2</c><b>3</b></a>', '<a><b/><b/></a>', '<a><b>x</b>t</a>', '<a> <![CDATA[x]]> </a>',
  '<a><!-- sin cerrar </a>', '<a><![CDATA[ sin cerrar </a>', '<?pi sin cerrar <a/>', '<a>1</a', '<a><b c="x/>"/></a>',
  '<a>&lt;b&gt;</a>', '<a>&#x3C;&#60;</a>', '<a>&#xd;</a>', '<a>&#x20;</a>', '<a>&#X41;&#065;&# 66;</a>',
  '<a>&123456789012345678901234567890123;</a>', '<a>&apos;&quot;</a>', '<a>\u00a07\u00a0</a>', '<a>\u3000x\ufeff</a>', '<a b="\u00a01\u00a0">\u2028</a>', '<a>\u200b5</a>', '<Envelope><Body><r>1</r></Body></Envelope>',
];

// XML al azar: nombres con y sin prefijo, atributos, textos con espacios,
// entidades y números, CDATA, comentarios y etiquetas mal cerradas.
const nombres = ['a', 'b', 'c', 'ns:a', 'ns2:b', 'x:c', 'item', 'Err', 'return'];
const textos = ['', ' ', '7', '007', ' 1.50 ', '1E3', '-3', '20111111112', 'hola', 'a&amp;b', '&nbsp;9',
  '&#243;', 'true', '0', '  x  y  ', '&euro;', '.5', '1e-7', '12345678', '9999999', '0.1', '-0', '+2'];
const attrs = () => {
  let s = '';
  for (let i = int(0, 2); i > 0; i--) {
    const n = pick(['id', 'xmlns', 'xmlns:ns', 'xsi:nil', 'p:q', 'x']);
    const q = pick(['"', "'"]);
    s += ` ${n}=${q}${pick(['1', ' 2 ', 'true', 'u&amp;v', ''])}${q}`;
  }
  return s;
};
function elem(depth) {
  const n = pick(nombres);
  const r = rnd();
  if (r < 0.15) return `<${n}${attrs()}/>`;
  let body = '';
  if (depth > 3 || r < 0.5) {
    body = pick(textos);
    if (rnd() < 0.1) body = `<![CDATA[${pick(textos)}]]>`;
  } else {
    for (let i = int(1, 4); i > 0; i--) {
      body += elem(depth + 1);
      if (rnd() < 0.15) body += pick(textos);
      if (rnd() < 0.05) body += '<!-- comentario -->';
    }
  }
  const close = rnd() < 0.03 ? pick(nombres) : n;
  return `<${n}${attrs()}>${body}</${close}>`;
}
const casos = [...fijos];
for (let i = 0; i < 800; i++) casos.push(elem(0));

const parse = casos.map((xml) => ({
  xml,
  num: run(() => parseXml(xml)),
  text: run(() => parseXml(xml, { parseNumbers: false })),
  numStrip: run(() => stripNum.parse(xml)),
  textStrip: run(() => stripText.parse(xml)),
}));

// Comprueba que las opciones copiadas dan lo mismo que soapCall.
const env = (x) =>
  `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body>${x}</soapenv:Body></soapenv:Envelope>`;
for (const c of parse.slice(fijos.length, fijos.length + 200)) {
  for (const parseNumbers of [true, false]) {
    const fetch = async () => new Response(env(c.xml), { status: 200 });
    const got = await soapCall('https://example.test/ws', '<x/>', { fetch, retries: 0, parseNumbers }).catch(() => undefined);
    if (!got) continue;
    const want = (parseNumbers ? stripNum : stripText).parse(env(c.xml));
    if (JSON.stringify(got) !== JSON.stringify(want)) throw new Error(`soapCall difiere de las opciones copiadas: ${c.xml}`);
  }
}

// Armado: árboles ordenados [nombre, atributos, texto | hijos]; los hijos con
// el mismo nombre van seguidos (en TS son un array).
function arbol(depth) {
  const name = pick(['a', 'b', 'ser:m', 'año', 'x-y.z_1', 'Item']);
  const at = [];
  if (rnd() < 0.3) at.push(['id', pick(['1', 'a"b', "c'd", '<&>'])]);
  if (rnd() < 0.1) at.push(['xmlns:ser', 'urn:x']);
  if (depth > 2 || rnd() < 0.4) return [name, at, pick(['', 'x', '0', 'a<b&c', "'\"", '  esp  ', 'a\nb', 'ñ'])];
  const kids = [];
  const used = new Set();
  for (let i = int(0, 4); i > 0; i--) {
    const k = arbol(depth + 1);
    if (used.has(k[0])) continue;
    used.add(k[0]);
    kids.push(k);
    if (rnd() < 0.3) kids.push([k[0], [], pick(['1', 'y'])]);
  }
  return [name, at, kids];
}
function toObject(kids) {
  const o = {};
  for (const [n, at, body] of kids) {
    let v = typeof body === 'string' ? body : toObject(body);
    if (at.length) {
      if (typeof v === 'string') v = v === '' ? {} : { '#text': v };
      for (const [k, val] of at) v[`@_${k}`] = val;
    }
    if (n in o) {
      if (!Array.isArray(o[n])) o[n] = [o[n]];
      o[n].push(v);
    } else {
      o[n] = v;
    }
  }
  return o;
}
const build = [];
for (let i = 0; i < 400; i++) {
  const t = arbol(0);
  build.push({ tree: t, xml: buildXml(toObject([t])) });
}

process.stdout.write(JSON.stringify({ parse, build }) + '\n');
