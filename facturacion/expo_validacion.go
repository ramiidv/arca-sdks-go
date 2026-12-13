package facturacion

import (
	"fmt"
	"slices"
)

var (
	// asociablesFacturaE son los remitos que admite una Factura E (validación
	// 1755).
	asociablesFacturaE = []CbteTipo{88, 89, 91, 993, 994}
	// asociablesMultiplesExpo son los que se pueden asociar más de una vez
	// (validación 1754).
	asociablesMultiplesExpo = []CbteTipo{88, 89}
)

// sinCantidad dice si los renglones de la unidad van sin cantidad ni precio.
func sinCantidad(unidad int) bool {
	return unidad == UnidadSinCantidad || unidad == UnidadSena || unidad == UnidadBonificacion
}

func (c *ComprobanteExpo) esFacturaDeBienes() bool {
	return c.CbteTipo == FacturaE && c.TipoExpo == ExpoBienes
}

// validar controla las reglas del manual de WSFEX que no dependen de ARCA.
func (c *ComprobanteExpo) validar() error {
	for _, check := range []func() error{
		c.checkGeneral, c.checkMoneda, c.checkAsociados, c.checkCondiciones, c.checkPermisos, c.checkFechaPago, c.checkDetalles,
	} {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

func (c *ComprobanteExpo) checkGeneral() error {
	switch {
	case c.PtoVta < 1:
		return invalido("ptoVta", c.PtoVta, "ptoVta debe ser un entero >= 1")
	case c.CbteTipo == 0:
		return invalido("cbteTipo", nil, "cbteTipo es requerido")
	case !c.CbteTipo.EsClaseE():
		return invalido("cbteTipo", c.CbteTipo, "cbteTipo debe ser 19 (Factura E), 20 (Nota de Débito E) o 21 (Nota de Crédito E)")
	case c.TipoExpo == 0:
		return invalido("tipoExpo", nil, "tipoExpo es requerido (1=Bienes, 2=Servicios, 4=Otros)")
	case c.TipoExpo != ExpoBienes && c.TipoExpo != ExpoServicios && c.TipoExpo != ExpoOtros:
		return invalido("tipoExpo", c.TipoExpo, "tipoExpo debe ser 1 (Bienes), 2 (Servicios) o 4 (Otros)")
	case len(c.Items) == 0:
		return invalido("items", nil, "items no puede estar vacío")
	case c.Cliente.Nombre == "":
		return invalido("cliente.nombre", nil, "cliente.nombre es requerido")
	case c.Cliente.Domicilio == "":
		return invalido("cliente.domicilio", nil, "cliente.domicilio es requerido")
	case c.Cliente.CUITPais == 0 && c.Cliente.IDImpositivo == "":
		return invalido("cliente.cuitPais", nil, "cliente.cuitPais o cliente.idImpositivo es requerido (validación 1580)")
	case c.Cliente.CUITPais < 0:
		return invalido("cliente.cuitPais", c.Cliente.CUITPais, "cliente.cuitPais debe ser un entero >= 1")
	}
	return nil
}

func (c *ComprobanteExpo) checkMoneda() error {
	if c.Moneda == "" {
		return invalido("moneda", nil, "moneda es requerido para exportación")
	}
	if err := checkMoneda(monedaWSFEX, "", "cotizacion", c.Moneda, c.Cotizacion, c.CanMisMonExt); err != nil {
		return err
	}
	if c.CanMisMonExt != "" && (c.CbteTipo != FacturaE || c.Moneda == MonedaPesos) {
		return invalido("canMisMonExt", c.CanMisMonExt,
			"canMisMonExt solo se informa en Factura E (19) en moneda extranjera: no con PES ni en notas de crédito/débito (validación 1605)")
	}
	return nil
}

func (c *ComprobanteExpo) checkAsociados() error {
	if c.CbteTipo != FacturaE && c.TipoExpo == ExpoServicios && len(c.CbtesAsoc) == 0 {
		return invalido("cbtesAsoc", nil, "las notas de crédito/débito E de servicios (tipoExpo 2) requieren cbtesAsoc (validación 2047)")
	}
	if c.CbteTipo == FacturaE {
		for i, a := range c.CbtesAsoc {
			if !slices.Contains(asociablesFacturaE, a.CbteTipo) {
				return invalido(fmt.Sprintf("cbtesAsoc[%d].cbteTipo", i), a.CbteTipo,
					"la Factura E solo asocia los tipos %s (validación 1755)", lista(asociablesFacturaE))
			}
		}
	}
	if len(c.CbtesAsoc) > 1 && slices.ContainsFunc(c.CbtesAsoc, func(a AsociadoExpo) bool {
		return !slices.Contains(asociablesMultiplesExpo, a.CbteTipo)
	}) {
		return invalido("cbtesAsoc", nil, "no se puede informar más de un comprobante asociado, salvo remitos 88 u 89 (validación 1754)")
	}
	return nil
}

func (c *ComprobanteExpo) checkCondiciones() error {
	switch {
	case c.CbteTipo == FacturaE && c.FormaPago == "":
		return invalido("formaPago", nil, "formaPago es requerido en Factura E (19) (validación 1620)")
	case c.esFacturaDeBienes() && c.Incoterms == "":
		return invalido("incoterms", nil, "incoterms es requerido en Factura E (19) de bienes (tipoExpo 1) (validación 1640)")
	case c.IncotermsDesc != "" && c.Incoterms == "":
		return invalido("incoterms", nil, "incotermsDes requiere incoterms (validación 1641)")
	case c.Pais <= 0:
		return invalido("pais", nil, "pais (código de país destino) es requerido")
	case c.ID < 0:
		return invalido("id", c.ID, "id debe ser un entero >= 1")
	case c.CbteNro < 0:
		return invalido("cbteNro", c.CbteNro, "cbteNro debe ser un entero >= 1")
	}
	return nil
}

// checkPermisos controla los permisos de embarque (validación 1720):
// PermisoExistente va solo en una Factura E de bienes, y con "S" los permisos
// son obligatorios. Las notas de bienes pueden llevar permisos sin él. Servicios
// y otros no llevan ninguno de los dos.
func (c *ComprobanteExpo) checkPermisos() error {
	existente, hay, bienes := c.PermisoExistente, len(c.Permisos) > 0, c.esFacturaDeBienes()
	switch {
	case existente != "" && !bienes:
		return invalido("permisoExistente", existente,
			"permisoExistente solo se informa en Factura E (19) de bienes (tipoExpo 1); en los demás casos va vacío (validación 1720)")
	case existente != "" && existente != "S" && existente != "N":
		return invalido("permisoExistente", existente, `permisoExistente debe ser "S" o "N"`)
	case bienes && existente == "S" && !hay:
		return invalido("permisos", nil, `con permisoExistente "S" los permisos son obligatorios (validación 1720)`)
	case bienes && existente != "S" && hay:
		return invalido("permisos", nil, `los permisos solo se informan con permisoExistente "S" (validación 1720)`)
	case c.TipoExpo != ExpoBienes && hay:
		return invalido("permisos", nil, "los comprobantes de servicios u otros no llevan permisos de embarque (validación 1720)")
	}
	return nil
}

func (c *ComprobanteExpo) checkFechaPago() error {
	switch {
	case c.FechaPago.IsZero():
		return nil
	case c.CbteTipo != FacturaE:
		return invalido("fechaPago", c.FechaPago, "fechaPago solo se informa en Factura E (19), no en notas de crédito/débito (validación 1673)")
	case c.TipoExpo != ExpoBienes && !c.Fecha.IsZero() && c.FechaPago.Before(c.Fecha):
		return invalido("fechaPago", c.FechaPago, "fechaPago debe ser igual o posterior a la fecha del comprobante (validación 1674)")
	}
	return nil
}

func (c *ComprobanteExpo) checkDetalles() error {
	for i, p := range c.Permisos {
		f := fmt.Sprintf("permisos[%d].", i)
		if p.ID == "" {
			return invalido(f+"idPermiso", nil, "idPermiso es requerido")
		}
		if p.Pais < 0 {
			return invalido(f+"dstMerc", p.Pais, "%sdstMerc debe ser un entero >= 0", f)
		}
	}
	if err := checkActividades(c.Actividades); err != nil {
		return err
	}
	for i, it := range c.Items {
		if err := it.validar(fmt.Sprintf("items[%d].", i)); err != nil {
			return err
		}
	}
	return nil
}

func (it ItemExpo) validar(f string) error {
	if it.Descripcion == "" {
		return invalido(f+"descripcion", nil, "%sdescripcion es requerido", f)
	}
	if sinCantidad(it.Unidad) {
		return it.validarSinCantidad(f)
	}
	switch {
	case it.Total != 0:
		return invalido(f+"total", it.Total, "%stotal solo se informa con las unidades 0, 97 y 99; el resto lo calcula el SDK", f)
	case !esFinito(it.Cantidad) || it.Cantidad <= 0:
		return invalido(f+"cantidad", it.Cantidad, "%scantidad debe ser > 0", f)
	case !esFinito(it.PrecioUnitario) || it.PrecioUnitario < 0:
		return invalido(f+"precioUnitario", it.PrecioUnitario, "%sprecioUnitario debe ser >= 0", f)
	case !esFinito(it.Bonificacion) || it.Bonificacion < 0:
		return invalido(f+"bonificacion", it.Bonificacion, "%sbonificacion debe ser >= 0", f)
	}
	return nil
}

// validarSinCantidad controla las unidades 0, 97 y 99: cantidad, precio y
// bonificación en 0 (validación 1775), con el total explícito (1810).
func (it ItemExpo) validarSinCantidad(f string) error {
	for _, v := range []struct {
		nombre string
		valor  float64
	}{{"cantidad", it.Cantidad}, {"precioUnitario", it.PrecioUnitario}, {"bonificacion", it.Bonificacion}} {
		if v.valor != 0 {
			return invalido(f+v.nombre, v.valor, "con la unidad %d, %s debe ser 0 (validación 1775)", it.Unidad, f+v.nombre)
		}
	}
	campo := f + "total"
	switch {
	case !esFinito(it.Total) || it.Unidad == UnidadSena && it.Total == 0:
		return invalido(campo, it.Total, "con la unidad %d, %s es requerido (validación 1810)", it.Unidad, campo)
	case it.Unidad == UnidadSinCantidad && it.Total < 0:
		return invalido(campo, it.Total, "con la unidad 0, %s debe ser >= 0 (validación 1810)", campo)
	case it.Unidad == UnidadBonificacion && it.Total >= 0:
		return invalido(campo, it.Total, "con la unidad 99 (bonificación), %s debe ser menor a 0 (validación 1810)", campo)
	}
	return nil
}
