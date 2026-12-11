package dominio_test

import (
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
)

func registroValido() dominio.Registro {
	return dominio.Registro{
		Nombres:         "Ana María",
		Apellidos:       "Quispe Rojas",
		TipoDocumento:   "DNI",
		NumeroDocumento: "45678912",
		Celular:         "987654321",
		Correo:          "ana@correo.pe",
		Contrasena:      "viajes2026",
		Terminos:        dominio.VersionTerminos,
	}
}

func TestRevisarRegistro(t *testing.T) {
	t.Run("un registro completo pasa", func(t *testing.T) {
		if err := registroValido().Revisar(); err != nil {
			t.Errorf("Revisar() = %v, quiere nil", err)
		}
	})

	t.Run("explica cada campo mal escrito a la vez", func(t *testing.T) {
		r := registroValido()
		r.NumeroDocumento = "4567891A"
		r.Celular = "044123456"

		var invalidos dominio.DatosInvalidos
		if err := r.Revisar(); !errors.As(err, &invalidos) {
			t.Fatalf("Revisar() = %v, quiere DatosInvalidos", err)
		}
		quiere := dominio.DatosInvalidos{"numeroDocumento": dominio.ErrDocumentoInvalido, "celular": dominio.ErrCelularInvalido}
		if !maps.EqualFunc(quiere, invalidos, func(a, b error) bool { return errors.Is(b, a) }) {
			t.Errorf("Revisar() = %v, quiere %v", invalidos, quiere)
		}
	})

	pruebas := []struct {
		nombre  string
		cambiar func(*dominio.Registro)
		campo   string
		regla   error
	}{
		{"sin nombres", func(r *dominio.Registro) { r.Nombres = "  " }, "nombres", dominio.ErrNombreInvalido},
		{"apellidos demasiado largos", func(r *dominio.Registro) { r.Apellidos = strings.Repeat("a", 51) }, "apellidos", dominio.ErrNombreInvalido},
		{"tipo de documento desconocido", func(r *dominio.Registro) { r.TipoDocumento = "RUC" }, "numeroDocumento", dominio.ErrDocumentoInvalido},
		{"correo con nombre", func(r *dominio.Registro) { r.Correo = "Ana <ana@correo.pe>" }, "correo", dominio.ErrCorreoInvalido},
		{"contraseña de 7 caracteres", func(r *dominio.Registro) { r.Contrasena = "viajes1" }, "contrasena", dominio.ErrContrasenaDebil},
		{"contraseña de 65 caracteres", func(r *dominio.Registro) { r.Contrasena = strings.Repeat("a", 64) + "1" }, "contrasena", dominio.ErrContrasenaDebil},
		{"contraseña sin número", func(r *dominio.Registro) { r.Contrasena = "viajespuriy" }, "contrasena", dominio.ErrContrasenaDebil},
		{"contraseña sin letra", func(r *dominio.Registro) { r.Contrasena = "12345678" }, "contrasena", dominio.ErrContrasenaDebil},
		{"sin aceptar los términos", func(r *dominio.Registro) { r.Terminos = "" }, "terminos", dominio.ErrTerminosSinAceptar},
		{"términos de otra versión", func(r *dominio.Registro) { r.Terminos = "2020-01" }, "terminos", dominio.ErrTerminosSinAceptar},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			r := registroValido()
			p.cambiar(&r)
			var invalidos dominio.DatosInvalidos
			if err := r.Revisar(); !errors.As(err, &invalidos) || !errors.Is(invalidos[p.campo], p.regla) || len(invalidos) != 1 {
				t.Errorf("Revisar() = %v, quiere solo %s: %v", err, p.campo, p.regla)
			}
		})
	}

	t.Run("la contraseña de 64 caracteres con letra y número pasa", func(t *testing.T) {
		r := registroValido()
		r.Contrasena = strings.Repeat("a", 63) + "1"
		if err := r.Revisar(); err != nil {
			t.Errorf("Revisar() = %v, quiere nil", err)
		}
	})
}

func TestNormalizar(t *testing.T) {
	r := registroValido()
	r.Nombres = "  Ana María "
	r.NumeroDocumento = " ab1234567 "
	r.TipoDocumento = "CE"
	r.Correo = " Ana@Correo.PE "
	r.Celular = " 987654321"

	obtenido := r.Normalizar()

	if obtenido.Nombres != "Ana María" || obtenido.NumeroDocumento != "AB1234567" || obtenido.Correo != "ana@correo.pe" || obtenido.Celular != "987654321" {
		t.Errorf("Normalizar() = %+v, quiere los espacios quitados, el documento en mayúsculas y el correo en minúsculas", obtenido)
	}
	if obtenido.Contrasena != r.Contrasena {
		t.Error("Normalizar() cambió la contraseña; debe quedar tal cual se escribió")
	}
}

func TestDocumento(t *testing.T) {
	if obtenido := registroValido().Documento(); obtenido != "DNI 45678912" {
		t.Errorf("Documento() = %q, quiere %q", obtenido, "DNI 45678912")
	}
}
