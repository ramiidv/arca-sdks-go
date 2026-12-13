// Package arca tiene la configuración que comparten los SDK de cada web service
// de ARCA: CUIT, certificado, entorno, transporte HTTP y eventos.
//
// No hace falta usarlo solo: cada SDK recibe una configuración que incluye un
// [Config]. Los SDK que usan el mismo certificado pueden compartir el cliente
// de WSAA con Config.WSAA, y así también los tickets de acceso.
package arca
