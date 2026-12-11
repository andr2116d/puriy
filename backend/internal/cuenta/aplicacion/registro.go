// Package aplicacion tiene los casos de uso de la cuenta del pasajero: crearla, confirmar su correo
// y, desde el disparador de Cognito, dejar su perfil listo.
package aplicacion

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
)

// EstadoCuenta es cómo está un correo en Cognito. El valor cero es que no tiene cuenta.
type EstadoCuenta int

const (
	SinCuenta EstadoCuenta = iota
	SinConfirmar
	Confirmada
)

// Identidad es el grupo de usuarios de los pasajeros.
type Identidad interface {
	// Estado dice si el correo tiene cuenta y, si la tiene, su usuario.
	Estado(ctx context.Context, correo string) (EstadoCuenta, string, error)
	// Registrar crea la cuenta sin confirmar y devuelve su usuario, el sub de los tokens.
	Registrar(ctx context.Context, correo, contrasena string) (string, error)
	Borrar(ctx context.Context, correo string) error
	// Confirmar da el correo por confirmado; Cognito llama entonces al disparador.
	Confirmar(ctx context.Context, correo string) error
}

// Pendiente es un registro que espera la confirmación del correo, con los datos ya cifrados.
type Pendiente struct {
	Usuario     string
	Huella      []byte
	Datos       []byte
	Terminos    string
	AceptadosEn time.Time
}

type Registros interface {
	DocumentoConCuenta(ctx context.Context, huella []byte) (bool, error)
	// GuardarRegistro reemplaza el registro del mismo usuario, si lo hay.
	GuardarRegistro(ctx context.Context, p Pendiente) error
	BorrarRegistro(ctx context.Context, usuario string) error
}

// Llaves protege los datos personales antes de que lleguen a la base.
type Llaves interface {
	Cifrar(ctx context.Context, datos []byte) ([]byte, error)
	// Huella devuelve siempre lo mismo para los mismos datos, sin dejar saber cuáles son.
	Huella(ctx context.Context, datos []byte) ([]byte, error)
}

// CodigoGuardado es la huella del código que se mandó y los intentos fallidos.
type CodigoGuardado struct {
	Huella   []byte
	Intentos int
}

// Codigos guarda los códigos por correo hasta que vencen, y cuenta los intentos por conexión.
type Codigos interface {
	Guardar(ctx context.Context, correo string, huella []byte, vigencia time.Duration) error
	Leer(ctx context.Context, correo string) (CodigoGuardado, bool, error)
	SumarIntento(ctx context.Context, correo string) error
	Borrar(ctx context.Context, correo string) error
	// ContarIntento suma uno a la clave y devuelve cuántos lleva en la ventana que empezó con el
	// primero.
	ContarIntento(ctx context.Context, clave string, ventana time.Duration) (int, error)
}

type Cartero interface {
	MandarCodigo(ctx context.Context, correo, codigo string) error
}

type Puertos struct {
	Identidad Identidad
	Registros Registros
	Llaves    Llaves
	Codigos   Codigos
	Cartero   Cartero
}

// Cuentas crea las cuentas de los pasajeros y confirma su correo con un código propio, porque el de
// Cognito dura 24 horas.
type Cuentas struct {
	p     Puertos
	azar  io.Reader
	ahora func() time.Time
}

// NuevasCuentas recibe el azar de los códigos, que debe ser crypto/rand.
func NuevasCuentas(p Puertos, azar io.Reader, ahora func() time.Time) *Cuentas {
	return &Cuentas{p: p, azar: azar, ahora: ahora}
}

// datosPersona es lo que se guarda cifrado del registro. La contraseña no va: solo la guarda Cognito.
type datosPersona struct {
	Nombres         string `json:"nombres"`
	Apellidos       string `json:"apellidos"`
	TipoDocumento   string `json:"tipoDocumento"`
	NumeroDocumento string `json:"numeroDocumento"`
	Celular         string `json:"celular"`
	Correo          string `json:"correo"`
}

// Registrar falla con DatosInvalidos, ErrDocumentoRegistrado, ErrCorreoRegistrado o
// ErrDemasiadosIntentos. El documento se revisa antes de tocar Cognito, así un documento repetido no
// deja una cuenta a medias.
func (c *Cuentas) Registrar(ctx context.Context, conexion string, r dominio.Registro) error {
	if err := c.contarIntento(ctx, conexion); err != nil {
		return err
	}
	r = r.Normalizar()
	if err := r.Revisar(); err != nil {
		return err
	}
	huella, err := c.p.Llaves.Huella(ctx, []byte(r.Documento()))
	if err != nil {
		return err
	}
	tomado, err := c.p.Registros.DocumentoConCuenta(ctx, huella)
	if err != nil {
		return err
	}
	if tomado {
		return dominio.ErrDocumentoRegistrado
	}
	if err := c.liberarCorreo(ctx, r.Correo); err != nil {
		return err
	}
	usuario, err := c.p.Identidad.Registrar(ctx, r.Correo, r.Contrasena)
	if err != nil {
		return err
	}
	if err := c.guardarRegistro(ctx, usuario, huella, r); err != nil {
		return errors.Join(err, c.p.Identidad.Borrar(ctx, r.Correo))
	}
	return c.mandarCodigo(ctx, r.Correo)
}

// liberarCorreo borra la cuenta que alguien dejó sin confirmar, así el correo se puede volver a
// registrar. Una confirmada nunca se toca.
func (c *Cuentas) liberarCorreo(ctx context.Context, correo string) error {
	estado, usuario, err := c.p.Identidad.Estado(ctx, correo)
	if err != nil {
		return err
	}
	switch estado {
	case Confirmada:
		return dominio.ErrCorreoRegistrado
	case SinConfirmar:
		return c.olvidarCuentaSinConfirmar(ctx, correo, usuario)
	}
	return nil
}

// olvidarCuentaSinConfirmar borra primero el código y el registro, y al final la cuenta: si algo
// falla a la mitad, ningún código viejo puede confirmar una cuenta que ya no tiene sus datos.
func (c *Cuentas) olvidarCuentaSinConfirmar(ctx context.Context, correo, usuario string) error {
	if err := c.p.Codigos.Borrar(ctx, correo); err != nil {
		return err
	}
	if err := c.p.Registros.BorrarRegistro(ctx, usuario); err != nil {
		return err
	}
	return c.p.Identidad.Borrar(ctx, correo)
}

func (c *Cuentas) guardarRegistro(ctx context.Context, usuario string, huella []byte, r dominio.Registro) error {
	texto, err := json.Marshal(datosPersona{
		Nombres:         r.Nombres,
		Apellidos:       r.Apellidos,
		TipoDocumento:   r.TipoDocumento,
		NumeroDocumento: r.NumeroDocumento,
		Celular:         r.Celular,
		Correo:          r.Correo,
	})
	if err != nil {
		return fmt.Errorf("armar los datos del registro: %w", err)
	}
	datos, err := c.p.Llaves.Cifrar(ctx, texto)
	if err != nil {
		return err
	}
	return c.p.Registros.GuardarRegistro(ctx, Pendiente{
		Usuario:     usuario,
		Huella:      huella,
		Datos:       datos,
		Terminos:    r.Terminos,
		AceptadosEn: c.ahora(),
	})
}

// ReenviarCodigo manda un código nuevo si el correo tiene una cuenta sin confirmar. Si no la tiene,
// no hace nada y tampoco lo dice.
func (c *Cuentas) ReenviarCodigo(ctx context.Context, conexion, correo string) error {
	if err := c.contarIntento(ctx, conexion); err != nil {
		return err
	}
	correo = dominio.Registro{Correo: correo}.Normalizar().Correo
	estado, _, err := c.p.Identidad.Estado(ctx, correo)
	if err != nil || estado != SinConfirmar {
		return err
	}
	return c.mandarCodigo(ctx, correo)
}

// Confirmar falla con ErrCodigoInvalido, ErrCodigoVencido o ErrDemasiadosIntentos. Si Cognito o el
// disparador fallan, el código sigue sirviendo para intentarlo de nuevo.
func (c *Cuentas) Confirmar(ctx context.Context, correo, codigo string) error {
	correo = dominio.Registro{Correo: correo}.Normalizar().Correo
	if !dominio.CodigoBienEscrito(codigo) {
		return dominio.ErrCodigoInvalido
	}
	guardado, existe, err := c.p.Codigos.Leer(ctx, correo)
	switch {
	case err != nil:
		return err
	case !existe:
		return dominio.ErrCodigoVencido
	case guardado.Intentos >= dominio.MaximoIntentosCodigo:
		return dominio.ErrDemasiadosIntentos
	}
	if subtle.ConstantTimeCompare(guardado.Huella, huellaCodigo(correo, codigo)) != 1 {
		return errors.Join(dominio.ErrCodigoInvalido, c.p.Codigos.SumarIntento(ctx, correo))
	}
	if err := c.p.Identidad.Confirmar(ctx, correo); err != nil {
		return err
	}
	return c.p.Codigos.Borrar(ctx, correo)
}

func (c *Cuentas) contarIntento(ctx context.Context, conexion string) error {
	intentos, err := c.p.Codigos.ContarIntento(ctx, "registros:"+conexion, dominio.VentanaRegistros)
	if err != nil {
		return err
	}
	if intentos > dominio.MaximoRegistrosPorHora {
		return dominio.ErrDemasiadosIntentos
	}
	return nil
}

func (c *Cuentas) mandarCodigo(ctx context.Context, correo string) error {
	codigo, err := dominio.NuevoCodigo(c.azar)
	if err != nil {
		return err
	}
	if err := c.p.Codigos.Guardar(ctx, correo, huellaCodigo(correo, codigo), dominio.VigenciaCodigo); err != nil {
		return err
	}
	return c.p.Cartero.MandarCodigo(ctx, correo, codigo)
}

// huellaCodigo mezcla el correo con el código, así lo guardado no sirve para otra cuenta.
func huellaCodigo(correo, codigo string) []byte {
	suma := sha256.Sum256([]byte(correo + "\n" + codigo))
	return suma[:]
}
