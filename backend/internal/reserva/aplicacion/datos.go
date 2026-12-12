package aplicacion

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Huellas interface {
	// Huella devuelve siempre lo mismo para los mismos datos, sin dejar saber cuáles son.
	Huella(ctx context.Context, datos []byte) ([]byte, error)
}

// Llaves protege los datos personales antes de que lleguen a la base.
type Llaves interface {
	Cifrar(ctx context.Context, datos []byte) ([]byte, error)
	Huellas
}

type PasajeroProtegido struct {
	Asiento int
	Huella  []byte
	Datos   []byte
}

// ViajerosProtegidos lleva las huellas del correo y del documento de quien compra, con las que se
// cuentan sus compras y se encuentran sus ventas sin descifrar el contacto.
type ViajerosProtegidos struct {
	Pasajeros       []PasajeroProtegido
	Contacto        []byte
	HuellaCorreo    []byte
	HuellaDocumento []byte
}

type Compras interface {
	Compra(ctx context.Context, compraID, titular string) (dominio.Compra, error)
	// GuardarViajeros reemplaza los datos de la compra. Falla con dominio.ErrDocumentoRepetido si un
	// documento ya viaja en un tramo que se cruza.
	GuardarViajeros(ctx context.Context, compra dominio.Compra, protegidos ViajerosProtegidos, ahora time.Time) error
}

type Datos struct {
	compras Compras
	llaves  Llaves
	ahora   func() time.Time
}

func NuevosDatos(compras Compras, llaves Llaves, ahora func() time.Time) *Datos {
	return &Datos{compras: compras, llaves: llaves, ahora: ahora}
}

func (d *Datos) Guardar(ctx context.Context, compraID, titular string, viajeros dominio.Viajeros) error {
	compra, err := d.compras.Compra(ctx, compraID, titular)
	if err != nil {
		return err
	}
	ahora := d.ahora()
	if !compra.Vigente(ahora) {
		return dominio.ErrCompraVencida
	}
	viajeros = normalizar(viajeros)
	asientos := make([]int, len(compra.Asientos))
	for i, a := range compra.Asientos {
		asientos[i] = a.Asiento
	}
	if err := viajeros.Revisar(asientos, ahora); err != nil {
		return err
	}
	protegidos, err := d.proteger(ctx, viajeros)
	if err != nil {
		return fmt.Errorf("proteger los datos de la compra: %w", err)
	}
	return d.compras.GuardarViajeros(ctx, compra, protegidos, ahora)
}

func (d *Datos) proteger(ctx context.Context, viajeros dominio.Viajeros) (ViajerosProtegidos, error) {
	var protegidos ViajerosProtegidos
	for _, p := range viajeros.Pasajeros {
		huella, err := huellaDeDocumento(ctx, d.llaves, p.TipoDocumento, p.NumeroDocumento)
		if err != nil {
			return ViajerosProtegidos{}, err
		}
		datos, err := d.cifrar(ctx, p)
		if err != nil {
			return ViajerosProtegidos{}, err
		}
		protegidos.Pasajeros = append(protegidos.Pasajeros, PasajeroProtegido{Asiento: p.Asiento, Huella: huella, Datos: datos})
	}
	contacto, err := d.cifrar(ctx, struct {
		dominio.Contacto
		RUC string
	}{viajeros.Contacto, viajeros.RUC})
	if err != nil {
		return ViajerosProtegidos{}, err
	}
	protegidos.Contacto = contacto
	if protegidos.HuellaCorreo, err = huellaDeCorreo(ctx, d.llaves, viajeros.Contacto.Correo); err != nil {
		return ViajerosProtegidos{}, err
	}
	if protegidos.HuellaDocumento, err = huellaDeDocumento(ctx, d.llaves, viajeros.Contacto.TipoDocumento, viajeros.Contacto.NumeroDocumento); err != nil {
		return ViajerosProtegidos{}, err
	}
	return protegidos, nil
}

func huellaDeCorreo(ctx context.Context, huellas Huellas, correo string) ([]byte, error) {
	return huellas.Huella(ctx, []byte(correo))
}

// huellaDeDocumento es la misma para un pasajero, para quien compra y para quien busca su compra,
// así una persona se reconoce en los tres papeles.
func huellaDeDocumento(ctx context.Context, huellas Huellas, tipo, numero string) ([]byte, error) {
	return huellas.Huella(ctx, []byte(tipo+" "+numero))
}

func (d *Datos) cifrar(ctx context.Context, valor any) ([]byte, error) {
	texto, err := json.Marshal(valor)
	if err != nil {
		return nil, err
	}
	return d.llaves.Cifrar(ctx, texto)
}

// normalizar deja cada dato escrito siempre igual, así el mismo documento da la misma huella.
func normalizar(v dominio.Viajeros) dominio.Viajeros {
	pasajeros := make([]dominio.Pasajero, len(v.Pasajeros))
	for i, p := range v.Pasajeros {
		p.TipoDocumento = dominio.NormalizarDocumento(p.TipoDocumento)
		p.NumeroDocumento = dominio.NormalizarDocumento(p.NumeroDocumento)
		p.Nombres, p.Apellidos = strings.TrimSpace(p.Nombres), strings.TrimSpace(p.Apellidos)
		pasajeros[i] = p
	}
	v.Pasajeros = pasajeros
	v.Contacto.Correo = dominio.NormalizarCorreo(v.Contacto.Correo)
	v.Contacto.TipoDocumento = dominio.NormalizarDocumento(v.Contacto.TipoDocumento)
	v.Contacto.NumeroDocumento = dominio.NormalizarDocumento(v.Contacto.NumeroDocumento)
	v.Contacto.Celular, v.RUC = strings.TrimSpace(v.Contacto.Celular), strings.TrimSpace(v.RUC)
	return v
}
