// Package aplicacion genera el boleto de cada pasajero de una venta confirmada.
package aplicacion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/andr2116d/puriy/backend/internal/boleto/dominio"
)

const tipoPDF = "application/pdf"

var ErrVentaNoExiste = errors.New("la venta no existe")

// Venta es lo que el boleto necesita de una venta: su tramo y los asientos que siguen vendidos, con
// los datos de cada pasajero cifrados.
type Venta struct {
	ID       string
	Codigo   string
	Origen   string
	Destino  string
	Terminal string
	Sale     time.Time
	Asientos []Asiento
}

// Asiento es un asiento vendido. Generado dice si su boleto ya está anotado.
type Asiento struct {
	Numero         int
	Piso           int
	Servicio       string
	PrecioCentimos int64
	Datos          []byte
	Generado       bool
}

// Archivo es dónde quedó el boleto de un asiento.
type Archivo struct {
	Asiento int
	Clave   string
}

type Repositorio interface {
	Venta(ctx context.Context, ventaID string) (Venta, error)
	// Anotar guarda los boletos generados. Los que ya estaban se dejan igual.
	Anotar(ctx context.Context, ventaID string, archivos []Archivo, ahora time.Time) error
}

type Descifrador interface {
	Descifrar(ctx context.Context, datos []byte) ([]byte, error)
}

type Firmador interface {
	Firmar(ctx context.Context, mensaje []byte) ([]byte, error)
}

// Dibujante arma el PDF del boleto con el contenido de su QR.
type Dibujante interface {
	Dibujar(boleto dominio.Boleto, qr string) ([]byte, error)
}

type Almacen interface {
	Guardar(ctx context.Context, clave string, contenido []byte, tipoContenido string) error
}

type Generador struct {
	repositorio Repositorio
	descifrador Descifrador
	firmador    Firmador
	dibujante   Dibujante
	almacen     Almacen
	ahora       func() time.Time
}

func NuevoGenerador(repositorio Repositorio, descifrador Descifrador, firmador Firmador, dibujante Dibujante, almacen Almacen, ahora func() time.Time) *Generador {
	return &Generador{repositorio: repositorio, descifrador: descifrador, firmador: firmador, dibujante: dibujante, almacen: almacen, ahora: ahora}
}

// Generar hace el boleto de cada pasajero que todavía no lo tiene y recién al final los anota. Si
// algo falla a mitad, no anota ninguno: el reintento los vuelve a hacer en la misma ruta.
func (g *Generador) Generar(ctx context.Context, ventaID string) error {
	venta, err := g.repositorio.Venta(ctx, ventaID)
	if err != nil {
		return err
	}
	var archivos []Archivo
	for _, asiento := range venta.Asientos {
		if asiento.Generado {
			continue
		}
		boleto, err := Armar(ctx, g.descifrador, venta, asiento)
		if err != nil {
			return fmt.Errorf("armar el boleto del asiento %d: %w", asiento.Numero, err)
		}
		if err := g.guardar(ctx, boleto); err != nil {
			return fmt.Errorf("guardar el boleto del asiento %d: %w", asiento.Numero, err)
		}
		archivos = append(archivos, Archivo{Asiento: boleto.Asiento, Clave: boleto.Clave()})
	}
	// Sin nada nuevo, ya estaban todos o la venta se anuló antes de llegar aquí.
	if len(archivos) == 0 {
		return nil
	}
	return g.repositorio.Anotar(ctx, ventaID, archivos, g.ahora())
}

// Armar junta el viaje de la venta con los datos de un pasajero, que se descifran aquí. Lo usan el
// boleto y el correo, así los dos muestran lo mismo.
func Armar(ctx context.Context, descifrador Descifrador, venta Venta, asiento Asiento) (dominio.Boleto, error) {
	datos, err := descifrador.Descifrar(ctx, asiento.Datos)
	if err != nil {
		return dominio.Boleto{}, err
	}
	var pasajero struct {
		TipoDocumento   string
		NumeroDocumento string
		Nombres         string
		Apellidos       string
	}
	if err := json.Unmarshal(datos, &pasajero); err != nil {
		return dominio.Boleto{}, fmt.Errorf("leer los datos del pasajero: %w", err)
	}
	return dominio.Boleto{
		VentaID: venta.ID, Codigo: venta.Codigo, Asiento: asiento.Numero, Piso: asiento.Piso, Servicio: asiento.Servicio,
		Nombres: pasajero.Nombres, Apellidos: pasajero.Apellidos, TipoDocumento: pasajero.TipoDocumento, NumeroDocumento: pasajero.NumeroDocumento,
		Origen: venta.Origen, Destino: venta.Destino, Terminal: venta.Terminal, Sale: venta.Sale, PrecioCentimos: asiento.PrecioCentimos,
	}, nil
}

func (g *Generador) guardar(ctx context.Context, boleto dominio.Boleto) error {
	firma, err := g.firmador.Firmar(ctx, []byte(boleto.Identificador()))
	if err != nil {
		return err
	}
	pdf, err := g.dibujante.Dibujar(boleto, dominio.ContenidoQR(boleto.Identificador(), firma))
	if err != nil {
		return err
	}
	return g.almacen.Guardar(ctx, boleto.Clave(), pdf, tipoPDF)
}
