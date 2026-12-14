// Package arcatest tiene utilidades para testear, sin red, el código que usa
// los SDK de ARCA: un transporte HTTP simulado que graba los pedidos,
// constructores de respuestas SOAP y de WSAA, un storage con un ticket vigente
// y un certificado de prueba. No depende de ningún framework de tests.
//
//	transport := arcatest.NewTransportByMethod(map[string][]arcatest.Reply{
//		"loginCms": {arcatest.XMLReply(arcatest.LoginResponse("TOKEN", time.Now().Add(12*time.Hour)))},
//	})
//	cert, key := arcatest.TestCert()
//	client, err := wsaa.New(wsaa.Config{Cert: cert, Key: key, HTTPClient: transport.Client()})
//	// ...
//	transport.Calls()[0].Method // "loginCms"
package arcatest
