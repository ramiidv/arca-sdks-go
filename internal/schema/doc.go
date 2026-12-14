// Package schema codifica los requests y decodifica las respuestas a partir de
// las etiquetas de los structs, con las mismas reglas que el XSD de cada
// servicio. Es el port de schema.ts del SDK de TypeScript: los mismos
// controles, el mismo redondeo y los mismos mensajes de error.
//
// Cada campo exportado es un elemento, en el orden del struct (el de la
// xsd:sequence). La etiqueta xml da el nombre del elemento; "contenedor>item"
// es una lista dentro de un contenedor. La etiqueta arca lleva las opciones,
// separadas por comas:
//
//	str, int, id, dec=N, double, bool, siNo, cuit, fecha, fecha8, fechaHora, base64
//	    el tipo, si no alcanza con el de Go: string es str, los enteros son
//	    int, bool es bool, time.Time es fechaHora, un struct es un objeto y un
//	    tipo con EncodeArca/DecodeArca es un escalar propio. float64 necesita
//	    dec=N (decimal redondeado mitad al par) o double; common.Fecha
//	    necesita fecha (AAAA-MM-DD), fecha8 (AAAAMMDD) o fechaHora (las 00:00
//	    de Argentina).
//	sinZona   una fechaHora que se envía sin zona horaria (la hora de Argentina).
//	opt       en requests, el campo puede faltar (nil, o el valor cero).
//	req       en respuestas, el elemento tiene que venir y no puede estar vacío.
//	choice    el struct es un xsd:choice: en un request va exactamente una
//	          opción; en una respuesta, al menos una. Sus campos son opt.
//	api=x     el nombre del campo en los errores, si no es el del XML.
//	min=, max=, minEx   rango de un número (minEx: el mínimo no se incluye).
//	minLen=, maxLen=    largo de un string, en unidades UTF-16.
//	values=A|B          valores permitidos de un string o un entero. En una cuit,
//	          los que se admiten además de una CUIT válida.
//	millis              en requests, la fechaHora se escribe con milisegundos.
//	noVacio             el string tiene que tener algo que no sea espacio.
//	pattern=re, msg=m   expresión regular y el mensaje si no se cumple.
//	minItems=, maxItems= cantidad de elementos de una lista (minItems: 1 por
//	          defecto).
//
// Un valor con comas va entre comillas simples; dos comillas simples
// seguidas son una comilla dentro del valor. Por ejemplo:
//
//	pattern='^\d{1,3}$',msg='letras, números y guiones'
//
// Los campos de un struct embebido sin etiquetas van en su lugar, como si
// fueran del struct que lo contiene: sirve para los tipos que en el XSD
// extienden a otro.
//
// Las reglas se leen una vez por tipo. Una etiqueta inválida es un error de
// programación: Encode y Decode lo devuelven con el prefijo "schema: ".
package schema
