// Package xsdcontract compara los structs de los SDK (ver internal/schema) con
// los tipos del XSD de un WSDL oficial, para detectar elementos con otro
// nombre, en otro orden, que faltan o con otra cardinalidad. Es el port de
// xsd-contract.ts del SDK de TypeScript y se usa solo en los tests.
package xsdcontract
