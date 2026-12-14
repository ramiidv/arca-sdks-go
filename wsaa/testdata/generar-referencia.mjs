// Genera las claves de prueba y referencia-ts.json (TRA, CMS, keys de storage
// y datos del certificado) con el SDK de TypeScript, para los tests de
// paridad de wsaa. Se corre a mano con Node contra common compilado de
// arca-sdks, con node_modules de arca-sdks al alcance:
//
//   cd arca-sdks/packages/common && npx tsc -p tsconfig.build.json --outDir DIR
//   node generar-referencia.mjs DIR SALIDA
//
// Las claves PKCS#8 encriptadas con openssl se generan aparte (ver
// generar-claves.sh). Las claves son solo para tests: no sirven en ARCA.
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';
import forge from 'node-forge';

const [dir, out] = process.argv.slice(2);
if (!dir || !out) throw new Error('uso: node generar-referencia.mjs DIR_COMPILADO DIR_SALIDA');
const { WsaaClient, certificateInfo } = await import(pathToFileURL(join(dir, 'index.js')).href);

function makeCert(keys, serial, subject, issuer) {
  const cert = forge.pki.createCertificate();
  cert.publicKey = keys.publicKey;
  cert.serialNumber = serial;
  cert.validity.notBefore = new Date('2026-01-01T00:00:00Z');
  cert.validity.notAfter = new Date('2036-01-01T00:00:00Z');
  cert.setSubject(subject);
  cert.setIssuer(issuer);
  cert.sign(keys.privateKey, forge.md.sha256.create());
  return forge.pki.certificateToPem(cert);
}

const write = (name, text) => writeFileSync(join(out, name), text);

const keys = forge.pki.rsa.generateKeyPair(1024);
const test = [{ name: 'commonName', value: 'test' }];
const cert = makeCert(keys, '01', test, test);
const key = forge.pki.privateKeyToPem(keys.privateKey);
write('cert.pem', cert);
write('key.pem', key);
write('key-pkcs8.pem', forge.pki.privateKeyInfoToPem(forge.pki.wrapRsaPrivateKey(forge.pki.privateKeyToAsn1(keys.privateKey))));
write('key-enc-aes128.pem', forge.pki.encryptRsaPrivateKey(keys.privateKey, 'secreto', { algorithm: 'aes128' }));
write('key-enc-3des.pem', forge.pki.encryptRsaPrivateKey(keys.privateKey, 'secreto', { algorithm: '3des' }));
write('key-enc-legacy.pem', forge.pki.encryptRsaPrivateKey(keys.privateKey, 'secreto', { legacy: true, algorithm: 'aes128' }));
write('key-enc-legacy-3des.pem', forge.pki.encryptRsaPrivateKey(keys.privateKey, 'secreto', { legacy: true, algorithm: '3des' }));
write('otra-key.pem', forge.pki.privateKeyToPem(forge.pki.rsa.generateKeyPair(1024).privateKey));

const arcaKeys = forge.pki.rsa.generateKeyPair(1024);
const arcaCert = makeCert(
  arcaKeys,
  '00f0',
  [{ name: 'commonName', value: 'miapp' }, { name: 'serialNumber', value: 'CUIT 20123456786' }],
  [{ name: 'commonName', value: 'Computadores Test' }, { name: 'organizationName', value: 'AFIP' }, { name: 'countryName', value: 'AR' }],
);
write('arca-cert.pem', arcaCert);
write('arca-key.pem', forge.pki.privateKeyToPem(arcaKeys.privateKey));

// TRA y CMS con el reloj fijo. uniqueId sale al azar: se guarda el que tocó.
const casos = [];
for (const [c, k, fecha] of [
  [cert, key, '2026-11-01T12:34:56.789Z'],
  [arcaCert, forge.pki.privateKeyToPem(arcaKeys.privateKey), '2049-12-31T23:59:59.999Z'],
  [cert, key, '2050-01-01T00:00:00.000Z'],
]) {
  const client = new WsaaClient({ cert: c, key: k });
  client.now = () => new Date(fecha);
  const tra = client.createTRA('wsfe');
  casos.push({ now: fecha, uniqueId: Number(/<uniqueId>(\d+)</.exec(tra)[1]), tra, cms: client.signTRA(tra) });
}

const endpoints = [undefined, 'https://wsaa.afip.gov.ar/ws/services/LoginCms', 'https://wsaa.example.com/ws/services/LoginCms'];
const ticketKeys = endpoints.map((endpoint) => ({
  endpoint: endpoint ?? '',
  key: new WsaaClient({ cert, key, endpoint }).ticketKey('wsfe'),
}));

const info = (pem) => {
  const i = certificateInfo(pem);
  return { ...i, notBefore: i.notBefore.toISOString(), notAfter: i.notAfter.toISOString() };
};

write('referencia-ts.json', JSON.stringify({ casos, ticketKeys, info: [info(cert), info(arcaCert)] }, null, 1) + '\n');
