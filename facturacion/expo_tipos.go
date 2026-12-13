package facturacion

import "github.com/ramiidv/arca-sdks-go/common"

// PermisoExpo es un permiso de embarque.
type PermisoExpo struct {
	ID string `xml:"Id_permiso" arca:"minLen=1,api=idPermiso"`
	// Pais es el código del país de destino de la mercadería.
	Pais int `xml:"Dst_merc" arca:"min=0,req,api=dstMerc"`
}

// AsociadoExpo es un comprobante asociado a uno de exportación.
type AsociadoExpo struct {
	CbteTipo CbteTipo `xml:"Cbte_tipo" arca:"min=1,req,api=cbteTipo"`
	PtoVta   int      `xml:"Cbte_punto_vta" arca:"min=1,req,api=cbtePuntoVta"`
	CbteNro  int64    `xml:"Cbte_nro" arca:"min=1,req,api=cbteNro"`
	// CUIT es la del emisor del comprobante asociado.
	CUIT int64 `xml:"Cbte_cuit" arca:"min=1,req,api=cbteCuit"`
}

// ItemExpo es un renglón de un comprobante de exportación.
type ItemExpo struct {
	// Codigo es el del producto (opcional).
	Codigo      string `xml:"Pro_codigo" arca:"opt,api=codigo"`
	Descripcion string `xml:"Pro_ds" arca:"api=descripcion"`
	// Cantidad es 0 en las unidades que van sin cantidad
	// ([UnidadSinCantidad], [UnidadSena] y [UnidadBonificacion]).
	Cantidad float64 `xml:"Pro_qty" arca:"dec=6,req,api=cantidad"`
	// Unidad es el código de la unidad de medida (ver
	// [Client.UnidadesMedidaExpo]).
	Unidad         int     `xml:"Pro_umed" arca:"req,api=unidad"`
	PrecioUnitario float64 `xml:"Pro_precio_uni" arca:"dec=6,req,api=precioUnitario"`
	// Bonificacion es un descuento sobre el total del renglón.
	Bonificacion float64 `xml:"Pro_bonificacion" arca:"dec=6,req,api=bonificacion"`
	// Total es el del renglón. [Client.FacturarExpo] lo calcula, salvo en las
	// unidades sin cantidad: solo en ellas se informa. En una [SolicitudExpo] va
	// siempre.
	Total float64 `xml:"Pro_total_item" arca:"dec=2,req,api=total"`
}

// SolicitudExpo son los datos de un comprobante de exportación tal como van en
// FEXAuthorize (ClsFEXRequest). Para emitir sin armarlo a mano, ver
// [Client.FacturarExpo].
type SolicitudExpo struct {
	// ID identifica el pedido: es único por CUIT (ver [Client.UltimoIDExpo]).
	ID        int64        `xml:"Id" arca:"min=1,api=id"`
	FechaCbte common.Fecha `xml:"Fecha_cbte" arca:"fecha8,api=fechaCbte"`
	CbteTipo  CbteTipo     `xml:"Cbte_Tipo" arca:"min=1,api=cbteTipo"`
	PuntoVta  int          `xml:"Punto_vta" arca:"min=1,api=puntoVta"`
	CbteNro   int64        `xml:"Cbte_nro" arca:"min=1,api=cbteNro"`
	TipoExpo  TipoExpo     `xml:"Tipo_expo" arca:"min=1,api=tipoExpo"`
	// PermisoExistente es "S" o "N" en una Factura E de bienes. En el resto va
	// vacío (validación 1720), y se envía así.
	PermisoExistente string        `xml:"Permiso_existente" arca:"api=permisoExistente"`
	Permisos         []PermisoExpo `xml:"Permisos>Permiso" arca:"opt,api=permisos"`
	// DstCmp es el código del país de destino.
	DstCmp  int    `xml:"Dst_cmp" arca:"api=dstCmp"`
	Cliente string `xml:"Cliente" arca:"api=cliente"`
	// CUITPaisCliente es 0 si el cliente se identifica con IDImpositivo
	// (validación 1580).
	CUITPaisCliente  int64   `xml:"Cuit_pais_cliente" arca:"min=0,api=cuitPaisCliente"`
	DomicilioCliente string  `xml:"Domicilio_cliente" arca:"api=domicilioCliente"`
	IDImpositivo     string  `xml:"Id_impositivo" arca:"opt,api=idImpositivo"`
	MonedaID         string  `xml:"Moneda_Id" arca:"api=monedaId"`
	MonedaCtz        float64 `xml:"Moneda_ctz" arca:"dec=6,opt,api=monedaCtz"`
	CanMisMonExt     string  `xml:"CanMisMonExt" arca:"opt,api=canMisMonExt"`
	ObsComerciales   string  `xml:"Obs_comerciales" arca:"opt,api=obsComerciales"`
	ImpTotal         float64 `xml:"Imp_total" arca:"dec=2,api=impTotal"`
	Obs              string  `xml:"Obs" arca:"opt,api=obs"`

	CmpsAsoc    []AsociadoExpo `xml:"Cmps_asoc>Cmp_asoc" arca:"opt,api=cmpsAsoc"`
	FormaPago   string         `xml:"Forma_pago" arca:"opt,api=formaPago"`
	Incoterms   string         `xml:"Incoterms" arca:"opt,api=incoterms"`
	IncotermsDs string         `xml:"Incoterms_Ds" arca:"opt,api=incotermsDs"`
	IdiomaCbte  Idioma         `xml:"Idioma_cbte" arca:"min=1,api=idiomaCbte"`
	Items       []ItemExpo     `xml:"Items>Item" arca:"opt,api=items"`
	Opcionales  []Opcional     `xml:"Opcionales>Opcional" arca:"opt,api=opcionales"`
	// FechaPago va solo en las facturas (validación 1673).
	FechaPago   common.Fecha `xml:"Fecha_pago" arca:"fecha8,opt,api=fechaPago"`
	Actividades []Actividad  `xml:"Actividades>Actividad" arca:"opt,api=actividades"`
}

// RespuestaExpo es la respuesta de FEXAuthorize.
type RespuestaExpo struct {
	ID       int64    `xml:"Id" arca:"req,api=id"`
	CUIT     int64    `xml:"Cuit" arca:"int,req,api=cuit"`
	CbteTipo CbteTipo `xml:"Cbte_tipo" arca:"req,api=cbteTipo"`
	PuntoVta int      `xml:"Punto_vta" arca:"req,api=puntoVta"`
	CbteNro  int64    `xml:"Cbte_nro" arca:"req,api=cbteNro"`
	CAE      string   `xml:"Cae" arca:"api=cae"`
	// FchVencCAE es el vencimiento del CAE (YYYYMMDD).
	FchVencCAE string `xml:"Fch_venc_Cae" arca:"api=fchVencCae"`
	FchCbte    string `xml:"Fch_cbte" arca:"api=fchCbte"`
	// Resultado es "A" (aprobado) o "R" (rechazado).
	Resultado string `xml:"Resultado" arca:"api=resultado"`
	// Reproceso es "S" si ARCA ya tenía el mismo ID y devolvió la respuesta
	// original.
	Reproceso  string `xml:"Reproceso" arca:"api=reproceso"`
	MotivosObs string `xml:"Motivos_Obs" arca:"api=motivosObs"`
	// Eventos son avisos generales de ARCA: no afectan el resultado.
	Eventos []Mensaje `xml:"-"`
}

// ComprobanteExpoConsultado son los datos de un comprobante de exportación que
// tiene ARCA (FEXGetCMP). Las fechas son textos YYYYMMDD, vacíos si no vinieron.
type ComprobanteExpoConsultado struct {
	ID               int64          `xml:"Id" arca:"req,api=id"`
	FechaCbte        string         `xml:"Fecha_cbte" arca:"api=fechaCbte"`
	CbteTipo         CbteTipo       `xml:"Cbte_tipo" arca:"req,api=cbteTipo"`
	PuntoVta         int            `xml:"Punto_vta" arca:"req,api=puntoVta"`
	CbteNro          int64          `xml:"Cbte_nro" arca:"req,api=cbteNro"`
	TipoExpo         TipoExpo       `xml:"Tipo_expo" arca:"req,api=tipoExpo"`
	PermisoExistente string         `xml:"Permiso_existente" arca:"api=permisoExistente"`
	Permisos         []PermisoExpo  `xml:"Permisos>Permiso" arca:"api=permisos"`
	DstCmp           int            `xml:"Dst_cmp" arca:"req,api=dstCmp"`
	Cliente          string         `xml:"Cliente" arca:"api=cliente"`
	CUITPaisCliente  int64          `xml:"Cuit_pais_cliente" arca:"req,api=cuitPaisCliente"`
	DomicilioCliente string         `xml:"Domicilio_cliente" arca:"api=domicilioCliente"`
	IDImpositivo     string         `xml:"Id_impositivo" arca:"api=idImpositivo"`
	MonedaID         string         `xml:"Moneda_Id" arca:"api=monedaId"`
	MonedaCtz        float64        `xml:"Moneda_ctz" arca:"double,req,api=monedaCtz"`
	CanMisMonExt     string         `xml:"CanMisMonExt" arca:"api=canMisMonExt"`
	ObsComerciales   string         `xml:"Obs_comerciales" arca:"api=obsComerciales"`
	ImpTotal         float64        `xml:"Imp_total" arca:"double,req,api=impTotal"`
	Obs              string         `xml:"Obs" arca:"api=obs"`
	CmpsAsoc         []AsociadoExpo `xml:"Cmps_asoc>Cmp_asoc" arca:"api=cmpsAsoc"`
	FormaPago        string         `xml:"Forma_pago" arca:"api=formaPago"`
	Incoterms        string         `xml:"Incoterms" arca:"api=incoterms"`
	IncotermsDs      string         `xml:"Incoterms_Ds" arca:"api=incotermsDs"`
	IdiomaCbte       Idioma         `xml:"Idioma_cbte" arca:"req,api=idiomaCbte"`
	Items            []ItemExpo     `xml:"Items>Item" arca:"api=items"`
	FechaCbteCAE     string         `xml:"Fecha_cbte_cae" arca:"api=fechaCbteCae"`
	FchVencCAE       string         `xml:"Fch_venc_Cae" arca:"api=fchVencCae"`
	CAE              string         `xml:"Cae" arca:"api=cae"`
	Resultado        string         `xml:"Resultado" arca:"api=resultado"`
	MotivosObs       string         `xml:"Motivos_Obs" arca:"api=motivosObs"`
	Opcionales       []Opcional     `xml:"Opcionales>Opcional" arca:"api=opcionales"`
	FechaPago        string         `xml:"Fecha_pago" arca:"api=fechaPago"`
	Actividades      []Actividad    `xml:"Actividades>Actividad" arca:"api=actividades"`
	// Eventos son avisos generales de ARCA.
	Eventos []Mensaje `xml:"-"`
}

// Incoterm es una cláusula de venta. Las fechas de vigencia son textos YYYYMMDD
// (o "NULL").
type Incoterm struct {
	ID       string `xml:"Inc_Id" arca:"req,api=incId"`
	Desc     string `xml:"Inc_Ds" arca:"api=incDs"`
	FchDesde string `xml:"Inc_vig_desde" arca:"api=incVigDesde"`
	FchHasta string `xml:"Inc_vig_hasta" arca:"api=incVigHasta"`
}

// CUITPais es la CUIT genérica de un país, para personas físicas o jurídicas
// según la descripción.
type CUITPais struct {
	CUIT int64  `xml:"DST_CUIT" arca:"req,api=dstCuit"`
	Desc string `xml:"DST_Ds" arca:"api=dstDs"`
}

// MonedaCotizada es una moneda con su cotización.
type MonedaCotizada struct {
	ID         string  `xml:"Mon_Id" arca:"req,api=monId"`
	Desc       string  `xml:"Mon_Ds" arca:"api=monDs"`
	Cotizacion float64 `xml:"Mon_ctz" arca:"double,api=monCtz"`
	// Fecha es la de la cotización (YYYYMMDD).
	Fecha string `xml:"Fecha_ctz" arca:"api=fechaCtz"`
}

// PuntoVentaExpo es un punto de venta habilitado para exportación.
type PuntoVentaExpo struct {
	Nro int `xml:"Pve_Nro" arca:"req,api=pveNro"`
	// Bloqueado es "S" o "N".
	Bloqueado string `xml:"Pve_Bloqueado" arca:"api=pveBloqueado"`
	FchBaja   string `xml:"Pve_FchBaja" arca:"api=pveFchBaja"`
}

// Requests de WSFEX, sin Auth.

// ultimoExpoReq va dentro de Auth.
type ultimoExpoReq struct {
	PtoVta   int      `xml:"Pto_venta" arca:"min=1,api=ptoVenta"`
	CbteTipo CbteTipo `xml:"Cbte_Tipo" arca:"min=1,api=cbteTipo"`
}

type getCmpExpo struct {
	CbteTipo CbteTipo `xml:"Cbte_tipo" arca:"min=1,api=cbteTipo"`
	PuntoVta int      `xml:"Punto_vta" arca:"min=1,api=puntoVta"`
	CbteNro  int64    `xml:"Cbte_nro" arca:"min=0,api=cbteNro"`
}

type consultarExpoReq struct {
	Cmp getCmpExpo `xml:"Cmp" arca:"api=cmp"`
}

type cotizacionExpoReq struct {
	MonID    string       `xml:"Mon_id" arca:"minLen=1,api=monId"`
	FchCotiz common.Fecha `xml:"FchCotiz" arca:"fecha8,opt,api=fchCotiz"`
}

type permisoReq struct {
	ID   string `xml:"ID_Permiso" arca:"minLen=1,api=idPermiso"`
	Pais int    `xml:"Dst_merc" arca:"min=0,api=dstMerc"`
}

type monedasCotizadasReq struct {
	Fecha common.Fecha `xml:"Fecha_CTZ" arca:"fecha8,opt,api=fechaCtz"`
}

// Respuestas de WSFEX.

// eventoExpo es el único evento de una respuesta de WSFEX.
type eventoExpo struct {
	Code int    `xml:"EventCode" arca:"req,api=eventCode"`
	Msg  string `xml:"EventMsg" arca:"api=eventMsg"`
}

// mensajes devuelve el evento; con código 0 no hay ninguno.
func (e *eventoExpo) mensajes() []Mensaje {
	if e == nil || e.Code == 0 {
		return nil
	}
	return []Mensaje{Mensaje(*e)}
}

type autorizarExpoResp struct {
	Resultado *RespuestaExpo `xml:"FEXResultAuth" arca:"api=fexResultAuth"`
	Eventos   *eventoExpo    `xml:"FEXEvents" arca:"api=fexEvents"`
}

type consultarExpoResp struct {
	Comprobante *ComprobanteExpoConsultado `xml:"FEXResultGet" arca:"api=fexResultGet"`
	Eventos     *eventoExpo                `xml:"FEXEvents" arca:"api=fexEvents"`
}

type ultimoExpoResp struct {
	Ultimo *struct {
		CbteNro int64 `xml:"Cbte_nro" arca:"req,api=cbteNro"`
	} `xml:"FEXResult_LastCMP" arca:"api=fexResultLastCmp"`
}

type ultimoIDResp struct {
	Ultimo *struct {
		ID int64 `xml:"Id" arca:"req,api=id"`
	} `xml:"FEXResultGet" arca:"api=fexResultGet"`
}

type cotizacionExpoResp struct {
	Cotizacion *struct {
		Ctz   float64 `xml:"Mon_ctz" arca:"double,req,api=monCtz"`
		Fecha string  `xml:"Mon_fecha" arca:"api=monFecha"`
	} `xml:"FEXResultGet" arca:"api=fexResultGet"`
}

type permisoResp struct {
	Permiso *struct {
		Status string `xml:"Status" arca:"api=status"`
	} `xml:"FEXResultGet" arca:"api=fexResultGet"`
}

// Tablas de parámetros: cada una tiene sus nombres de elementos.

type cbteExpo struct {
	ID       int    `xml:"Cbte_Id" arca:"req,api=cbteId"`
	Desc     string `xml:"Cbte_Ds" arca:"api=cbteDs"`
	FchDesde string `xml:"Cbte_vig_desde" arca:"api=cbteVigDesde"`
	FchHasta string `xml:"Cbte_vig_hasta" arca:"api=cbteVigHasta"`
}

type cbtesExpoResp struct {
	Items []cbteExpo `xml:"FEXResultGet>ClsFEXResponse_Cbte_Tipo" arca:"api=fexResultGet"`
}

type tipoExpoInfo struct {
	ID       int    `xml:"Tex_Id" arca:"req,api=texId"`
	Desc     string `xml:"Tex_Ds" arca:"api=texDs"`
	FchDesde string `xml:"Tex_vig_desde" arca:"api=texVigDesde"`
	FchHasta string `xml:"Tex_vig_hasta" arca:"api=texVigHasta"`
}

type tiposExpoResp struct {
	Items []tipoExpoInfo `xml:"FEXResultGet>ClsFEXResponse_Tex" arca:"api=fexResultGet"`
}

type idiomaInfo struct {
	ID       int    `xml:"Idi_Id" arca:"req,api=idiId"`
	Desc     string `xml:"Idi_Ds" arca:"api=idiDs"`
	FchDesde string `xml:"Idi_vig_desde" arca:"api=idiVigDesde"`
	FchHasta string `xml:"Idi_vig_hasta" arca:"api=idiVigHasta"`
}

type idiomasResp struct {
	Items []idiomaInfo `xml:"FEXResultGet>ClsFEXResponse_Idi" arca:"api=fexResultGet"`
}

type unidadInfo struct {
	ID       int    `xml:"Umed_Id" arca:"req,api=umedId"`
	Desc     string `xml:"Umed_Ds" arca:"api=umedDs"`
	FchDesde string `xml:"Umed_vig_desde" arca:"api=umedVigDesde"`
	FchHasta string `xml:"Umed_vig_hasta" arca:"api=umedVigHasta"`
}

type unidadesResp struct {
	Items []unidadInfo `xml:"FEXResultGet>ClsFEXResponse_UMed" arca:"api=fexResultGet"`
}

type opcionalExpo struct {
	ID       int    `xml:"Opc_Id" arca:"req,api=opcId"`
	Desc     string `xml:"Opc_Ds" arca:"api=opcDs"`
	FchDesde string `xml:"Opc_vig_desde" arca:"api=opcVigDesde"`
	FchHasta string `xml:"Opc_vig_hasta" arca:"api=opcVigHasta"`
}

type opcionalesExpoResp struct {
	Items []opcionalExpo `xml:"FEXResultGet>ClsFEXResponse_Opc" arca:"api=fexResultGet"`
}

type monedaExpo struct {
	ID       string `xml:"Mon_Id" arca:"req,api=monId"`
	Desc     string `xml:"Mon_Ds" arca:"api=monDs"`
	FchDesde string `xml:"Mon_vig_desde" arca:"api=monVigDesde"`
	FchHasta string `xml:"Mon_vig_hasta" arca:"api=monVigHasta"`
}

type monedasExpoResp struct {
	Items []monedaExpo `xml:"FEXResultGet>ClsFEXResponse_Mon" arca:"api=fexResultGet"`
}

type paisExpo struct {
	ID   int    `xml:"DST_Codigo" arca:"req,api=dstCodigo"`
	Desc string `xml:"DST_Ds" arca:"api=dstDs"`
}

type paisesExpoResp struct {
	Items []paisExpo `xml:"FEXResultGet>ClsFEXResponse_DST_pais" arca:"api=fexResultGet"`
}

type incotermsResp struct {
	Items []Incoterm `xml:"FEXResultGet>ClsFEXResponse_Inc" arca:"api=fexResultGet"`
}

type cuitsPaisResp struct {
	Items []CUITPais `xml:"FEXResultGet>ClsFEXResponse_DST_cuit" arca:"api=fexResultGet"`
}

type monedasCotizadasResp struct {
	Items []MonedaCotizada `xml:"FEXResultGet>ClsFEXResponse_Mon_CON_Cotizacion" arca:"api=fexResultGet"`
}

type ptosVentaExpoResp struct {
	Items []PuntoVentaExpo `xml:"FEXResultGet>ClsFEXResponse_PtoVenta" arca:"api=fexResultGet"`
}

type actividadesExpoResp struct {
	Items []ActividadInfo `xml:"FEXResultGet>ClsFEXResponse_ActividadTipo" arca:"api=fexResultGet"`
}
