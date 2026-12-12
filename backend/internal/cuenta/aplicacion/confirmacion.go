package aplicacion

import (
	"context"
	"encoding/json"
	"fmt"

	eventos "github.com/andr2116d/puriy/backend/internal/eventos/dominio"
)

// TransaccionPerfiles es una transacción de la base: todo lo que pasa dentro queda o se deshace
// junto.
type TransaccionPerfiles interface {
	// RegistroPendiente bloquea el registro del usuario hasta el final de la transacción, así dos
	// disparadores a la vez no lo pasan dos veces.
	RegistroPendiente(ctx context.Context, usuario string) (Pendiente, bool, error)
	// CrearPerfil falla con ErrDocumentoRegistrado si otra cuenta ya tiene el documento.
	CrearPerfil(ctx context.Context, p Pendiente) error
	BorrarRegistro(ctx context.Context, usuario string) error
	GuardarEvento(ctx context.Context, e eventos.Evento) error
}

type Perfiles interface {
	EnTransaccion(ctx context.Context, hacer func(TransaccionPerfiles) error) error
}

type Descifrador interface {
	Descifrar(ctx context.Context, cifrado []byte) ([]byte, error)
}

// Confirmacion es lo que hace el disparador de Cognito cuando una persona confirma su correo.
type Confirmacion struct {
	perfiles    Perfiles
	descifrador Descifrador
}

func NuevaConfirmacion(perfiles Perfiles, descifrador Descifrador) *Confirmacion {
	return &Confirmacion{perfiles: perfiles, descifrador: descifrador}
}

// cuentaConfirmada es lo que reciben los demás servicios, como quien pasa a la cuenta las compras
// hechas como invitado.
type cuentaConfirmada struct {
	Usuario         string `json:"usuario"`
	Correo          string `json:"correo"`
	TipoDocumento   string `json:"tipoDocumento"`
	NumeroDocumento string `json:"numeroDocumento"`
}

// Confirmar pasa el registro pendiente a perfil y guarda CuentaConfirmada en la misma transacción.
// Si el registro ya no está, el disparador se repitió y no hay nada que hacer.
func (c *Confirmacion) Confirmar(ctx context.Context, usuario string) error {
	return c.perfiles.EnTransaccion(ctx, func(tx TransaccionPerfiles) error {
		pendiente, existe, err := tx.RegistroPendiente(ctx, usuario)
		if err != nil || !existe {
			return err
		}
		evento, err := c.evento(ctx, pendiente)
		if err != nil {
			return err
		}
		if err := tx.CrearPerfil(ctx, pendiente); err != nil {
			return err
		}
		if err := tx.BorrarRegistro(ctx, usuario); err != nil {
			return err
		}
		return tx.GuardarEvento(ctx, evento)
	})
}

func (c *Confirmacion) evento(ctx context.Context, p Pendiente) (eventos.Evento, error) {
	texto, err := c.descifrador.Descifrar(ctx, p.Datos)
	if err != nil {
		return eventos.Evento{}, err
	}
	var persona datosPersona
	if err := json.Unmarshal(texto, &persona); err != nil {
		return eventos.Evento{}, fmt.Errorf("leer los datos del registro: %w", err)
	}
	datos, err := json.Marshal(cuentaConfirmada{
		Usuario:         p.Usuario,
		Correo:          persona.Correo,
		TipoDocumento:   persona.TipoDocumento,
		NumeroDocumento: persona.NumeroDocumento,
	})
	if err != nil {
		return eventos.Evento{}, fmt.Errorf("armar CuentaConfirmada: %w", err)
	}
	return eventos.Nuevo("cuentas", "CuentaConfirmada", p.Usuario, datos)
}
