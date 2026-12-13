package facturacion

import (
	"cmp"
	"fmt"
	"math"
	"math/big"
	"slices"

	"github.com/ramiidv/arca-sdks-go/common"
)

// Importes son los de un comprobante.
type Importes struct {
	Total     float64
	Neto      float64
	IVA       float64
	Exento    float64
	NoGravado float64
	Tributos  float64
	// Descuento es el descuento global aplicado (IVA incluido). En un
	// comprobante recuperado es siempre 0: ARCA no lo guarda.
	Descuento float64
	// TransparenciaFiscal son los importes de la Ley 27.743 que van en el
	// comprobante impreso (RG 5614/2024). nil en los comprobantes clase C, que
	// no discriminan IVA.
	TransparenciaFiscal *common.TransparenciaFiscal
}

// OpcionesTotales son las de [CalcularTotales].
type OpcionesTotales struct {
	// ClaseC indica que el comprobante no discrimina IVA: todo va al neto.
	ClaseC bool
	// DescuentoGlobal es un monto final (IVA incluido).
	DescuentoGlobal float64
	Tributos        []Tributo
	// TributosTransparencia son los tributos que cuentan como "Otros Impuestos
	// Nacionales Indirectos". nil: los nacionales y los internos.
	TributosTransparencia []TributoTipo
}

// Grupos de items que no son una alícuota.
const (
	grupoClaseC IvaTipo = -1 - iota
	grupoExento
	grupoNoGravado
)

// grupo suma los items de una alícuota, o los exentos, los no gravados o los de
// un comprobante clase C. Los importes están en centavos.
type grupo struct {
	clave IvaTipo
	// alicuota en puntos básicos (21 % = 2100).
	alicuota int64
	// neto es la base de los items con Neto; total, el precio final de los
	// items con Total.
	neto, total int64
}

// CalcularTotales calcula los importes de un comprobante y el IVA por alícuota,
// en el orden en que aparecen en los items. Opera en centavos enteros: las
// bases, el IVA, lo exento, lo no gravado y los tributos suman exactamente el
// total.
//
// Devuelve un [*common.ValidationError] si un item es inválido o el descuento
// supera el total de los items.
func CalcularTotales(items []Item, opts OpcionesTotales) (Importes, []AlicuotaIva, error) {
	if err := validarItems(items, opts.DescuentoGlobal); err != nil {
		return Importes{}, nil, err
	}
	for i, t := range opts.Tributos {
		if !esFinito(t.Importe) || math.Abs(t.Importe) >= maxImporte {
			return Importes{}, nil, invalido(fmt.Sprintf("tributos[%d].importe", i), t.Importe, "tributo.importe debe ser un número >= 0")
		}
	}
	grupos := agrupar(items, opts.ClaseC)

	// Precio final y base de cada grupo antes del descuento.
	finales := make([]int64, len(grupos))
	bases := make([]int64, len(grupos))
	var totalItems int64
	for i, g := range grupos {
		finales[i] = g.neto + dividirMitadPar(g.neto, g.alicuota, 10_000) + g.total
		bases[i] = g.neto + baseDesdeTotal(g.total, g.alicuota)
		totalItems += finales[i]
	}

	descuento := centavos(opts.DescuentoGlobal)
	if descuento > totalItems {
		return Importes{}, nil, invalido("descuentoGlobal", opts.DescuentoGlobal,
			"descuentoGlobal (%s) no puede superar el total de los items (%s)", numero(pesos(descuento)), numero(pesos(totalItems)))
	}
	if descuento > 0 {
		for i, parte := range prorratear(descuento, finales, bases) {
			finales[i] -= parte
			bases[i] = baseDesdeTotal(finales[i], grupos[i].alicuota)
		}
	}

	var neto, totalIVA, exento, noGravado, tributos int64
	var ivas []AlicuotaIva
	for i, g := range grupos {
		switch g.clave {
		case grupoExento:
			exento += bases[i]
		case grupoNoGravado:
			noGravado += bases[i]
		case grupoClaseC:
			neto += bases[i]
		default:
			iva := finales[i] - bases[i]
			neto += bases[i]
			totalIVA += iva
			ivas = append(ivas, AlicuotaIva{ID: g.clave, BaseImp: pesos(bases[i]), Importe: pesos(iva)})
		}
	}
	for _, t := range opts.Tributos {
		tributos += centavos(t.Importe)
	}

	imp := Importes{
		Total:     pesos(neto + totalIVA + exento + noGravado + tributos),
		Neto:      pesos(neto),
		IVA:       pesos(totalIVA),
		Exento:    pesos(exento),
		NoGravado: pesos(noGravado),
		Tributos:  pesos(tributos),
		Descuento: pesos(descuento),
	}
	if !opts.ClaseC {
		tf := TransparenciaFiscal(ivas, opts.Tributos, opts.TributosTransparencia)
		imp.TransparenciaFiscal = &tf
	}
	return imp, ivas, nil
}

func agrupar(items []Item, claseC bool) []grupo {
	var grupos []grupo
	for _, it := range items {
		clave := it.IVA
		switch {
		case claseC:
			clave = grupoClaseC
		case it.Exento:
			clave = grupoExento
		case it.IVA == 0:
			clave = grupoNoGravado
		}
		i := slices.IndexFunc(grupos, func(g grupo) bool { return g.clave == clave })
		if i < 0 {
			i = len(grupos)
			grupos = append(grupos, grupo{clave: clave, alicuota: ivaBasisPoints[clave]})
		}
		grupos[i].neto += centavos(it.Neto)
		grupos[i].total += centavos(it.Total)
	}
	return grupos
}

// TransparenciaFiscal calcula los importes del "Régimen de Transparencia Fiscal
// al Consumidor (Ley 27.743)" que la RG 5614/2024 pide mostrar en el
// comprobante impreso a consumidores finales, exentos y monotributistas: la
// suma del IVA y la de los tributos de los tipos indicados (nil: los nacionales
// y los internos; una lista vacía, ninguno). No aplica a la clase C.
func TransparenciaFiscal(iva []AlicuotaIva, tributos []Tributo, tipos []TributoTipo) common.TransparenciaFiscal {
	ivas := make([]float64, len(iva))
	for i, a := range iva {
		ivas[i] = a.Importe
	}
	tribs := make([]common.TributoImporte, len(tributos))
	for i, t := range tributos {
		tribs[i] = common.TributoImporte{Codigo: new(int(t.ID)), Importe: t.Importe}
	}
	var codigos []int
	if tipos != nil {
		codigos = make([]int, len(tipos))
		for i, t := range tipos {
			codigos[i] = int(t)
		}
	}
	return common.SumarTransparenciaFiscal(ivas, tribs, codigos)
}

// redondear lleva un importe a 2 decimales, mitad al par: el criterio de
// WSFEv1.
func redondear(v float64) float64 { return common.RoundHalfEven(v, 2) }

func centavos(v float64) int64 { return int64(math.Round(redondear(v) * 100)) }

func pesos(c int64) float64 { return float64(c) / 100 }

// baseDesdeTotal despeja la base de un precio final: total / (1 + alícuota).
func baseDesdeTotal(total, alicuota int64) int64 {
	if alicuota == 0 {
		return total
	}
	return dividirMitadPar(total, 10_000, 10_000+alicuota)
}

// dividirMitadPar devuelve a*b/d redondeado al entero, mitad al par. a y b no
// son negativos y d es mayor a 0. Multiplica con enteros grandes para no
// desbordar.
func dividirMitadPar(a, b, d int64) int64 {
	den := big.NewInt(d)
	q, r := new(big.Int).QuoRem(new(big.Int).Mul(big.NewInt(a), big.NewInt(b)), den, new(big.Int))
	mitad := r.Lsh(r, 1).Cmp(den)
	if mitad > 0 || (mitad == 0 && q.Bit(0) == 1) {
		return q.Int64() + 1
	}
	return q.Int64()
}

// prorratear reparte monto (hasta la suma de pesos) en proporción a pesos. Los
// centavos que sobran del redondeo van de a uno, empezando por el grupo de
// mayor base, sin que ninguna parte supere su peso.
func prorratear(monto int64, pesos, bases []int64) []int64 {
	var total int64
	for _, p := range pesos {
		total += p
	}
	partes := make([]int64, len(pesos))
	resto := monto
	for i, p := range pesos {
		parte := new(big.Int).Mul(big.NewInt(monto), big.NewInt(p))
		partes[i] = parte.Quo(parte, big.NewInt(total)).Int64()
		resto -= partes[i]
	}
	orden := make([]int, len(bases))
	for i := range orden {
		orden[i] = i
	}
	slices.SortStableFunc(orden, func(a, b int) int { return cmp.Compare(bases[b], bases[a]) })
	for resto > 0 {
		for _, i := range orden {
			if resto > 0 && partes[i] < pesos[i] {
				partes[i]++
				resto--
			}
		}
	}
	return partes
}
