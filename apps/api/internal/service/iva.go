package service

import (
	"time"
	_ "time/tzdata"
)

// MontoMaximo limita el total de una venta a un billón de pesos para evitar desbordes.
const MontoMaximo int64 = 1_000_000_000_000

// zonaChile fija los períodos tributarios en hora de Chile, sin depender de la variable TZ
// del contenedor: una venta del 30 de septiembre a las 23:30 en Santiago es de septiembre.
var zonaChile = cargarZonaChile()

func cargarZonaChile() *time.Location {
	zona, err := time.LoadLocation("America/Santiago")
	if err != nil {
		panic("falta la zona America/Santiago: " + err.Error())
	}
	return zona
}

// CalcularIVA separa un total con IVA incluido (19 %) en neto e IVA.
// neto = round(total / 1,19) en pesos enteros, e iva = total - neto, así neto + iva = total.
// Se calcula con enteros: round(total*100/119) = (200*total + 119) / 238.
func CalcularIVA(total int64) (neto, iva int64) {
	neto = (200*total + 119) / 238
	return neto, total - neto
}

// PeriodoDe devuelve el mes tributario AAAA-MM de una fecha, en hora de Chile.
func PeriodoDe(fecha time.Time) string {
	return fecha.In(zonaChile).Format("2006-01")
}
