package aplicacion_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/comprobante/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/comprobante/dominio"
)

const ventaID = "0190a1b2-0000-7000-8000-000000000001"

var ahora = time.Date(2027, 1, 5, 10, 30, 0, 0, time.UTC)

func TestEmitir(t *testing.T) {
	t.Run("una venta sin RUC sale con boleta al primer pasajero y guarda sus tres archivos", func(t *testing.T) {
		repo, proveedor, almacen := preparar(t, "")
		emisor := aplicacion.NuevoEmisor(repo, descifradorFalso{}, proveedor, almacen, func() time.Time { return ahora })

		if err := emisor.Emitir(t.Context(), ventaID); err != nil {
			t.Fatalf("Emitir() = %v", err)
		}

		quiere := dominio.Comprobante{
			ID: "c-1", VentaID: ventaID, Tipo: dominio.Boleta, Serie: "B001", Numero: 1, Estado: dominio.EnEmision, Fecha: ahora,
			Cliente: dominio.Cliente{TipoDocumento: "DNI", NumeroDocumento: "45678912", Nombre: "Ana María Quispe Rojas"},
			Items: []dominio.Item{
				{Descripcion: "Pasaje Lima - Trujillo, asiento 12", PrecioCentimos: 4500},
				{Descripcion: "Pasaje Lima - Trujillo, asiento 13", PrecioCentimos: 3800},
			},
		}
		if diff := cmp.Diff([]dominio.Comprobante{quiere}, proveedor.enviados); diff != "" {
			t.Errorf("enviado al proveedor (-quiere +obtiene):\n%s", diff)
		}
		claves := quiere.Claves()
		for _, clave := range []string{claves.PDF, claves.XML, claves.Constancia} {
			if _, ok := almacen.archivos[clave]; !ok {
				t.Errorf("falta %s en el almacén; tiene %v", clave, almacen.claves())
			}
		}
		if c := repo.comprobantes["c-1"]; c.Estado != dominio.Emitido || c.claves != claves {
			t.Errorf("comprobante guardado = %+v, quiere emitido con sus claves", c)
		}
	})

	t.Run("una venta con RUC sale con factura en su serie", func(t *testing.T) {
		repo, proveedor, almacen := preparar(t, "20123456789")
		emisor := aplicacion.NuevoEmisor(repo, descifradorFalso{}, proveedor, almacen, func() time.Time { return ahora })

		if err := emisor.Emitir(t.Context(), ventaID); err != nil {
			t.Fatalf("Emitir() = %v", err)
		}

		enviado := proveedor.enviados[0]
		if enviado.Tipo != dominio.Factura || enviado.Serie != "F001" || enviado.Cliente.NumeroDocumento != "20123456789" {
			t.Errorf("enviado = %s %s a %+v, quiere factura F001 al RUC", enviado.Tipo, enviado.Codigo(), enviado.Cliente)
		}
	})

	// CP01 en la aplicación: el mismo evento dos veces deja un solo comprobante.
	t.Run("el mismo evento dos veces no emite dos comprobantes", func(t *testing.T) {
		repo, proveedor, almacen := preparar(t, "")
		emisor := aplicacion.NuevoEmisor(repo, descifradorFalso{}, proveedor, almacen, func() time.Time { return ahora })

		for range 2 {
			if err := emisor.Emitir(t.Context(), ventaID); err != nil {
				t.Fatalf("Emitir() = %v", err)
			}
		}

		if len(proveedor.enviados) != 1 || len(repo.comprobantes) != 1 || repo.series["B001"] != 1 {
			t.Errorf("enviados %d, guardados %d, último B001 %d; quiere 1, 1 y 1", len(proveedor.enviados), len(repo.comprobantes), repo.series["B001"])
		}
	})

	t.Run("si el proveedor falla, el reintento usa el número que ya tenía", func(t *testing.T) {
		repo, proveedor, almacen := preparar(t, "")
		proveedor.fallas = 1
		emisor := aplicacion.NuevoEmisor(repo, descifradorFalso{}, proveedor, almacen, func() time.Time { return ahora })

		if err := emisor.Emitir(t.Context(), ventaID); !errors.Is(err, errCaido) {
			t.Fatalf("Emitir() = %v, quiere el error del proveedor", err)
		}
		if c := repo.comprobantes["c-1"]; c.Estado != dominio.EnEmision {
			t.Errorf("tras la falla el comprobante está %q, quiere en emisión", c.Estado)
		}
		if err := emisor.Emitir(t.Context(), ventaID); err != nil {
			t.Fatalf("reintento: Emitir() = %v", err)
		}

		if repo.series["B001"] != 1 || len(proveedor.enviados) != 1 || proveedor.enviados[0].Codigo() != "B001-1" {
			t.Errorf("último B001 %d, aceptados %v; quiere 1 y solo B001-1", repo.series["B001"], proveedor.enviados)
		}
	})

	t.Run("una venta que no existe no se emite", func(t *testing.T) {
		repo, proveedor, almacen := preparar(t, "")
		emisor := aplicacion.NuevoEmisor(repo, descifradorFalso{}, proveedor, almacen, func() time.Time { return ahora })

		if err := emisor.Emitir(t.Context(), "otra"); !errors.Is(err, aplicacion.ErrVentaNoExiste) {
			t.Errorf("Emitir() = %v, quiere ErrVentaNoExiste", err)
		}
	})
}

func TestAnular(t *testing.T) {
	t.Run("emite la nota de crédito en la serie del comprobante que anula", func(t *testing.T) {
		repo, proveedor, almacen := preparar(t, "")
		emisor := aplicacion.NuevoEmisor(repo, descifradorFalso{}, proveedor, almacen, func() time.Time { return ahora })
		if err := emisor.Emitir(t.Context(), ventaID); err != nil {
			t.Fatalf("Emitir() = %v", err)
		}

		if err := emisor.Anular(t.Context(), ventaID, "Anulación de la operación"); err != nil {
			t.Fatalf("Anular() = %v", err)
		}

		nota := proveedor.enviados[1]
		quiere := &dominio.Referencia{Tipo: dominio.Boleta, Serie: "B001", Numero: 1}
		if nota.Tipo != dominio.NotaCredito || nota.Codigo() != "B001-2" || nota.Motivo != "Anulación de la operación" || !cmp.Equal(quiere, nota.Anula) {
			t.Errorf("nota = %s %s por %q anulando %+v; quiere nota_credito B001-2 que anule B001-1", nota.Tipo, nota.Codigo(), nota.Motivo, nota.Anula)
		}
		if nota.TotalCentimos() != 8300 {
			t.Errorf("la nota devuelve %d céntimos, quiere 8300", nota.TotalCentimos())
		}
	})

	t.Run("dos anulaciones de la misma venta dan una sola nota", func(t *testing.T) {
		repo, proveedor, almacen := preparar(t, "")
		emisor := aplicacion.NuevoEmisor(repo, descifradorFalso{}, proveedor, almacen, func() time.Time { return ahora })
		if err := emisor.Emitir(t.Context(), ventaID); err != nil {
			t.Fatalf("Emitir() = %v", err)
		}

		for range 2 {
			if err := emisor.Anular(t.Context(), ventaID, "Anulación de la operación"); err != nil {
				t.Fatalf("Anular() = %v", err)
			}
		}

		if len(proveedor.enviados) != 2 {
			t.Errorf("enviados %d, quiere el comprobante y una nota", len(proveedor.enviados))
		}
	})

	t.Run("espera a que el comprobante esté emitido", func(t *testing.T) {
		repo, proveedor, almacen := preparar(t, "")
		emisor := aplicacion.NuevoEmisor(repo, descifradorFalso{}, proveedor, almacen, func() time.Time { return ahora })

		if err := emisor.Anular(t.Context(), ventaID, "Anulación de la operación"); !errors.Is(err, aplicacion.ErrSinComprobante) {
			t.Errorf("Anular() = %v, quiere ErrSinComprobante para que la cola lo repita", err)
		}
	})
}

func preparar(t *testing.T, ruc string) (*repositorioFalso, *proveedorFalso, *almacenFalso) {
	t.Helper()
	cifrar := func(valor any) []byte {
		datos, err := json.Marshal(valor)
		if err != nil {
			t.Fatal(err)
		}
		return datos
	}
	venta := aplicacion.Venta{
		ID: ventaID, Origen: "Lima", Destino: "Trujillo",
		Contacto: cifrar(map[string]string{"Correo": "ana@correo.pe", "Celular": "987654321", "RUC": ruc}),
		Asientos: []aplicacion.Asiento{
			{Numero: 12, PrecioCentimos: 4500, Datos: cifrar(map[string]string{"TipoDocumento": "DNI", "NumeroDocumento": "45678912", "Nombres": "Ana María", "Apellidos": "Quispe Rojas"})},
			{Numero: 13, PrecioCentimos: 3800, Datos: cifrar(map[string]string{"TipoDocumento": "DNI", "NumeroDocumento": "41234567", "Nombres": "Luis", "Apellidos": "Quispe"})},
		},
	}
	repo := &repositorioFalso{ventas: map[string]aplicacion.Venta{ventaID: venta}, series: map[string]int{}, comprobantes: map[string]guardado{}}
	return repo, &proveedorFalso{}, &almacenFalso{archivos: map[string][]byte{}}
}

type guardado struct {
	dominio.Comprobante
	claves dominio.Claves
}

type repositorioFalso struct {
	ventas       map[string]aplicacion.Venta
	series       map[string]int
	comprobantes map[string]guardado
}

func (r *repositorioFalso) Venta(_ context.Context, id string) (aplicacion.Venta, error) {
	venta, ok := r.ventas[id]
	if !ok {
		return aplicacion.Venta{}, aplicacion.ErrVentaNoExiste
	}
	return venta, nil
}

func (r *repositorioFalso) Reservar(_ context.Context, venta string, tipo dominio.Tipo, serie string, ahora time.Time) (dominio.Comprobante, error) {
	for _, c := range r.comprobantes {
		if c.VentaID == venta && (c.Tipo == dominio.NotaCredito) == (tipo == dominio.NotaCredito) {
			return c.Comprobante, nil
		}
	}
	r.series[serie]++
	c := dominio.Comprobante{ID: "c-" + string(rune('0'+len(r.comprobantes)+1)), VentaID: venta, Tipo: tipo, Serie: serie, Numero: r.series[serie], Estado: dominio.EnEmision, Fecha: ahora}
	r.comprobantes[c.ID] = guardado{Comprobante: c}
	return c, nil
}

func (r *repositorioFalso) Comprobante(_ context.Context, venta string) (dominio.Comprobante, error) {
	for _, c := range r.comprobantes {
		if c.VentaID == venta && c.Tipo != dominio.NotaCredito {
			return c.Comprobante, nil
		}
	}
	return dominio.Comprobante{}, aplicacion.ErrSinComprobante
}

func (r *repositorioFalso) MarcarEmitido(_ context.Context, id string, claves dominio.Claves, _ time.Time) error {
	c := r.comprobantes[id]
	c.Estado, c.claves = dominio.Emitido, claves
	r.comprobantes[id] = c
	return nil
}

// descifradorFalso deja los datos como llegan: en la prueba van sin cifrar.
type descifradorFalso struct{}

func (descifradorFalso) Descifrar(_ context.Context, datos []byte) ([]byte, error) { return datos, nil }

var errCaido = errors.New("el proveedor respondió 503")

type proveedorFalso struct {
	fallas   int
	enviados []dominio.Comprobante
}

func (p *proveedorFalso) Emitir(_ context.Context, c dominio.Comprobante) (dominio.Archivos, error) {
	if p.fallas > 0 {
		p.fallas--
		return dominio.Archivos{}, errCaido
	}
	p.enviados = append(p.enviados, c)
	return dominio.Archivos{PDF: []byte("%PDF"), XML: []byte("<Invoice/>"), Constancia: []byte("<ApplicationResponse/>")}, nil
}

type almacenFalso struct {
	archivos map[string][]byte
}

func (a *almacenFalso) Guardar(_ context.Context, clave string, contenido []byte, _ string) error {
	a.archivos[clave] = contenido
	return nil
}

func (a *almacenFalso) claves() []string {
	var claves []string
	for clave := range a.archivos {
		claves = append(claves, clave)
	}
	return claves
}
