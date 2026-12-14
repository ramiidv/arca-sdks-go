package fecred_test

import (
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ramiidv/arca-sdks-go/arca"
	"github.com/ramiidv/arca-sdks-go/arcatest"
	"github.com/ramiidv/arca-sdks-go/common"
	"github.com/ramiidv/arca-sdks-go/fecred"
)

const (
	ns        = "http://ar.gob.afip.wsfecred/FECredService/"
	opAceptar = "aceptarFECred"
	opCtas    = "consultarCtasCtes"
	opCtaCte  = "consultarCtaCte"
	opCmp     = "consultarComprobantes"

	cbu          = "2850590940090418135201"
	idFacturaXML = "<CUITEmisor>30712345671</CUITEmisor><codTipoCmp>201</codTipoCmp><ptoVta>3</ptoVta><nroCmp>125</nroCmp>"
	motivosXML   = "<arrayMotivosRechazo><motivoRechazo><codMotivo>1</codMotivo><descMotivo>Motivo</descMotivo>" +
		"<justificacion>Llegó dañada &amp; &lt;rota&gt;</justificacion></motivoRechazo></arrayMotivosRechazo>"
	operacionXML = "<resultado>A</resultado><idCtaCte><codCtaCte>77</codCtaCte></idCtaCte>"
	estadoXML    = "<estado>Modificable</estado><fechaHoraEstado>2026-10-20T10:00:00-03:00</fechaHoraEstado>"
	infoCtaXML   = "<infoCtaCte><codCtaCte>11</codCtaCte><estadoCtaCte>" + estadoXML + "</estadoCtaCte><idFacturaCredito>" + idFacturaXML +
		"</idFacturaCredito><importeTotalFC>1500.50</importeTotalFC><saldo>1500.5</saldo><codMoneda>PES</codMoneda><opcionTransferencia>SCA</opcionTransferencia></infoCtaCte>"
	// comprobanteXML es un comprobante solo con los datos obligatorios.
	comprobanteXML = "<cuitEmisor>30712345671</cuitEmisor><razonSocialEmi>Proveedor SA</razonSocialEmi><codTipoCmp>201</codTipoCmp><ptovta>3</ptovta>" +
		"<nroCmp>125</nroCmp><cuitReceptor>20123456786</cuitReceptor><razonSocialRecep>Cliente SRL</razonSocialRecep><tipoCodAuto>E</tipoCodAuto>" +
		"<codAutorizacion>76123456789012</codAutorizacion><fechaEmision>2026-10-01</fechaEmision><importeTotal>121000.00</importeTotal>" +
		"<codMoneda>PES</codMoneda><cotizacionMoneda>1</cotizacionMoneda><codCtaCte>1234567890</codCtaCte>" +
		"<estado><estado>Recepcionado</estado><fechaHoraEstado>2026-10-02T09:00:00-03:00</fechaHoraEstado></estado>"
	infoAgenteXML = "<infoAgtDptoCltv><fechaInfo>2026-10-05</fechaInfo><ctaAgente><cuitAgente>30500012346</cuitAgente><idCuenta>007</idCuenta></ctaAgente>" +
		"<recibida>S</recibida><fechaLectura>2026-10-07</fechaLectura><fechaRecep>2026-10-06</fechaRecep><aceptada>N</aceptada><motivoRechazo>Cuenta inexistente</motivoRechazo>" +
		"<idPagoAgtDptoCltv>0012</idPagoAgtDptoCltv><CBUAgtDptoCltv>0110599520000001234567</CBUAgtDptoCltv></infoAgtDptoCltv>"
)

var (
	idFactura   = fecred.IDComprobante{CUITEmisor: "30712345671", CodTipoCmp: 201, PtoVta: 3, NroCmp: 125}
	porCodigo   = fecred.IDCtaCte{CodCtaCte: "77"}
	motivos     = []fecred.MotivoRechazo{{CodMotivo: 1, DescMotivo: "Motivo", Justificacion: "Llegó dañada & <rota>"}}
	formas      = []fecred.CodigoDescripcion{{Codigo: 1, Descripcion: "Transferencia"}}
	operacion   = &fecred.Operacion{Resultado: fecred.ResultadoAprobado, IDCtaCte: porCodigo}
	modificable = fecred.CambioEstado[fecred.EstadoCtaCte]{Estado: fecred.CtaCteModificable, FechaHoraEstado: "2026-10-20T10:00:00-03:00"}
	infoCta     = fecred.InfoCtaCte{CodCtaCte: "11", EstadoCtaCte: modificable, IDFacturaCredito: idFactura,
		ImporteTotalFC: 1500.5, Saldo: 1500.5, CodMoneda: "PES", OpcionTransferencia: fecred.TransferenciaSCA}
	infoAgente = fecred.InfoAgente{FechaInfo: "2026-10-05", CtaAgente: fecred.CuentaEnAgente{CUITAgente: "30500012346", IDCuenta: "007"},
		Recibida: true, FechaLectura: "2026-10-07", FechaRecep: "2026-10-06", Aceptada: new(false), MotivoRechazo: "Cuenta inexistente",
		IDPagoAgtDptoCltv: "0012", CBUAgtDptoCltv: "0110599520000001234567"}
)

func comprobante() fecred.Comprobante {
	return fecred.Comprobante{
		CUITEmisor: "30712345671", RazonSocialEmi: "Proveedor SA", CodTipoCmp: 201, PtoVta: 3, NroCmp: 125, CUITReceptor: "20123456786",
		RazonSocialRecep: "Cliente SRL", TipoCodAuto: "E", CodAutorizacion: "76123456789012", FechaEmision: "2026-10-01", ImporteTotal: 121000,
		CodMoneda: "PES", CotizacionMoneda: 1, CodCtaCte: "1234567890",
		Estado: fecred.CambioEstado[fecred.EstadoComprobante]{Estado: fecred.ComprobanteRecepcionado, FechaHoraEstado: "2026-10-02T09:00:00-03:00"},
	}
}

// obs arma un array de observaciones con un ítem.
func obs(array, codigo string) string {
	return "<" + array + "><codigoDescripcion><codigo>" + codigo + "</codigo><descripcion>Obs " + codigo + "</descripcion></codigoDescripcion></" + array + ">"
}

func errores(codigo, msg string) string {
	return "<arrayErrores><codigoDescripcion><codigo>" + codigo + "</codigo><descripcion>" + msg + "</descripcion></codigoDescripcion></arrayErrores>"
}

// respuesta es la de una operación, como la arma FECredService.
func respuesta(method, inner string) arcatest.Reply {
	return arcatest.XMLReply(arcatest.EnvelopeWithHeader("<info><ambiente>Testing - FI1</ambiente></info>",
		"<ns2:"+method+`Response xmlns:ns2="`+ns+`"><algoReturn>`+inner+"</algoReturn></ns2:"+method+"Response>"))
}

func cliente(t *testing.T, replies ...arcatest.Reply) (*fecred.Client, *arcatest.Transport) {
	t.Helper()
	return clienteCon(t, nil, replies...)
}

func clienteCon(t *testing.T, cambio func(*fecred.Config), replies ...arcatest.Reply) (*fecred.Client, *arcatest.Transport) {
	t.Helper()
	tr := arcatest.NewTransport(replies...)
	cert, key := arcatest.TestCert()
	cfg := fecred.Config{Config: arca.Config{CUIT: "20-12345678-6", Cert: cert, Key: key, HTTPClient: tr.Client(),
		TicketStorage: arcatest.FakeTicketStorage{}, Retries: new(0)}}
	if cambio != nil {
		cambio(&cfg)
	}
	c, err := fecred.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c, tr
}

// conReintentos configura 3 reintentos sin espera.
func conReintentos(cfg *fecred.Config) { cfg.Retries, cfg.RetryDelay = new(3), new(time.Duration(0)) }

func cuerpo(r *arcatest.Request) string {
	lineas := strings.Split(r.Body, "\n")
	for i, l := range lineas {
		lineas[i] = strings.TrimSpace(l)
	}
	return strings.Join(lineas, "")
}

func fecha(s string) common.Fecha {
	f, err := common.ParseFecha(s)
	if err != nil {
		panic(err)
	}
	return f
}

func octubre(tipo fecred.TipoFecha) *fecred.FiltroFecha {
	return &fecred.FiltroFecha{Tipo: tipo, Desde: fecha("20261001"), Hasta: fecha("20261031")}
}

func aceptacion() fecred.Aceptacion {
	return fecred.Aceptacion{IDCtaCte: porCodigo, SaldoAceptado: new(100.0), CodMoneda: "PES", CotizacionMonedaUlt: 1}
}

func TestNew(t *testing.T) {
	cert, key := arcatest.TestCert()
	if _, err := fecred.New(fecred.Config{Config: arca.Config{CUIT: "20123456780", Cert: cert, Key: key}}); !errors.Is(err, common.ErrValidation) {
		t.Errorf("CUIT inválida: %v", err)
	}
	const inseguro = "http://example.com"
	_, err := fecred.New(fecred.Config{Config: arca.Config{CUIT: "20123456786", Cert: cert, Key: key}, WSFECREDEndpoint: inseguro})
	if err == nil || !strings.Contains(err.Error(), "wsfecredEndpoint") {
		t.Errorf("endpoint inválido: %v", err)
	}
}

// Cada operación: el pedido completo que se envía y la respuesta decodificada.
func TestOperaciones(t *testing.T) {
	const tabla = "<arrayCodigoDescripcion><codigoDescripcion><codigo>1</codigo><descripcion>Uno</descripcion></codigoDescripcion>" +
		"<codigoDescripcion><codigo>2</codigo><descripcion>Dos</descripcion></codigoDescripcion></arrayCodigoDescripcion>"
	codigos := []fecred.CodigoDescripcion{{Codigo: 1, Descripcion: "Uno"}, {Codigo: 2, Descripcion: "Dos"}}
	const porCodigoXML = "<idCtaCte><codCtaCte>77</codCtaCte></idCtaCte>"
	avisos := fecred.Avisos{Evento: &fecred.CodigoDescripcion{Codigo: 9, Descripcion: "Aviso"}, Observaciones: []fecred.CodigoDescripcion{{Codigo: 7, Descripcion: "Obs 7"}}}
	avisosXML := "<evento><codigo>9</codigo><descripcion>Aviso</descripcion></evento>" + obs("arrayObservaciones", "7")

	for _, x := range []struct {
		op     string
		llamar func(context.Context, *fecred.Client) (any, error)
		pedido string
		inner  string
		want   any
	}{
		{"consultarMontoObligadoRecepcion", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ConsultarMontoObligadoRecepcion(ctx, "30-71234567-1", fecha("20261101"))
		}, "<cuitConsultada>30712345671</cuitConsultada><fechaEmision>2026-11-01</fechaEmision>",
			"<obligado>S</obligado><montoDesde>3958316.00</montoDesde>", &fecred.MontoObligado{Obligado: new(true), MontoDesde: new(3958316.0)}},
		{opCtas, func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ConsultarCtasCtes(ctx, fecred.FiltroCtasCtes{Rol: fecred.RolReceptor, CUITContraparte: "30-71234567-1", Fecha: octubre(fecred.PorEmision),
				EstadoCtaCte: fecred.CtaCteModificable, NroPagina: 2, OpcionTransferencia: fecred.TransferenciaSCA})
		}, "<rolCUITRepresentada>Receptor</rolCUITRepresentada><CUITContraparte>30712345671</CUITContraparte>" +
			"<fecha><tipo>Emision</tipo><desde>2026-10-01</desde><hasta>2026-10-31</hasta></fecha><estadoCtaCte>Modificable</estadoCtaCte>" +
			"<nroPagina>2</nroPagina><opcionTransferencia>SCA</opcionTransferencia>",
			"<arrayInfosCtaCte>" + infoCtaXML + strings.Replace(infoCtaXML, "</saldo>", "</saldo><saldoAceptado>0</saldoAceptado>", 1) +
				"</arrayInfosCtaCte><nroPagina>2</nroPagina><hayMas>S</hayMas>" + avisosXML,
			&fecred.PaginaCtasCtes{CtasCtes: []fecred.InfoCtaCte{infoCta, func() fecred.InfoCtaCte {
				i := infoCta
				i.SaldoAceptado = new(0.0)
				return i
			}()}, NroPagina: 2, HayMas: true, Avisos: avisos}},
		{opCtaCte, func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ConsultarCtaCte(ctx, fecred.IDCtaCte{IDFactura: &idFactura})
		}, "<idCtaCte><idFactura>" + idFacturaXML + "</idFactura></idCtaCte>", avisosXML, &fecred.DetalleCtaCte{Avisos: avisos}},
		{opCmp, func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ConsultarComprobantes(ctx, fecred.FiltroComprobantes{Rol: fecred.RolEmisor, CUITContraparte: "30712345671", CodTipoCmp: 201,
				EstadoCmp: fecred.ComprobanteRecepcionado, Fecha: octubre(fecred.PorVencimientoPago), CodCtaCte: "00123",
				EstadoCtaCte: fecred.CtaCteAceptada, NroPagina: 1})
		}, "<rolCUITRepresentada>Emisor</rolCUITRepresentada><CUITContraparte>30712345671</CUITContraparte><codTipoCmp>201</codTipoCmp><estadoCmp>Recepcionado</estadoCmp>" +
			"<fecha><tipo>VenPago</tipo><desde>2026-10-01</desde><hasta>2026-10-31</hasta></fecha><codCtaCte>00123</codCtaCte><estadoCtaCte>Aceptada</estadoCtaCte><nroPagina>1</nroPagina>",
			"<arrayComprobantes><comprobante>" + comprobanteXML + "</comprobante><comprobante>" + comprobanteXML + "</comprobante></arrayComprobantes><hayMas>N</hayMas>",
			&fecred.PaginaComprobantes{Comprobantes: []fecred.Comprobante{comprobante(), comprobante()}}},
		{"consultarHistorialEstadosComprobante", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ConsultarHistorialEstadosComprobante(ctx, idFactura)
		}, "<idComprobante>" + idFacturaXML + "</idComprobante>",
			"<idComprobante>" + idFacturaXML + "</idComprobante><arrayHistorialEstados><estadoHistorico><estado>Aceptado</estado>" +
				"<fechaHoraEstado>2026-10-05T00:00:00-03:00</fechaHoraEstado></estadoHistorico></arrayHistorialEstados>",
			&fecred.HistorialComprobante{IDComprobante: idFactura, Estados: []fecred.CambioEstado[fecred.EstadoComprobante]{
				{Estado: fecred.ComprobanteAceptado, FechaHoraEstado: "2026-10-05T00:00:00-03:00"}}}},
		{"consultarHistorialEstadosCtaCte", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ConsultarHistorialEstadosCtaCte(ctx, porCodigo)
		}, porCodigoXML, porCodigoXML + "<arrayHistorialEstados><estadoHistorico>" + estadoXML + "</estadoHistorico><estadoHistorico>" +
			strings.Replace(estadoXML, "Modificable", "Aceptada", 1) + "</estadoHistorico></arrayHistorialEstados>",
			&fecred.HistorialCtaCte{IDCtaCte: porCodigo, Estados: []fecred.CambioEstado[fecred.EstadoCtaCte]{
				modificable, {Estado: fecred.CtaCteAceptada, FechaHoraEstado: modificable.FechaHoraEstado}}}},
		{"obtenerRemitos", func(ctx context.Context, c *fecred.Client) (any, error) { return c.ObtenerRemitos(ctx, idFactura) },
			"<idComprobante>" + idFacturaXML + "</idComprobante>", "<arrayIdsRemitos><idsComprobantes>" + idFacturaXML + "</idsComprobantes></arrayIdsRemitos>",
			[]fecred.IDComprobante{idFactura}},
		{opAceptar, func(ctx context.Context, c *fecred.Client) (any, error) {
			nota := idFactura
			nota.CodTipoCmp = 203
			return c.AceptarFECred(ctx, fecred.Aceptacion{
				IDCtaCte: porCodigo, ConfirmarNotasDC: []fecred.ConfirmacionNota{{Acepta: false, IDNota: nota}, {Acepta: true, IDNota: idFactura}},
				FormasCancelacion: formas,
				Retenciones:       []fecred.Retencion{{CodTipo: 2, Importe: 500.555, Porcentaje: 3}, {CodTipo: 3, Porcentaje: 0.01, DescMotivo: "IIBB"}},
				AjustesOperacion:  []fecred.AjusteOperacion{{Codigo: 1, Importe: -10}}, TipoCancelacion: fecred.CancelacionParcial,
				ImporteCancelado: 120000, ImporteTotalRetPesos: 500.555, ImporteEmbargoPesos: 0.125, SaldoAceptado: new(120500.0),
				CodMoneda: "DOL", CotizacionMonedaUlt: 1000.5, InformaCBU: new(true), CBUComprador: cbu,
			})
		}, porCodigoXML + "<arrayConfirmarNotasDC><confirmarNota><acepta>N</acepta><idNota>" + strings.Replace(idFacturaXML, "201", "203", 1) +
			"</idNota></confirmarNota><confirmarNota><acepta>S</acepta><idNota>" + idFacturaXML + "</idNota></confirmarNota></arrayConfirmarNotasDC>" +
			"<arrayFormasCancelacion><codigoDescripcion><codigo>1</codigo><descripcion>Transferencia</descripcion></codigoDescripcion></arrayFormasCancelacion>" +
			"<arrayRetenciones><retencion><codTipo>2</codTipo><importe>500.56</importe><porcentaje>3.00</porcentaje></retencion>" +
			"<retencion><codTipo>3</codTipo><importe>0.00</importe><porcentaje>0.01</porcentaje><descMotivo>IIBB</descMotivo></retencion></arrayRetenciones>" +
			"<arrayAjustesOperacion><ajuste><codigo>1</codigo><importe>-10.00</importe></ajuste></arrayAjustesOperacion><tipoCancelacion>PAR</tipoCancelacion>" +
			"<importeCancelado>120000.00</importeCancelado><importeTotalRetPesos>500.56</importeTotalRetPesos><importeEmbargoPesos>0.12</importeEmbargoPesos>" +
			"<saldoAceptado>120500.00</saldoAceptado><codMoneda>DOL</codMoneda><cotizacionMonedaUlt>1000.500000</cotizacionMonedaUlt><informaCBU>S</informaCBU><CBUComprador>" + cbu + "</CBUComprador>",
			operacionXML, operacion},
		{"rechazarFECred", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.RechazarFECred(ctx, porCodigo, motivos)
		},
			porCodigoXML + motivosXML, strings.Replace(operacionXML, "A", "O", 1) + avisosXML,
			&fecred.Operacion{Resultado: fecred.ResultadoObservado, IDCtaCte: porCodigo, Avisos: avisos}},
		{"informarCancelacionTotalFECred", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.InformarCancelacionTotalFECred(ctx, porCodigo, 1500.5, formas)
		}, porCodigoXML + "<arrayFormasCancelacion><codigoDescripcion><codigo>1</codigo><descripcion>Transferencia</descripcion></codigoDescripcion></arrayFormasCancelacion>" +
			"<importeCancelacion>1500.50</importeCancelacion>", operacionXML, operacion},
		{"rechazarNotaDC", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.RechazarNotaDC(ctx, idFactura, motivos)
		},
			"<idComprobante>" + idFacturaXML + "</idComprobante>" + motivosXML, "<idComprobante>" + idFacturaXML + "</idComprobante><resultado>O</resultado>" + obs("arrayObservaciones", "5"),
			&fecred.OperacionNota{IDComprobante: idFactura, Resultado: fecred.ResultadoObservado, Avisos: fecred.Avisos{Observaciones: []fecred.CodigoDescripcion{{Codigo: 5, Descripcion: "Obs 5"}}}}},
		{"modificarOpcionTransferencia", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ModificarOpcionTransferencia(ctx, porCodigo, fecred.TransferenciaADC)
		}, porCodigoXML + "<opcionTransferencia>ADC</opcionTransferencia>", operacionXML, operacion},
		{"informarFacturaAgtDptoCltv", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.InformarFacturaAgtDptoCltv(ctx, porCodigo, fecred.CuentaEnAgente{CUITAgente: "30-50001234-6", RazonSocialAgente: "X", IDCuenta: "007", Denominacion: "Cuenta"})
		}, porCodigoXML + "<ctaAgente><cuitAgente>30500012346</cuitAgente><razonSocialAgente>X</razonSocialAgente><idCuenta>007</idCuenta><denominacion>Cuenta</denominacion></ctaAgente>",
			operacionXML, operacion},
		{"consultarCuentasEnAgtDptoCltv", func(ctx context.Context, c *fecred.Client) (any, error) { return c.ConsultarCuentasEnAgtDptoCltv(ctx) },
			"", "<arrayCuentasEnAgente><cuentaEnAgente><cuitAgente>30500012346</cuitAgente><idCuenta>007</idCuenta></cuentaEnAgente></arrayCuentasEnAgente>" + obs("arrayObservacion", "7"),
			&fecred.CuentasEnAgente{Cuentas: []fecred.CuentaEnAgente{infoAgente.CtaAgente}, Observaciones: avisos.Observaciones}},
		{"consultarFacturasAgtDptoCltv", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ConsultarFacturasAgtDptoCltv(ctx, fecred.FiltroFacturasAgente{IDCtaCte: &porCodigo, Fecha: octubre(fecred.PorInformeAgente)})
		}, porCodigoXML + "<filtroFecha><tipo>InfoAgDptoCltv</tipo><desde>2026-10-01</desde><hasta>2026-10-31</hasta></filtroFecha>",
			"<arrayFacturasAgtDptoCltv><facturaInformada><idFactura>" + idFacturaXML + "</idFactura>" + infoAgenteXML + "</facturaInformada></arrayFacturasAgtDptoCltv>",
			&fecred.FacturasAgente{Facturas: []fecred.FacturaInformada{{IDFactura: idFactura, InfoAgtDptoCltv: infoAgente}}}},
		{"consultarFacturasAgtDptoCltv", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ConsultarFacturasAgtDptoCltv(ctx, fecred.FiltroFacturasAgente{})
		}, "", "", &fecred.FacturasAgente{}},
		{"consultarTiposRetenciones", func(ctx context.Context, c *fecred.Client) (any, error) { return c.ConsultarTiposRetenciones(ctx) },
			"", "<arrayTiposRetenciones><tipoRetencion><codigoJurisdiccion>901</codigoJurisdiccion><descripcionJurisdiccion>CABA</descripcionJurisdiccion>" +
				"<porcentajeRetencion>2.5</porcentajeRetencion></tipoRetencion></arrayTiposRetenciones>",
			[]fecred.TipoRetencion{{CodigoJurisdiccion: 901, DescripcionJurisdiccion: "CABA", PorcentajeRetencion: 2.5}}},
		{"consultarTiposFormasCancelacion", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ConsultarTiposFormasCancelacion(ctx)
		}, "", tabla, codigos},
		{"consultarTiposMotivosRechazo", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ConsultarTiposMotivosRechazo(ctx)
		}, "", tabla, codigos},
		{"consultarTiposAjustesOperacion", func(ctx context.Context, c *fecred.Client) (any, error) {
			return c.ConsultarTiposAjustesOperacion(ctx)
		}, "", tabla, codigos},
	} {
		t.Run(x.op, func(t *testing.T) {
			c, tr := cliente(t, respuesta(x.op, x.inner), arcatest.StatusReply(500, "", nil))
			got, err := x.llamar(t.Context(), c)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, x.want) {
				t.Errorf("respuesta = %+v\nse esperaba %+v", got, x.want)
			}
			r := tr.Calls()[0]
			want := "<ser:" + x.op + `Request xmlns:ser="` + ns + `"><authRequest><token>TOKEN</token><sign>SIGN</sign><cuitRepresentada>20123456786</cuitRepresentada></authRequest>` +
				x.pedido + "</ser:" + x.op + "Request>"
			if r.URL != "https://fwshomo.afip.gob.ar/wsfecred/FECredService" || r.SOAPAction != ns+x.op || !strings.Contains(cuerpo(r), want) {
				t.Errorf("%s %s\n%s\nse esperaba\n%s", r.URL, r.SOAPAction, cuerpo(r), want)
			}

			// Las que modifican algo en ARCA quedan inciertas; las consultas, no.
			_, err = x.llamar(t.Context(), c)
			consulta := strings.HasPrefix(x.op, "consultar") || strings.HasPrefix(x.op, "obtener")
			if e, ok := errors.AsType[*common.SoapError](err); !ok {
				t.Errorf("HTTP 500: %v", err)
			} else if !consulta && (!e.Uncertain || !fecred.EsIncierto(err)) {
				t.Errorf("HTTP 500: no es incierto: %v", err)
			}
		})
	}
}

// Una emisión se envía una sola vez, aunque haya reintentos configurados.
func TestReintentos(t *testing.T) {
	ctx := t.Context()
	for op, llamar := range map[string]func(*fecred.Client) error{
		opAceptar:        func(c *fecred.Client) error { _, err := c.AceptarFECred(ctx, aceptacion()); return err },
		"rechazarFECred": func(c *fecred.Client) error { _, err := c.RechazarFECred(ctx, porCodigo, motivos); return err },
		"informarCancelacionTotalFECred": func(c *fecred.Client) error {
			_, err := c.InformarCancelacionTotalFECred(ctx, porCodigo, 1, formas)
			return err
		},
		"rechazarNotaDC": func(c *fecred.Client) error { _, err := c.RechazarNotaDC(ctx, idFactura, motivos); return err },
		"modificarOpcionTransferencia": func(c *fecred.Client) error {
			_, err := c.ModificarOpcionTransferencia(ctx, porCodigo, fecred.TransferenciaSCA)
			return err
		},
		"informarFacturaAgtDptoCltv": func(c *fecred.Client) error {
			_, err := c.InformarFacturaAgtDptoCltv(ctx, porCodigo, infoAgente.CtaAgente)
			return err
		},
	} {
		for nombre, falla := range map[string]arcatest.Reply{"503": arcatest.StatusReply(503, "", nil), "corte": arcatest.ErrorReply(io.ErrUnexpectedEOF), "timeout": arcatest.HangReply()} {
			c, tr := clienteCon(t, func(cfg *fecred.Config) { conReintentos(cfg); cfg.Timeout = 20 * time.Millisecond }, falla, respuesta(op, operacionXML))
			if err := llamar(c); !errors.Is(err, common.ErrSoap) || !fecred.EsIncierto(err) || len(tr.Calls()) != 1 {
				t.Errorf("%s, %s: %v con %d pedidos", op, nombre, err, len(tr.Calls()))
			}
		}
	}
	c, tr := clienteCon(t, conReintentos, arcatest.StatusReply(503, "", nil), respuesta(opCtas, ""))
	if _, err := c.ConsultarCtasCtes(ctx, fecred.FiltroCtasCtes{Rol: fecred.RolEmisor}); err != nil || len(tr.Calls()) != 2 {
		t.Errorf("una consulta se reintenta: %v con %d pedidos", err, len(tr.Calls()))
	}
	// Si el pedido no llegó a salir, no es incierto.
	c, _ = cliente(t, arcatest.RefusedReply())
	if _, err := c.AceptarFECred(ctx, aceptacion()); !errors.Is(err, common.ErrSoap) || fecred.EsIncierto(err) {
		t.Errorf("sin conexión: %v", err)
	}
}

func TestStatus(t *testing.T) {
	const servidores = "<appserver>OK</appserver><authserver>OK</authserver><dbserver>OK</dbserver>"
	c, tr := clienteCon(t, func(cfg *fecred.Config) { cfg.Production = true },
		respuesta("dummy", servidores), respuesta("dummy", "<appserver>OK</appserver>"), arcatest.StatusReply(500, "", nil))
	if s := c.Status(t.Context()); !s.OK() {
		t.Errorf("Status = %+v", s)
	}
	r := tr.Calls()[0]
	if b := cuerpo(r); r.URL != "https://serviciosjava.afip.gob.ar/wsfecred/FECredService" || r.SOAPAction != ns+"dummy" ||
		!strings.Contains(b, "<soapenv:Body></soapenv:Body>") && !strings.Contains(b, "<soapenv:Body/>") {
		t.Errorf("pedido: %s %s\n%s", r.URL, r.SOAPAction, b)
	}
	if s := c.Status(t.Context()); s.OK() || !errors.Is(s.Err, common.ErrResponse) {
		t.Errorf("respuesta incompleta: %+v", s)
	}
	if s := c.Status(t.Context()); s.OK() || !errors.Is(s.Err, common.ErrSoap) {
		t.Errorf("caído: %+v", s)
	}
}

func TestCuentaCorriente(t *testing.T) {
	const cabecera = "<codCtaCte>1234567890</codCtaCte><estadoCtaCte>" + estadoXML + "</estadoCtaCte><factura>" + comprobanteXML + "</factura>"
	nota := comprobante()
	nota.CodTipoCmp, nota.EsAnulacion, nota.EsPostAceptacion, nota.IDComprobanteAsociado = 203, new(true), new(false), &idFactura
	notaXML := strings.NewReplacer("<codTipoCmp>201", "<codTipoCmp>203", "<codCtaCte>",
		"<esAnulacion>S</esAnulacion><esPostAceptacion>N</esPostAceptacion><idComprobanteAsociado>"+idFacturaXML+"</idComprobanteAsociado><codCtaCte>").Replace(comprobanteXML)
	c, _ := cliente(t,
		respuesta(opCtaCte, "<ctaCte>"+cabecera+"<arrayNotasDCAsociadas><comprobante>"+notaXML+"</comprobante></arrayNotasDCAsociadas>"+
			"<arrayFormasCancelacion><codigoDescripcion><codigo>1</codigo><descripcion>Transferencia</descripcion></codigoDescripcion></arrayFormasCancelacion>"+
			"<arrayRetenciones><retencion><codTipo>2</codTipo><importe>500</importe><porcentaje>3</porcentaje><descMotivo>IIBB</descMotivo></retencion>"+
			"<retencion><codTipo>4</codTipo><importe>0.50</importe><porcentaje>0.25</porcentaje></retencion></arrayRetenciones>"+
			"<arrayAjustesOperacion><ajuste><codigo>1</codigo><importe>-100.50</importe></ajuste></arrayAjustesOperacion><importeInicial>121000</importeInicial>"+
			"<importeTotalNotasDC>2000</importeTotalNotasDC><importeCancelado>10</importeCancelado><importeTotalRetPesos>500.50</importeTotalRetPesos>"+
			"<importeEmbargoPesos>20</importeEmbargoPesos><saldoAceptado>0</saldoAceptado><saldo>118399.50</saldo><codMoneda>PES</codMoneda><cotizacionMonedaUlt>1</cotizacionMonedaUlt></ctaCte>"),
		respuesta(opCtaCte, "<ctaCte>"+cabecera+"<importeInicial>1</importeInicial><saldo>1</saldo><codMoneda>DOL</codMoneda><cotizacionMonedaUlt>1000.123456</cotizacionMonedaUlt></ctaCte>"))
	for i, want := range []fecred.CuentaCorriente{{
		NotasDCAsociadas: []fecred.Comprobante{nota}, FormasCancelacion: formas,
		Retenciones:      []fecred.Retencion{{CodTipo: 2, Importe: 500, Porcentaje: 3, DescMotivo: "IIBB"}, {CodTipo: 4, Importe: 0.5, Porcentaje: 0.25}},
		AjustesOperacion: []fecred.AjusteOperacion{{Codigo: 1, Importe: -100.5}}, ImporteInicial: 121000, ImporteTotalNotasDC: 2000, ImporteCancelado: 10,
		ImporteTotalRetPesos: 500.5, ImporteEmbargoPesos: 20, SaldoAceptado: new(0.0), Saldo: 118399.5, CodMoneda: "PES", CotizacionMonedaUlt: 1,
	}, {ImporteInicial: 1, Saldo: 1, CodMoneda: "DOL", CotizacionMonedaUlt: 1000.123456}} {
		want.CodCtaCte, want.EstadoCtaCte, want.Factura = "1234567890", modificable, comprobante()
		if r, err := c.ConsultarCtaCte(t.Context(), porCodigo); err != nil || !reflect.DeepEqual(r.CtaCte, &want) {
			t.Errorf("%d: %+v, %v\nse esperaba %+v", i, r, err, want)
		}
	}
}

func TestComprobante(t *testing.T) {
	completo := comprobante()
	completo.FechaPuestaDispo, completo.FechaVenPago, completo.FechaVenAcep = "2026-10-02", "2026-11-30", "2026-11-01"
	completo.CBUEmisor, completo.AliasEmisor = cbu, "mi.alias"
	completo.ReferenciasComerciales = []string{"OC 0001", "0002"}
	completo.SubtotalesIVA = []fecred.SubtotalIVA{{Codigo: 5, BaseImponible: 100000, Importe: 21000}}
	completo.OtrosTributos = []fecred.OtroTributo{{Codigo: 99, Detalle: "Tasa", BaseImponible: 1, Importe: 2}}
	completo.Items = []fecred.Item{{Orden: 1, UnidadesMtx: 2, CodigoMtx: "0779123456789", Codigo: "0012", Descripcion: "100", CodNomMercosur: "01.1", Cantidad: 1.5,
		CodigoUnidadMedida: 7, PrecioUnitario: 3.5, ImporteBonificacion: 0.5, CodigoCondicionIVA: 5, ImporteIVA: 1.75, ImporteItem: 10.1}}
	completo.DatosGenerales, completo.DatosComerciales, completo.LeyendaComercial = "generales", "comerciales", "leyenda"
	completo.TipoAcep, completo.FechaHoraAcep, completo.MotivosRechazo = fecred.AceptacionTacita, "2026-10-03T00:00:00-03:00", motivos
	completo.OpcionTransferencia = fecred.TransferenciaSCA
	completo.InfoTransferencia = &fecred.InfoTransferencia{InfoSCA: &fecred.InfoSCA{FechaAceptacionFactura: "2026-10-03", InformaCBUReceptor: true,
		CBUReceptor: "0110599520000001234567", CBUValidada: new(false), FechaLecturaSCA: "2026-10-04T00:00:00-03:00"}}
	completoXML := comprobanteXML + "<fechaPuestaDispo>2026-10-02</fechaPuestaDispo><fechaVenPago>2026-11-30</fechaVenPago><fechaVenAcep>2026-11-01</fechaVenAcep><CBUEmisor>" + cbu +
		"</CBUEmisor><AliasEmisor>mi.alias</AliasEmisor><referenciasComerciales><texto>OC 0001</texto><texto>0002</texto></referenciasComerciales>" +
		"<arraySubtotalesIVA><subtotalIVA><codigo>5</codigo><baseImponible>100000</baseImponible><importe>21000</importe></subtotalIVA></arraySubtotalesIVA>" +
		"<arrayOtrosTributos><otroTributo><codigo>99</codigo><detalle>Tasa</detalle><baseImponible>1</baseImponible><importe>2</importe></otroTributo></arrayOtrosTributos>" +
		"<arrayItems><item><orden>1</orden><unidadesMtx>2</unidadesMtx><codigoMtx>0779123456789</codigoMtx><codigo>0012</codigo><descripcion>100</descripcion>" +
		"<codNomMercosur>01.1</codNomMercosur><cantidad>1.500</cantidad><codigoUnidadMedida>7</codigoUnidadMedida><precioUnitario>3.50</precioUnitario><importeBonificacion>0.5</importeBonificacion>" +
		"<codigoCondicionIVA>5</codigoCondicionIVA><importeIVA>1.75</importeIVA><importeItem>10.10</importeItem></item></arrayItems>" +
		"<datosGenerales>generales</datosGenerales><datosComerciales>comerciales</datosComerciales><leyendaComercial>leyenda</leyendaComercial>" +
		"<tipoAcep>Tacita</tipoAcep><fechaHoraAcep>2026-10-03T00:00:00-03:00</fechaHoraAcep>" + motivosXML + "<opcionTransferencia>SCA</opcionTransferencia>" +
		"<infoTransferencia><infoSCA><fechaAceptacionFactura>2026-10-03</fechaAceptacionFactura><informaCBUReceptor>S</informaCBUReceptor>" +
		"<CBUReceptor>0110599520000001234567</CBUReceptor><CBUValidada>N</CBUValidada><fechaLecturaSCA>2026-10-04T00:00:00-03:00</fechaLecturaSCA></infoSCA></infoTransferencia>"

	// Un valor que no es de los conocidos se devuelve tal cual.
	nuevo := comprobante()
	nuevo.TipoCodAuto, nuevo.Estado.Estado, nuevo.TipoAcep, nuevo.OpcionTransferencia = "Z", "Otro", "Ficta", "ABC"
	nuevo.InfoTransferencia = &fecred.InfoTransferencia{InfoAgtDptoCltv: &infoAgente}
	nuevoXML := strings.NewReplacer(">E<", ">Z<", ">Recepcionado<", ">Otro<").Replace(comprobanteXML) +
		"<tipoAcep>Ficta</tipoAcep><opcionTransferencia>ABC</opcionTransferencia><infoTransferencia>" + infoAgenteXML + "</infoTransferencia>"

	for inner, want := range map[string]fecred.Comprobante{completoXML: completo, nuevoXML: nuevo} {
		c, _ := cliente(t, respuesta(opCmp, "<arrayComprobantes><comprobante>"+inner+"</comprobante></arrayComprobantes>"))
		r, err := c.ConsultarComprobantes(t.Context(), fecred.FiltroComprobantes{Rol: fecred.RolReceptor})
		if err != nil || !reflect.DeepEqual(r.Comprobantes, []fecred.Comprobante{want}) {
			t.Errorf("%+v, %v\nse esperaba %+v", r, err, want)
		}
	}
	c, _ := cliente(t, respuesta(opCtas, "<arrayInfosCtaCte>"+strings.NewReplacer("SCA", "XYZ", "Modificable", "Nuevo").Replace(infoCtaXML)+"</arrayInfosCtaCte>"))
	if r, err := c.ConsultarCtasCtes(t.Context(), fecred.FiltroCtasCtes{Rol: fecred.RolEmisor}); err != nil || r.CtasCtes[0].OpcionTransferencia != "XYZ" || r.CtasCtes[0].EstadoCtaCte.Estado != "Nuevo" {
		t.Errorf("valores nuevos: %+v, %v", r, err)
	}
}

// ARCA nombra el array de observaciones de dos maneras: se leen las dos en todas
// las operaciones.
func TestObservaciones(t *testing.T) {
	const a, b = "arrayObservaciones", "arrayObservacion"
	for inner, want := range map[string][]fecred.CodigoDescripcion{
		obs(a, "1"):                  {{Codigo: 1, Descripcion: "Obs 1"}},
		obs(b, "2"):                  {{Codigo: 2, Descripcion: "Obs 2"}},
		obs(b, "2") + obs(a, "1"):    {{Codigo: 1, Descripcion: "Obs 1"}, {Codigo: 2, Descripcion: "Obs 2"}},
		obs(a, "1") + "<" + b + "/>": {{Codigo: 1, Descripcion: "Obs 1"}},
		"":                           nil,
	} {
		c, _ := cliente(t, respuesta(opCtaCte, inner), respuesta("consultarMontoObligadoRecepcion", inner), respuesta("consultarCuentasEnAgtDptoCltv", inner))
		if r, err := c.ConsultarCtaCte(t.Context(), porCodigo); err != nil || r.CtaCte != nil || !reflect.DeepEqual(r.Observaciones, want) {
			t.Errorf("%s: %+v, %v", inner, r, err)
		}
		if r, err := c.ConsultarMontoObligadoRecepcion(t.Context(), "30712345671", fecha("20261101")); err != nil || r.Obligado != nil || r.MontoDesde != nil || !reflect.DeepEqual(r.Observaciones, want) {
			t.Errorf("%s: %+v, %v", inner, r, err)
		}
		if r, err := c.ConsultarCuentasEnAgtDptoCltv(t.Context()); err != nil || !reflect.DeepEqual(r.Observaciones, want) {
			t.Errorf("%s: %+v, %v", inner, r, err)
		}
	}
}
