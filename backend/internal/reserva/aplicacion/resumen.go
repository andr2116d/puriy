package aplicacion

import (
	"context"
	"slices"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// LectorDeResumen lee los viajes de un titular desde hace 12 meses, también los que vienen y los
// anulados.
type LectorDeResumen interface {
	ViajesDelAnio(ctx context.Context, titular string, ahora time.Time) ([]dominio.Viaje, error)
}

// Resumenes guarda por unos minutos el resumen de cada titular. Es una ayuda: si falla, se responde
// con lo que diga la base.
type Resumenes interface {
	Leer(ctx context.Context, titular string) (dominio.ResumenDeViajes, bool)
	Guardar(ctx context.Context, titular string, resumen dominio.ResumenDeViajes)
	// Olvidar borra lo guardado, para que una compra nueva se vea enseguida.
	Olvidar(ctx context.Context, titular string)
}

// MiResumen atiende a quien tiene cuenta y quiere ver cuánto viaja en un año.
type MiResumen struct {
	lector    LectorDeResumen
	resumenes Resumenes
	ahora     func() time.Time
}

func NuevoMiResumen(lector LectorDeResumen, resumenes Resumenes, ahora func() time.Time) *MiResumen {
	return &MiResumen{lector: lector, resumenes: resumenes, ahora: ahora}
}

// Ver resume los viajes de la cuenta desde hace 12 meses. Con un pago en revisión no se guarda nada: otro
// proceso puede confirmar esa venta y el resumen debe contarla enseguida.
func (m *MiResumen) Ver(ctx context.Context, usuarioID string) (dominio.ResumenDeViajes, error) {
	titular := dominio.TitularDeCuenta(usuarioID)
	if resumen, hay := m.resumenes.Leer(ctx, titular); hay {
		return resumen, nil
	}
	viajes, err := m.lector.ViajesDelAnio(ctx, titular, m.ahora())
	if err != nil {
		return dominio.ResumenDeViajes{}, err
	}
	resumen := dominio.ResumirViajes(viajes)
	enRevision := slices.ContainsFunc(viajes, func(v dominio.Viaje) bool { return v.Estado == dominio.ViajeEnRevision })
	if !enRevision {
		m.resumenes.Guardar(ctx, titular, resumen)
	}
	return resumen, nil
}
