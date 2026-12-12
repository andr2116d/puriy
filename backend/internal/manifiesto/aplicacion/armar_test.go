package aplicacion_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/manifiesto/aplicacion"
	manifiesto "github.com/andr2116d/puriy/backend/internal/manifiesto/dominio"
	reserva "github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

var saleEn = time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC)

type repositorioFalso struct {
	salida     aplicacion.Salida
	embarcados []reserva.Embarcado
}

func (r repositorioFalso) Salida(context.Context, int64) (aplicacion.Salida, error) {
	return r.salida, nil
}

func (r repositorioFalso) Embarcados(context.Context, int64) ([]reserva.Embarcado, error) {
	return r.embarcados, nil
}

// descifradorFalso devuelve los datos tal cual: en la prueba ya vienen como JSON.
type descifradorFalso struct{ falla bool }

func (d descifradorFalso) Descifrar(_ context.Context, datos []byte) ([]byte, error) {
	if d.falla {
		return nil, errors.New("la llave no responde")
	}
	return datos, nil
}

func embarcado(t *testing.T, asiento int, apellidos, nombres, numero string) reserva.Embarcado {
	t.Helper()
	datos, err := json.Marshal(reserva.Pasajero{Asiento: asiento, TipoDocumento: "DNI", NumeroDocumento: numero, Nombres: nombres, Apellidos: apellidos})
	if err != nil {
		t.Fatalf("Marshal() = %v", err)
	}
	return reserva.Embarcado{Asiento: asiento, Datos: datos, Origen: "Lima", Destino: "Trujillo"}
}

func TestArmar(t *testing.T) {
	salida := aplicacion.Salida{Ruta: "Lima - Trujillo", SaleEn: saleEn}

	t.Run("arma una fila por embarcado, con nombre, documento y tramo, en orden de asiento", func(t *testing.T) {
		repositorio := repositorioFalso{salida: salida, embarcados: []reserva.Embarcado{
			embarcado(t, 5, "Paz Soto", "Luis", "87654321"),
			embarcado(t, 2, "Quispe Rojas", "Ana", "12345678"),
		}}

		armado, err := aplicacion.NuevoArmador(repositorio, descifradorFalso{}).Armar(t.Context(), 7)

		if err != nil {
			t.Fatalf("Armar() = %v", err)
		}
		quiere := manifiesto.Nuevo(7, "Lima - Trujillo", saleEn, []manifiesto.Fila{
			{Asiento: 2, Nombre: "Quispe Rojas, Ana", Documento: "DNI 12345678", Tramo: "Lima - Trujillo"},
			{Asiento: 5, Nombre: "Paz Soto, Luis", Documento: "DNI 87654321", Tramo: "Lima - Trujillo"},
		})
		if diferencia := cmp.Diff(quiere, armado); diferencia != "" {
			t.Errorf("Armar() (-quiere +salió):\n%s", diferencia)
		}
	})

	t.Run("una salida sin embarcados da un manifiesto vacío", func(t *testing.T) {
		armado, err := aplicacion.NuevoArmador(repositorioFalso{salida: salida}, descifradorFalso{}).Armar(t.Context(), 7)

		if err != nil {
			t.Fatalf("Armar() = %v", err)
		}
		if armado.SalidaID != 7 || len(armado.Filas) != 0 {
			t.Errorf("Armar() = %+v, quiere un manifiesto vacío de la salida 7", armado)
		}
	})

	t.Run("si no puede descifrar a alguien no arma un manifiesto incompleto", func(t *testing.T) {
		repositorio := repositorioFalso{salida: salida, embarcados: []reserva.Embarcado{embarcado(t, 2, "Quispe Rojas", "Ana", "12345678")}}

		_, err := aplicacion.NuevoArmador(repositorio, descifradorFalso{falla: true}).Armar(t.Context(), 7)

		if err == nil {
			t.Fatal("Armar() = nil, quiere un error")
		}
	})
}
