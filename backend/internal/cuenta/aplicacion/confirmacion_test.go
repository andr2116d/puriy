package aplicacion_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/cuenta/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
	eventos "github.com/andr2116d/puriy/backend/internal/eventos/dominio"
)

// perfilesEnMemoria aplica los cambios solo si la transacción termina sin error, como la base.
type perfilesEnMemoria struct {
	pendientes map[string]aplicacion.Pendiente
	perfiles   map[string]aplicacion.Pendiente
	eventos    []eventos.Evento
}

type transaccionEnMemoria struct {
	base     *perfilesEnMemoria
	creados  []aplicacion.Pendiente
	borrados []string
	eventos  []eventos.Evento
}

func (p *perfilesEnMemoria) EnTransaccion(_ context.Context, hacer func(aplicacion.TransaccionPerfiles) error) error {
	tx := &transaccionEnMemoria{base: p}
	if err := hacer(tx); err != nil {
		return err
	}
	for _, creado := range tx.creados {
		p.perfiles[creado.Usuario] = creado
	}
	for _, usuario := range tx.borrados {
		delete(p.pendientes, usuario)
	}
	p.eventos = append(p.eventos, tx.eventos...)
	return nil
}

func (t *transaccionEnMemoria) RegistroPendiente(_ context.Context, usuario string) (aplicacion.Pendiente, bool, error) {
	pendiente, ok := t.base.pendientes[usuario]
	return pendiente, ok, nil
}

func (t *transaccionEnMemoria) CrearPerfil(_ context.Context, p aplicacion.Pendiente) error {
	for _, perfil := range t.base.perfiles {
		if string(perfil.Huella) == string(p.Huella) {
			return dominio.ErrDocumentoRegistrado
		}
	}
	t.creados = append(t.creados, p)
	return nil
}

func (t *transaccionEnMemoria) BorrarRegistro(_ context.Context, usuario string) error {
	t.borrados = append(t.borrados, usuario)
	return nil
}

func (t *transaccionEnMemoria) GuardarEvento(_ context.Context, e eventos.Evento) error {
	t.eventos = append(t.eventos, e)
	return nil
}

type descifradorDePrueba struct{ falla error }

func (d descifradorDePrueba) Descifrar(_ context.Context, cifrado []byte) ([]byte, error) {
	if d.falla != nil {
		return nil, d.falla
	}
	return cifrado[len("cifrado:"):], nil
}

func pendienteDeAna() aplicacion.Pendiente {
	datos, _ := json.Marshal(map[string]string{
		"nombres": "Ana María", "apellidos": "Quispe Rojas", "tipoDocumento": "DNI",
		"numeroDocumento": "45678912", "celular": "987654321", "correo": "ana@correo.pe",
	})
	return aplicacion.Pendiente{Usuario: "sub-ana", Huella: []byte("huella:DNI 45678912"), Datos: append([]byte("cifrado:"), datos...), Terminos: dominio.VersionTerminos}
}

func nuevosPerfiles(pendientes ...aplicacion.Pendiente) *perfilesEnMemoria {
	p := &perfilesEnMemoria{pendientes: map[string]aplicacion.Pendiente{}, perfiles: map[string]aplicacion.Pendiente{}}
	for _, pendiente := range pendientes {
		p.pendientes[pendiente.Usuario] = pendiente
	}
	return p
}

func TestConfirmacion(t *testing.T) {
	t.Run("crea el perfil y avisa CuentaConfirmada con el correo y el documento", func(t *testing.T) {
		perfiles := nuevosPerfiles(pendienteDeAna())
		confirmacion := aplicacion.NuevaConfirmacion(perfiles, descifradorDePrueba{})

		if err := confirmacion.Confirmar(t.Context(), "sub-ana"); err != nil {
			t.Fatalf("Confirmar() = %v, quiere nil", err)
		}

		if _, ok := perfiles.perfiles["sub-ana"]; !ok || len(perfiles.pendientes) != 0 {
			t.Error("el registro pendiente debe pasar a perfil")
		}
		if len(perfiles.eventos) != 1 {
			t.Fatalf("eventos = %d, quiere 1", len(perfiles.eventos))
		}
		evento := perfiles.eventos[0]
		var datos map[string]string
		if err := json.Unmarshal(evento.Datos(), &datos); err != nil {
			t.Fatalf("leer los datos del evento: %v", err)
		}
		quiere := map[string]string{"usuario": "sub-ana", "correo": "ana@correo.pe", "tipoDocumento": "DNI", "numeroDocumento": "45678912"}
		if evento.Tema() != "cuentas" || evento.Tipo() != "CuentaConfirmada" || evento.Grupo() != "sub-ana" || len(datos) != len(quiere) {
			t.Errorf("evento = %s/%s/%s %v, quiere cuentas/CuentaConfirmada/sub-ana %v", evento.Tema(), evento.Tipo(), evento.Grupo(), datos, quiere)
		}
		for clave, valor := range quiere {
			if datos[clave] != valor {
				t.Errorf("datos[%q] = %q, quiere %q", clave, datos[clave], valor)
			}
		}
	})

	t.Run("si el disparador se repite no duplica el perfil ni el aviso", func(t *testing.T) {
		perfiles := nuevosPerfiles(pendienteDeAna())
		confirmacion := aplicacion.NuevaConfirmacion(perfiles, descifradorDePrueba{})

		for range 2 {
			if err := confirmacion.Confirmar(t.Context(), "sub-ana"); err != nil {
				t.Fatalf("Confirmar() = %v, quiere nil", err)
			}
		}
		if len(perfiles.perfiles) != 1 || len(perfiles.eventos) != 1 {
			t.Errorf("perfiles = %d, eventos = %d; quiere 1 y 1", len(perfiles.perfiles), len(perfiles.eventos))
		}
	})

	t.Run("un documento que otra cuenta confirmó primero falla y Cognito no confirma", func(t *testing.T) {
		perfiles := nuevosPerfiles(pendienteDeAna())
		perfiles.perfiles["sub-otra"] = aplicacion.Pendiente{Usuario: "sub-otra", Huella: []byte("huella:DNI 45678912")}
		confirmacion := aplicacion.NuevaConfirmacion(perfiles, descifradorDePrueba{})

		if err := confirmacion.Confirmar(t.Context(), "sub-ana"); !errors.Is(err, dominio.ErrDocumentoRegistrado) {
			t.Errorf("Confirmar() = %v, quiere ErrDocumentoRegistrado", err)
		}
		if len(perfiles.eventos) != 0 {
			t.Error("no debe avisar una cuenta que no se confirmó")
		}
	})

	t.Run("si KMS falla no deja nada a medias", func(t *testing.T) {
		perfiles := nuevosPerfiles(pendienteDeAna())
		confirmacion := aplicacion.NuevaConfirmacion(perfiles, descifradorDePrueba{falla: errCaido})

		if err := confirmacion.Confirmar(t.Context(), "sub-ana"); !errors.Is(err, errCaido) {
			t.Errorf("Confirmar() = %v, quiere errCaido", err)
		}
		if len(perfiles.perfiles) != 0 || len(perfiles.pendientes) != 1 {
			t.Error("con un error el registro debe quedar pendiente para el reintento")
		}
	})
}
