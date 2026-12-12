package aplicacion_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/manifiesto/aplicacion"
	manifiesto "github.com/andr2116d/puriy/backend/internal/manifiesto/dominio"
)

type armadorFalso struct {
	manifiesto manifiesto.Manifiesto
	err        error
}

func (a armadorFalso) Armar(context.Context, int64) (manifiesto.Manifiesto, error) {
	return a.manifiesto, a.err
}

type almacenFalso struct {
	err       error
	guardados int
	clave     string
	tipo      string
	contenido []byte
}

func (a *almacenFalso) Guardar(_ context.Context, clave string, contenido []byte, tipo string) error {
	a.guardados++
	a.clave, a.contenido, a.tipo = clave, contenido, tipo
	return a.err
}

func TestGenerar(t *testing.T) {
	armado := manifiesto.Nuevo(7, "Lima - Piura", saleEn, []manifiesto.Fila{
		{Asiento: 2, Nombre: "Quispe Rojas, Ana", Documento: "DNI 12345678", Tramo: "Lima - Trujillo"},
	})

	t.Run("imprime el manifiesto y lo guarda siempre con la misma clave", func(t *testing.T) {
		almacen := &almacenFalso{}

		err := aplicacion.NuevoGenerador(armadorFalso{manifiesto: armado}, almacen).Generar(t.Context(), 7)

		if err != nil {
			t.Fatalf("Generar() = %v", err)
		}
		if almacen.clave != "salidas/7/manifiesto.pdf" || almacen.tipo != "application/pdf" || !bytes.HasPrefix(almacen.contenido, []byte("%PDF-1.4")) {
			t.Errorf("guardó %q (%s) con %d bytes", almacen.clave, almacen.tipo, len(almacen.contenido))
		}
		if !bytes.Contains(almacen.contenido, []byte("(Quispe Rojas, Ana)")) {
			t.Error("el PDF no lleva al pasajero embarcado")
		}
	})

	t.Run("si no puede armarlo no guarda nada", func(t *testing.T) {
		almacen := &almacenFalso{}

		err := aplicacion.NuevoGenerador(armadorFalso{err: errors.New("la llave no responde")}, almacen).Generar(t.Context(), 7)

		if err == nil || almacen.guardados != 0 {
			t.Errorf("Generar() = %v, guardó %d veces; quiere un error y 0", err, almacen.guardados)
		}
	})

	t.Run("si el almacén falla devuelve el error para reintentar", func(t *testing.T) {
		almacen := &almacenFalso{err: errors.New("S3 no responde")}

		err := aplicacion.NuevoGenerador(armadorFalso{manifiesto: armado}, almacen).Generar(t.Context(), 7)

		if err == nil {
			t.Fatal("Generar() = nil, quiere un error")
		}
	})
}
