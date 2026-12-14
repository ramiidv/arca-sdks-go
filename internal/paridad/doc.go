// Command paridad controla que el módulo cubra la misma funcionalidad que el
// SDK de TypeScript, según testdata/paridad.json:
//
//   - los WSDL y XSD de testdata/wsdl son iguales, byte a byte, a los de TS;
//   - cada operación de cada WSDL está implementada en los dos, o excluida con
//     su motivo;
//   - todos los WSDL de TS están en un servicio o en la lista de pendientes.
//
// Uso, desde la raíz del módulo, con un checkout de arca-sdks en DIR:
//
//	go run ./internal/paridad -ts DIR
//
// Termina con 1 si hay diferencias. testdata/REF tiene el commit de arca-sdks
// contra el que compara cada PR.
package main
