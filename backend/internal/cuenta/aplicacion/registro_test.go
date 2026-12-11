package aplicacion_test

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/cuenta/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
)

var errCaido = errors.New("servicio caído")

type identidadEnMemoria struct {
	estados     map[string]aplicacion.EstadoCuenta
	registrados []string
	borrados    []string
	confirmados []string
	falla       error
}

func (i *identidadEnMemoria) Estado(_ context.Context, correo string) (aplicacion.EstadoCuenta, string, error) {
	estado := i.estados[correo]
	if estado == aplicacion.SinCuenta {
		return estado, "", nil
	}
	return estado, "usuario-" + correo, nil
}

func (i *identidadEnMemoria) Registrar(_ context.Context, correo, _ string) (string, error) {
	i.registrados = append(i.registrados, correo)
	i.estados[correo] = aplicacion.SinConfirmar
	return "usuario-" + correo, nil
}

func (i *identidadEnMemoria) Borrar(_ context.Context, correo string) error {
	i.borrados = append(i.borrados, correo)
	delete(i.estados, correo)
	return nil
}

func (i *identidadEnMemoria) Confirmar(_ context.Context, correo string) error {
	if i.falla != nil {
		return i.falla
	}
	i.confirmados = append(i.confirmados, correo)
	i.estados[correo] = aplicacion.Confirmada
	return nil
}

type registrosEnMemoria struct {
	conCuenta  [][]byte
	pendientes []aplicacion.Pendiente
	falla      error
}

func (r *registrosEnMemoria) DocumentoConCuenta(_ context.Context, huella []byte) (bool, error) {
	return slices.ContainsFunc(r.conCuenta, func(h []byte) bool { return bytes.Equal(h, huella) }), nil
}

func (r *registrosEnMemoria) BorrarRegistro(_ context.Context, usuario string) error {
	r.pendientes = slices.DeleteFunc(r.pendientes, func(p aplicacion.Pendiente) bool { return p.Usuario == usuario })
	return nil
}

func (r *registrosEnMemoria) GuardarRegistro(_ context.Context, p aplicacion.Pendiente) error {
	if r.falla != nil {
		return r.falla
	}
	r.pendientes = append(r.pendientes, p)
	return nil
}

// llavesDePrueba cifra y calcula huellas de forma reconocible, sin KMS.
type llavesDePrueba struct{}

func (llavesDePrueba) Cifrar(_ context.Context, datos []byte) ([]byte, error) {
	return append([]byte("cifrado:"), datos...), nil
}

func (llavesDePrueba) Huella(_ context.Context, datos []byte) ([]byte, error) {
	return append([]byte("huella:"), datos...), nil
}

type codigosEnMemoria struct {
	guardados map[string]aplicacion.CodigoGuardado
	vigencias map[string]time.Duration
	intentos  map[string]int
}

func (c *codigosEnMemoria) Guardar(_ context.Context, correo string, huella []byte, vigencia time.Duration) error {
	c.guardados[correo] = aplicacion.CodigoGuardado{Huella: huella}
	c.vigencias[correo] = vigencia
	return nil
}

func (c *codigosEnMemoria) Leer(_ context.Context, correo string) (aplicacion.CodigoGuardado, bool, error) {
	guardado, ok := c.guardados[correo]
	return guardado, ok, nil
}

func (c *codigosEnMemoria) SumarIntento(_ context.Context, correo string) error {
	guardado := c.guardados[correo]
	guardado.Intentos++
	c.guardados[correo] = guardado
	return nil
}

func (c *codigosEnMemoria) Borrar(_ context.Context, correo string) error {
	delete(c.guardados, correo)
	return nil
}

func (c *codigosEnMemoria) ContarIntento(_ context.Context, clave string, _ time.Duration) (int, error) {
	c.intentos[clave]++
	return c.intentos[clave], nil
}

type carteroEnMemoria struct {
	enviados map[string]string
}

func (c *carteroEnMemoria) MandarCodigo(_ context.Context, correo, codigo string) error {
	c.enviados[correo] = codigo
	return nil
}

type escenario struct {
	identidad *identidadEnMemoria
	registros *registrosEnMemoria
	codigos   *codigosEnMemoria
	cartero   *carteroEnMemoria
	cuentas   *aplicacion.Cuentas
}

var ahora = time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)

func nuevoEscenario() *escenario {
	e := &escenario{
		identidad: &identidadEnMemoria{estados: map[string]aplicacion.EstadoCuenta{}},
		registros: &registrosEnMemoria{},
		codigos:   &codigosEnMemoria{guardados: map[string]aplicacion.CodigoGuardado{}, vigencias: map[string]time.Duration{}, intentos: map[string]int{}},
		cartero:   &carteroEnMemoria{enviados: map[string]string{}},
	}
	// Un azar fijo da siempre el código 000007.
	azar := func() *bytes.Reader { return bytes.NewReader(bytes.Repeat([]byte{0, 0, 0, 7}, 100)) }()
	e.cuentas = aplicacion.NuevasCuentas(aplicacion.Puertos{
		Identidad: e.identidad,
		Registros: e.registros,
		Llaves:    llavesDePrueba{},
		Codigos:   e.codigos,
		Cartero:   e.cartero,
	}, azar, func() time.Time { return ahora })
	return e
}

func registro() dominio.Registro {
	return dominio.Registro{
		Nombres:         "Ana María",
		Apellidos:       "Quispe Rojas",
		TipoDocumento:   "DNI",
		NumeroDocumento: "45678912",
		Celular:         "987654321",
		Correo:          " Ana@Correo.pe ",
		Contrasena:      "viajes2026",
		Terminos:        dominio.VersionTerminos,
	}
}

func TestRegistrar(t *testing.T) {
	t.Run("crea la cuenta sin confirmar, guarda el registro cifrado y manda el código", func(t *testing.T) {
		e := nuevoEscenario()

		if err := e.cuentas.Registrar(t.Context(), "200.1.1.1", registro()); err != nil {
			t.Fatalf("Registrar() = %v, quiere nil", err)
		}

		if !slices.Equal(e.identidad.registrados, []string{"ana@correo.pe"}) {
			t.Errorf("registrados = %v, quiere el correo normalizado", e.identidad.registrados)
		}
		if len(e.registros.pendientes) != 1 {
			t.Fatalf("pendientes = %d, quiere 1", len(e.registros.pendientes))
		}
		pendiente := e.registros.pendientes[0]
		if pendiente.Usuario != "usuario-ana@correo.pe" || string(pendiente.Huella) != "huella:DNI 45678912" ||
			!bytes.HasPrefix(pendiente.Datos, []byte("cifrado:")) || pendiente.Terminos != dominio.VersionTerminos || !pendiente.AceptadosEn.Equal(ahora) {
			t.Errorf("pendiente = %+v, quiere el usuario, la huella del documento, los datos cifrados y los términos aceptados ahora", pendiente)
		}
		if bytes.Contains(pendiente.Datos, []byte("viajes2026")) {
			t.Error("los datos guardados llevan la contraseña; esa solo la guarda Cognito")
		}
		if e.cartero.enviados["ana@correo.pe"] != "000007" {
			t.Errorf("enviados = %v, quiere el código 000007", e.cartero.enviados)
		}
		if e.codigos.vigencias["ana@correo.pe"] != 15*time.Minute {
			t.Errorf("vigencia = %v, quiere 15 minutos", e.codigos.vigencias["ana@correo.pe"])
		}
		if bytes.Contains(e.codigos.guardados["ana@correo.pe"].Huella, []byte("000007")) {
			t.Error("se guardó el código tal cual; debe guardarse su huella")
		}
	})

	t.Run("rechaza un documento que ya tiene cuenta sin crear nada en Cognito", func(t *testing.T) {
		e := nuevoEscenario()
		e.registros.conCuenta = [][]byte{[]byte("huella:DNI 45678912")}

		if err := e.cuentas.Registrar(t.Context(), "200.1.1.1", registro()); !errors.Is(err, dominio.ErrDocumentoRegistrado) {
			t.Errorf("Registrar() = %v, quiere ErrDocumentoRegistrado", err)
		}
		if len(e.identidad.registrados) != 0 || len(e.cartero.enviados) != 0 {
			t.Error("con el documento repetido no se debe crear el usuario ni mandar código")
		}
	})

	t.Run("rechaza un correo que ya tiene cuenta confirmada", func(t *testing.T) {
		e := nuevoEscenario()
		e.identidad.estados["ana@correo.pe"] = aplicacion.Confirmada

		if err := e.cuentas.Registrar(t.Context(), "200.1.1.1", registro()); !errors.Is(err, dominio.ErrCorreoRegistrado) {
			t.Errorf("Registrar() = %v, quiere ErrCorreoRegistrado", err)
		}
		if len(e.identidad.borrados) != 0 {
			t.Error("una cuenta confirmada nunca se borra")
		}
	})

	t.Run("una cuenta que nunca se confirmó se vuelve a crear sin dejar su registro viejo", func(t *testing.T) {
		e := nuevoEscenario()
		if err := e.cuentas.Registrar(t.Context(), "200.1.1.1", registro()); err != nil {
			t.Fatalf("Registrar() = %v, quiere nil", err)
		}

		if err := e.cuentas.Registrar(t.Context(), "200.1.1.1", registro()); err != nil {
			t.Fatalf("Registrar() otra vez = %v, quiere nil", err)
		}
		if !slices.Equal(e.identidad.borrados, []string{"ana@correo.pe"}) || len(e.identidad.registrados) != 2 {
			t.Errorf("borrados = %v, registrados = %v; quiere borrar la vieja y crear una nueva", e.identidad.borrados, e.identidad.registrados)
		}
		if len(e.registros.pendientes) != 1 {
			t.Errorf("registros pendientes = %d, quiere 1: el de la cuenta borrada no debe quedar", len(e.registros.pendientes))
		}
	})

	t.Run("datos inválidos no crean nada", func(t *testing.T) {
		e := nuevoEscenario()
		r := registro()
		r.NumeroDocumento = "4567891A"
		r.Celular = "044123456"

		var invalidos dominio.DatosInvalidos
		if err := e.cuentas.Registrar(t.Context(), "200.1.1.1", r); !errors.As(err, &invalidos) || len(invalidos) != 2 {
			t.Errorf("Registrar() = %v, quiere dos datos inválidos", err)
		}
		if len(e.identidad.registrados) != 0 {
			t.Error("con datos inválidos no se debe crear el usuario")
		}
	})

	t.Run("si la base falla borra la cuenta de Cognito para que se pueda intentar de nuevo", func(t *testing.T) {
		e := nuevoEscenario()
		e.registros.falla = errCaido

		if err := e.cuentas.Registrar(t.Context(), "200.1.1.1", registro()); !errors.Is(err, errCaido) {
			t.Errorf("Registrar() = %v, quiere errCaido", err)
		}
		if !slices.Equal(e.identidad.borrados, []string{"ana@correo.pe"}) || len(e.cartero.enviados) != 0 {
			t.Errorf("borrados = %v; quiere borrar la cuenta a medias y no mandar código", e.identidad.borrados)
		}
	})

	t.Run("el intento 11 en una hora desde la misma conexión se frena", func(t *testing.T) {
		e := nuevoEscenario()
		for range 10 {
			r := registro()
			r.Contrasena = "x"
			_ = e.cuentas.Registrar(t.Context(), "200.1.1.1", r)
		}

		if err := e.cuentas.Registrar(t.Context(), "200.1.1.1", registro()); !errors.Is(err, dominio.ErrDemasiadosIntentos) {
			t.Errorf("Registrar() = %v, quiere ErrDemasiadosIntentos", err)
		}
		if err := e.cuentas.Registrar(t.Context(), "200.2.2.2", registro()); err != nil {
			t.Errorf("Registrar() desde otra conexión = %v, quiere nil", err)
		}
	})
}

func TestReenviarCodigo(t *testing.T) {
	t.Run("manda uno nuevo a una cuenta sin confirmar", func(t *testing.T) {
		e := nuevoEscenario()
		e.identidad.estados["ana@correo.pe"] = aplicacion.SinConfirmar

		if err := e.cuentas.ReenviarCodigo(t.Context(), "200.1.1.1", "Ana@correo.pe"); err != nil {
			t.Fatalf("ReenviarCodigo() = %v, quiere nil", err)
		}
		if e.cartero.enviados["ana@correo.pe"] != "000007" {
			t.Errorf("enviados = %v, quiere un código nuevo", e.cartero.enviados)
		}
	})

	t.Run("a un correo sin registro pendiente no manda nada ni lo dice", func(t *testing.T) {
		e := nuevoEscenario()
		e.identidad.estados["ana@correo.pe"] = aplicacion.Confirmada

		if err := e.cuentas.ReenviarCodigo(t.Context(), "200.1.1.1", "ana@correo.pe"); err != nil {
			t.Errorf("ReenviarCodigo() = %v, quiere nil", err)
		}
		if len(e.cartero.enviados) != 0 {
			t.Error("no debe mandar códigos a una cuenta ya confirmada")
		}
	})

	t.Run("cuenta para el límite de la conexión", func(t *testing.T) {
		e := nuevoEscenario()
		for range 10 {
			_ = e.cuentas.ReenviarCodigo(t.Context(), "200.1.1.1", "ana@correo.pe")
		}
		if err := e.cuentas.ReenviarCodigo(t.Context(), "200.1.1.1", "ana@correo.pe"); !errors.Is(err, dominio.ErrDemasiadosIntentos) {
			t.Errorf("ReenviarCodigo() = %v, quiere ErrDemasiadosIntentos", err)
		}
	})
}

func TestConfirmar(t *testing.T) {
	registrada := func(t *testing.T) *escenario {
		t.Helper()
		e := nuevoEscenario()
		if err := e.cuentas.Registrar(t.Context(), "200.1.1.1", registro()); err != nil {
			t.Fatalf("Registrar() = %v", err)
		}
		return e
	}

	t.Run("con el código correcto confirma la cuenta y borra el código", func(t *testing.T) {
		e := registrada(t)

		if err := e.cuentas.Confirmar(t.Context(), "ana@correo.pe", "000007"); err != nil {
			t.Fatalf("Confirmar() = %v, quiere nil", err)
		}
		if !slices.Equal(e.identidad.confirmados, []string{"ana@correo.pe"}) {
			t.Errorf("confirmados = %v, quiere la cuenta", e.identidad.confirmados)
		}
		if _, queda := e.codigos.guardados["ana@correo.pe"]; queda {
			t.Error("el código debe borrarse al usarse")
		}
	})

	t.Run("un código equivocado suma un intento", func(t *testing.T) {
		e := registrada(t)

		if err := e.cuentas.Confirmar(t.Context(), "ana@correo.pe", "123456"); !errors.Is(err, dominio.ErrCodigoInvalido) {
			t.Errorf("Confirmar() = %v, quiere ErrCodigoInvalido", err)
		}
		if e.codigos.guardados["ana@correo.pe"].Intentos != 1 || len(e.identidad.confirmados) != 0 {
			t.Error("un código equivocado debe sumar un intento y no confirmar")
		}
	})

	t.Run("después de 5 intentos ni el código correcto sirve", func(t *testing.T) {
		e := registrada(t)
		for range 5 {
			_ = e.cuentas.Confirmar(t.Context(), "ana@correo.pe", "123456")
		}

		if err := e.cuentas.Confirmar(t.Context(), "ana@correo.pe", "000007"); !errors.Is(err, dominio.ErrDemasiadosIntentos) {
			t.Errorf("Confirmar() = %v, quiere ErrDemasiadosIntentos", err)
		}
	})

	t.Run("un código vencido o que nunca se pidió", func(t *testing.T) {
		e := nuevoEscenario()

		if err := e.cuentas.Confirmar(t.Context(), "ana@correo.pe", "000007"); !errors.Is(err, dominio.ErrCodigoVencido) {
			t.Errorf("Confirmar() = %v, quiere ErrCodigoVencido", err)
		}
	})

	t.Run("un código mal escrito no se busca", func(t *testing.T) {
		e := registrada(t)

		if err := e.cuentas.Confirmar(t.Context(), "ana@correo.pe", "12ab"); !errors.Is(err, dominio.ErrCodigoInvalido) {
			t.Errorf("Confirmar() = %v, quiere ErrCodigoInvalido", err)
		}
		if e.codigos.guardados["ana@correo.pe"].Intentos != 0 {
			t.Error("un código mal escrito no debe gastar intentos")
		}
	})

	t.Run("si el disparador falla el código sigue sirviendo", func(t *testing.T) {
		e := registrada(t)
		e.identidad.falla = errCaido

		if err := e.cuentas.Confirmar(t.Context(), "ana@correo.pe", "000007"); !errors.Is(err, errCaido) {
			t.Errorf("Confirmar() = %v, quiere errCaido", err)
		}
		e.identidad.falla = nil
		if err := e.cuentas.Confirmar(t.Context(), "ana@correo.pe", "000007"); err != nil {
			t.Errorf("Confirmar() al reintentar = %v, quiere nil", err)
		}
	})
}
