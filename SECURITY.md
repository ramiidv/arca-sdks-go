# Seguridad

## Versiones con soporte

Mientras el módulo esté en v0, los arreglos de seguridad salen solo en la última versión publicada.

## Qué protege el SDK y qué queda de tu lado

- **Conexiones.** Solo usa `https://` (`http://` únicamente en la propia máquina), verifica los certificados y no sigue redirecciones. Si configurás una URL propia, ese servidor recibe el ticket de acceso.
- **Tickets de acceso.** Duran 12 horas y permiten operar en nombre del contribuyente. `wsaa.NewFileTicketStorage` los guarda sin cifrar, en archivos que solo puede leer tu usuario. En Windows no controla los permisos: elegí un directorio protegido.
- **Clave privada.** El SDK la usa en memoria y no la escribe. Guardala fuera del código, con permisos restringidos o en un gestor de secretos.
- **Registros.** Los eventos y los mensajes de error no incluyen la clave, el token ni el sign, pero pueden traer la CUIT y datos de los comprobantes.

## Cómo reportar una vulnerabilidad

No abras un issue público. Reportala de forma privada desde la pestaña **Security** del repositorio, con **Report a vulnerability**.

Incluí qué paquete y qué versión usás, cómo reproducir el problema y qué impacto tiene. No incluyas certificados, claves privadas, tokens ni CUIT reales: si hacen falta datos de ejemplo, usá datos inventados.

Vas a recibir una respuesta dentro de los 7 días.
