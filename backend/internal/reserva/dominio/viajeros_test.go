package dominio_test

import (
	"errors"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

func TestViajerosRevisar(t *testing.T) {
	ahora := time.Date(2027, 1, 10, 15, 0, 0, 0, time.UTC)
	valido := func() dominio.Viajeros {
		persona := func(asiento int, numero string) dominio.Pasajero {
			return dominio.Pasajero{Asiento: asiento, TipoDocumento: "DNI", NumeroDocumento: numero, Nombres: "Ana María", Apellidos: "Quispe Ñahui", Nacimiento: time.Date(1990, 3, 2, 0, 0, 0, 0, time.UTC)}
		}
		return dominio.Viajeros{
			Pasajeros: []dominio.Pasajero{persona(3, "45678912"), persona(4, "40000001")},
			Contacto:  dominio.Contacto{Correo: "ana@correo.test", Celular: "987654321", TipoDocumento: "DNI", NumeroDocumento: "70000001"},
		}
	}
	pruebas := []struct {
		nombre  string
		cambiar func(*dominio.Viajeros)
		campo   string
		regla   error
	}{
		{nombre: "datos completos", cambiar: func(*dominio.Viajeros) {}},
		{nombre: "factura con un RUC de 11 dígitos", cambiar: func(v *dominio.Viajeros) { v.RUC = "20123456789" }},
		{nombre: "un carné de extranjería", cambiar: func(v *dominio.Viajeros) {
			v.Pasajeros[0].TipoDocumento, v.Pasajeros[0].NumeroDocumento = "CE", "001234567"
		}},
		{nombre: "falta un asiento", cambiar: func(v *dominio.Viajeros) { v.Pasajeros = v.Pasajeros[:1] }, campo: "pasajeros", regla: dominio.ErrFaltanPasajeros},
		{nombre: "un asiento que no es de la compra", cambiar: func(v *dominio.Viajeros) { v.Pasajeros[1].Asiento = 9 }, campo: "pasajeros", regla: dominio.ErrFaltanPasajeros},
		{nombre: "DNI de 7 dígitos", cambiar: func(v *dominio.Viajeros) { v.Pasajeros[0].NumeroDocumento = "4567891" }, campo: "pasajeros.0.numeroDocumento", regla: dominio.ErrDocumentoInvalido},
		{nombre: "tipo de documento desconocido", cambiar: func(v *dominio.Viajeros) { v.Pasajeros[0].TipoDocumento = "X" }, campo: "pasajeros.0.numeroDocumento", regla: dominio.ErrDocumentoInvalido},
		{nombre: "sin nombres", cambiar: func(v *dominio.Viajeros) { v.Pasajeros[1].Nombres = "  " }, campo: "pasajeros.1.nombres", regla: dominio.ErrNombreInvalido},
		{nombre: "apellidos muy largos", cambiar: func(v *dominio.Viajeros) {
			v.Pasajeros[1].Apellidos = "abcdefghijabcdefghijabcdefghijabcdefghijabcdefghijk"
		}, campo: "pasajeros.1.apellidos", regla: dominio.ErrNombreInvalido},
		{nombre: "nacimiento en el futuro", cambiar: func(v *dominio.Viajeros) { v.Pasajeros[0].Nacimiento = ahora.AddDate(0, 0, 1) }, campo: "pasajeros.0.fechaNacimiento", regla: dominio.ErrNacimientoInvalido},
		{nombre: "la misma persona dos veces", cambiar: func(v *dominio.Viajeros) { v.Pasajeros[1].NumeroDocumento = "45678912" }, campo: "pasajeros.1.numeroDocumento", regla: dominio.ErrDocumentoRepetido},
		{nombre: "correo sin arroba", cambiar: func(v *dominio.Viajeros) { v.Contacto.Correo = "ana.correo.test" }, campo: "contacto.correo", regla: dominio.ErrCorreoInvalido},
		{nombre: "celular que no empieza con 9", cambiar: func(v *dominio.Viajeros) { v.Contacto.Celular = "187654321" }, campo: "contacto.celular", regla: dominio.ErrCelularInvalido},
		{nombre: "quien compra también viaja", cambiar: func(v *dominio.Viajeros) { v.Contacto.NumeroDocumento = "45678912" }},
		{nombre: "quien compra con pasaporte", cambiar: func(v *dominio.Viajeros) {
			v.Contacto.TipoDocumento, v.Contacto.NumeroDocumento = "PAS", "AB12345"
		}},
		{nombre: "quien compra sin documento", cambiar: func(v *dominio.Viajeros) { v.Contacto.NumeroDocumento = "" }, campo: "contacto.numeroDocumento", regla: dominio.ErrDocumentoInvalido},
		{nombre: "quien compra con un DNI de 9 dígitos", cambiar: func(v *dominio.Viajeros) { v.Contacto.NumeroDocumento = "700000012" }, campo: "contacto.numeroDocumento", regla: dominio.ErrDocumentoInvalido},
		{nombre: "quien compra con un tipo de documento desconocido", cambiar: func(v *dominio.Viajeros) { v.Contacto.TipoDocumento = "LIB" }, campo: "contacto.numeroDocumento", regla: dominio.ErrDocumentoInvalido},
		{nombre: "RUC de 10 dígitos", cambiar: func(v *dominio.Viajeros) { v.RUC = "2012345678" }, campo: "ruc", regla: dominio.ErrRUCInvalido},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			viajeros := valido()
			p.cambiar(&viajeros)

			err := viajeros.Revisar([]int{3, 4}, ahora)

			var invalido dominio.DatoInvalido
			if p.regla == nil {
				if err != nil {
					t.Errorf("Revisar() = %v, quiere nil", err)
				}
				return
			}
			if !errors.As(err, &invalido) || invalido.Campo != p.campo || !errors.Is(err, p.regla) {
				t.Errorf("Revisar() = %v (%q), quiere %v en %q", err, invalido.Campo, p.regla, p.campo)
			}
		})
	}
}
