// Package postgres guarda y lee las rutas, los buses y las salidas en PostgreSQL.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	eventosdominio "github.com/andr2116d/puriy/backend/internal/eventos/dominio"
	eventospostgres "github.com/andr2116d/puriy/backend/internal/eventos/postgres"
	"github.com/andr2116d/puriy/backend/internal/programacion/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

const (
	codigoSinReferencia = "23503"
	codigoExclusion     = "23P01"
	// Número del candado que hace esperar a una carga inicial mientras corre otra.
	candadoCargaInicial = 2_026_002
)

var (
	_ aplicacion.Base               = (*Repositorio)(nil)
	_ aplicacion.BaseDeCarga        = (*Repositorio)(nil)
	_ aplicacion.Consultas          = (*Repositorio)(nil)
	_ aplicacion.Transaccion        = (*transaccion)(nil)
	_ aplicacion.TransaccionDeCarga = (*transaccion)(nil)
)

type Repositorio struct {
	pool *pgxpool.Pool
}

func NuevoRepositorio(pool *pgxpool.Pool) *Repositorio {
	return &Repositorio{pool: pool}
}

func (r *Repositorio) EnTransaccion(ctx context.Context, hacer func(aplicacion.Transaccion) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		return hacer(&transaccion{tx: tx})
	})
}

// EnTransaccionDeCarga toma un candado de la transacción antes de empezar, así una segunda carga
// espera a que termine la primera y encuentra sus rutas.
func (r *Repositorio) EnTransaccionDeCarga(ctx context.Context, hacer func(aplicacion.TransaccionDeCarga) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", candadoCargaInicial); err != nil {
			return fmt.Errorf("esperar a otra carga inicial: %w", err)
		}
		return hacer(&transaccion{tx: tx})
	})
}

func (r *Repositorio) Tarifas(ctx context.Context, salidaID int64) ([]dominio.Tarifa, error) {
	var existe bool
	if err := r.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM salidas WHERE id = $1)", salidaID).Scan(&existe); err != nil {
		return nil, fmt.Errorf("buscar la salida %d: %w", salidaID, err)
	}
	if !existe {
		return nil, fmt.Errorf("salida %d: %w", salidaID, dominio.ErrNoExiste)
	}
	filas, err := r.pool.Query(ctx, "SELECT origen, destino, tipo_asiento, precio_centimos FROM tarifas WHERE salida_id = $1", salidaID)
	if err != nil {
		return nil, fmt.Errorf("leer las tarifas de la salida %d: %w", salidaID, err)
	}
	return pgx.CollectRows(filas, func(fila pgx.CollectableRow) (dominio.Tarifa, error) {
		var t dominio.Tarifa
		err := fila.Scan(&t.Tramo.Origen, &t.Tramo.Destino, &t.TipoAsiento, &t.PrecioCentimos)
		return t, err
	})
}

// Salidas devuelve las que todavía no salen, de la más próxima a la más lejana.
func (r *Repositorio) Salidas(ctx context.Context, limite int) ([]aplicacion.ResumenSalida, error) {
	filas, err := r.pool.Query(ctx, `
		SELECT s.id, r.nombre, b.placa, s.sale_en, s.llega_en, s.cancelada,
			(SELECT count(DISTINCT v.asiento) FROM asientos_vendidos v WHERE v.salida_id = s.id)
		FROM salidas s
		JOIN rutas r ON r.id = s.ruta_id
		JOIN buses b ON b.id = s.bus_id
		WHERE s.sale_en > now()
		ORDER BY s.sale_en, s.id
		LIMIT $1`, limite)
	if err != nil {
		return nil, fmt.Errorf("leer las salidas: %w", err)
	}
	return pgx.CollectRows(filas, func(fila pgx.CollectableRow) (aplicacion.ResumenSalida, error) {
		var s aplicacion.ResumenSalida
		err := fila.Scan(&s.ID, &s.Ruta, &s.Placa, &s.SaleEn, &s.LlegaEn, &s.Cancelada, &s.Vendidos)
		return s, err
	})
}

type transaccion struct {
	tx pgx.Tx
}

func (t *transaccion) BloquearSalida(ctx context.Context, id int64) (aplicacion.Salida, error) {
	var s aplicacion.Salida
	err := t.tx.QueryRow(ctx, "SELECT id, ruta_id, bus_id, sale_en, llega_en, cancelada FROM salidas WHERE id = $1 FOR UPDATE", id).
		Scan(&s.ID, &s.RutaID, &s.BusID, &s.SaleEn, &s.LlegaEn, &s.Cancelada)
	if errors.Is(err, pgx.ErrNoRows) {
		return aplicacion.Salida{}, fmt.Errorf("salida %d: %w", id, dominio.ErrNoExiste)
	}
	return s, err
}

func (t *transaccion) AsientosVendidos(ctx context.Context, salidaID int64) ([]int, error) {
	filas, err := t.tx.Query(ctx, "SELECT DISTINCT asiento FROM asientos_vendidos WHERE salida_id = $1 ORDER BY asiento", salidaID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowTo[int])
}

func (t *transaccion) AsientosDelBus(ctx context.Context, busID int64) ([]int, error) {
	var existe bool
	if err := t.tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM buses WHERE id = $1)", busID).Scan(&existe); err != nil {
		return nil, err
	}
	if !existe {
		return nil, fmt.Errorf("bus %d: %w", busID, dominio.ErrNoExiste)
	}
	filas, err := t.tx.Query(ctx, "SELECT numero FROM asientos WHERE bus_id = $1 ORDER BY numero", busID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowTo[int])
}

func (t *transaccion) CambiarBus(ctx context.Context, salidaID, busID int64) error {
	_, err := t.tx.Exec(ctx, "UPDATE salidas SET bus_id = $2 WHERE id = $1", salidaID, busID)
	return traducir(err)
}

func (t *transaccion) Ruta(ctx context.Context, id int64) (dominio.Ruta, error) {
	filas, err := t.tx.Query(ctx, `
		SELECT r.nombre, te.nombre, p.minutos_desde_anterior
		FROM rutas r
		JOIN paradas p ON p.ruta_id = r.id
		JOIN terminales te ON te.id = p.terminal_id
		WHERE r.id = $1
		ORDER BY p.orden`, id)
	if err != nil {
		return dominio.Ruta{}, err
	}
	var nombre string
	paradas, err := pgx.CollectRows(filas, func(fila pgx.CollectableRow) (dominio.Parada, error) {
		var p dominio.Parada
		err := fila.Scan(&nombre, &p.Terminal, &p.MinutosDesdeAnterior)
		return p, err
	})
	if err != nil {
		return dominio.Ruta{}, err
	}
	if len(paradas) == 0 {
		return dominio.Ruta{}, fmt.Errorf("ruta %d: %w", id, dominio.ErrNoExiste)
	}
	return dominio.Ruta{Nombre: nombre, Paradas: paradas}, nil
}

// CrearSalidas manda todas las salidas juntas y después copia sus tarifas, porque una carga puede
// tener cientos de salidas y miles de tarifas.
func (t *transaccion) CrearSalidas(ctx context.Context, salidas []aplicacion.NuevaSalida) ([]int64, error) {
	lote := &pgx.Batch{}
	for _, s := range salidas {
		lote.Queue("INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1, $2, $3, $4) RETURNING id", s.RutaID, s.BusID, s.SaleEn, s.LlegaEn)
	}
	resultados := t.tx.SendBatch(ctx, lote)
	ids := make([]int64, len(salidas))
	for i := range salidas {
		if err := resultados.QueryRow().Scan(&ids[i]); err != nil {
			return nil, errors.Join(traducir(err), resultados.Close())
		}
	}
	if err := resultados.Close(); err != nil {
		return nil, traducir(err)
	}
	var tarifas [][]any
	for i, s := range salidas {
		for _, tarifa := range s.Tarifas {
			tarifas = append(tarifas, []any{ids[i], tarifa.Tramo.Origen, tarifa.Tramo.Destino, tarifa.TipoAsiento, tarifa.PrecioCentimos})
		}
	}
	columnas := []string{"salida_id", "origen", "destino", "tipo_asiento", "precio_centimos"}
	if _, err := t.tx.CopyFrom(ctx, pgx.Identifier{"tarifas"}, columnas, pgx.CopyFromRows(tarifas)); err != nil {
		return nil, fmt.Errorf("guardar las tarifas: %w", err)
	}
	return ids, nil
}

func (t *transaccion) Reprogramar(ctx context.Context, salidaID int64, saleEn, llegaEn time.Time) error {
	_, err := t.tx.Exec(ctx, "UPDATE salidas SET sale_en = $2, llega_en = $3 WHERE id = $1", salidaID, saleEn, llegaEn)
	return traducir(err)
}

func (t *transaccion) Cancelar(ctx context.Context, salidaID int64) error {
	_, err := t.tx.Exec(ctx, "UPDATE salidas SET cancelada = true WHERE id = $1", salidaID)
	return err
}

func (t *transaccion) TerminalDeParada(ctx context.Context, salidaID int64, orden int) (dominio.Terminal, error) {
	var terminal dominio.Terminal
	err := t.tx.QueryRow(ctx, `
		SELECT te.id, te.nombre, te.ciudad
		FROM salidas s
		JOIN paradas p ON p.ruta_id = s.ruta_id AND p.orden = $2
		LEFT JOIN terminales_de_salida r ON r.salida_id = s.id AND r.orden = p.orden
		JOIN terminales te ON te.id = COALESCE(r.terminal_id, p.terminal_id)
		WHERE s.id = $1`, salidaID, orden).Scan(&terminal.ID, &terminal.Nombre, &terminal.Ciudad)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Terminal{}, fmt.Errorf("parada %d de la salida %d: %w", orden, salidaID, dominio.ErrNoExiste)
	}
	return terminal, err
}

func (t *transaccion) Terminal(ctx context.Context, id int64) (dominio.Terminal, error) {
	terminal := dominio.Terminal{ID: id}
	err := t.tx.QueryRow(ctx, "SELECT nombre, ciudad FROM terminales WHERE id = $1", id).Scan(&terminal.Nombre, &terminal.Ciudad)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Terminal{}, fmt.Errorf("terminal %d: %w", id, dominio.ErrNoExiste)
	}
	return terminal, err
}

func (t *transaccion) CambiarTerminal(ctx context.Context, salidaID int64, orden int, terminalID int64) error {
	_, err := t.tx.Exec(ctx, `
		INSERT INTO terminales_de_salida (salida_id, orden, terminal_id) VALUES ($1, $2, $3)
		ON CONFLICT (salida_id, orden) DO UPDATE SET terminal_id = excluded.terminal_id`, salidaID, orden, terminalID)
	return traducir(err)
}

func (t *transaccion) GuardarFoto(ctx context.Context, busID int64, clave string) error {
	_, err := t.tx.Exec(ctx, "INSERT INTO fotos_bus (clave, bus_id) VALUES ($1, $2)", clave, busID)
	return traducir(err)
}

func (t *transaccion) RegistrarCambio(ctx context.Context, cambio aplicacion.Cambio) error {
	detalle, err := json.Marshal(cambio.Detalle)
	if err != nil {
		return fmt.Errorf("armar el detalle del cambio: %w", err)
	}
	_, err = t.tx.Exec(ctx, "INSERT INTO cambios (entidad, entidad_id, accion, hecho_por, detalle) VALUES ($1, $2, $3, $4, $5)",
		cambio.Entidad, cambio.EntidadID, cambio.Accion, cambio.HechoPor, detalle)
	return err
}

// salidaModificada es el contenido que leen quienes avisan a los pasajeros.
type salidaModificada struct {
	SalidaID    int64      `json:"salidaId"`
	Motivo      string     `json:"motivo"`
	SaleEnAntes time.Time  `json:"saleEnAntes"`
	SaleEn      *time.Time `json:"saleEn,omitempty"`
	Parada      int        `json:"parada,omitempty"`
	Terminal    string     `json:"terminal,omitempty"`
}

func (t *transaccion) GuardarSalidaModificada(ctx context.Context, evento aplicacion.SalidaModificada) error {
	contenido := salidaModificada{
		SalidaID: evento.SalidaID, Motivo: evento.Motivo, SaleEnAntes: evento.SaleEnAntes,
		Parada: evento.Parada, Terminal: evento.Terminal,
	}
	if !evento.SaleEn.IsZero() {
		contenido.SaleEn = &evento.SaleEn
	}
	texto, err := json.Marshal(contenido)
	if err != nil {
		return fmt.Errorf("armar el evento: %w", err)
	}
	// El grupo es la salida, así los avisos de una misma salida llegan en el orden en que pasaron.
	nuevo, err := eventosdominio.Nuevo("salidas", "SalidaModificada", strconv.FormatInt(evento.SalidaID, 10), texto)
	if err != nil {
		return err
	}
	return eventospostgres.Guardar(ctx, t.tx, nuevo)
}

func (t *transaccion) HayRutas(ctx context.Context) (bool, error) {
	var hay bool
	err := t.tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM rutas)").Scan(&hay)
	return hay, err
}

func (t *transaccion) GuardarTerminal(ctx context.Context, terminal dominio.Terminal) error {
	// Una terminal que ya existe solo recibe la dirección y la referencia si no tenía dirección: así se
	// completan las cargadas antes de que existieran, sin pisar lo que alguien ya escribió.
	_, err := t.tx.Exec(ctx, `
		INSERT INTO terminales (nombre, ciudad, direccion, referencia) VALUES ($1, $2, $3, $4)
		ON CONFLICT (nombre) DO UPDATE SET direccion = EXCLUDED.direccion, referencia = EXCLUDED.referencia
		WHERE terminales.direccion = ''`,
		terminal.Nombre, terminal.Ciudad, terminal.Direccion, terminal.Referencia)
	return err
}

func (t *transaccion) GuardarRuta(ctx context.Context, ruta dominio.Ruta) (int64, error) {
	var id int64
	if err := t.tx.QueryRow(ctx, "INSERT INTO rutas (nombre) VALUES ($1) RETURNING id", ruta.Nombre).Scan(&id); err != nil {
		return 0, err
	}
	for i, p := range ruta.Paradas {
		resultado, err := t.tx.Exec(ctx, `
			INSERT INTO paradas (ruta_id, orden, terminal_id, minutos_desde_anterior)
			SELECT $1, $2, id, $4 FROM terminales WHERE nombre = $3`, id, i+1, p.Terminal, p.MinutosDesdeAnterior)
		if err != nil {
			return 0, fmt.Errorf("guardar la parada %s: %w", p.Terminal, err)
		}
		// Si la terminal no existe, el INSERT con SELECT no agrega nada y no falla; sin esta revisión
		// la ruta quedaría con paradas de menos.
		if resultado.RowsAffected() == 0 {
			return 0, fmt.Errorf("terminal %s: %w", p.Terminal, dominio.ErrNoExiste)
		}
	}
	return id, nil
}

func (t *transaccion) GuardarBus(ctx context.Context, bus dominio.Bus) (int64, error) {
	var id int64
	if err := t.tx.QueryRow(ctx, "INSERT INTO buses (placa, comodidades) VALUES ($1, $2) RETURNING id", bus.Placa, bus.Comodidades).Scan(&id); err != nil {
		return 0, err
	}
	for _, p := range bus.Pisos {
		if _, err := t.tx.Exec(ctx, "INSERT INTO pisos (bus_id, numero, tipo_asiento) VALUES ($1, $2, $3)", id, p.Numero, p.TipoAsiento); err != nil {
			return 0, fmt.Errorf("guardar el piso %d: %w", p.Numero, err)
		}
	}
	asientos := make([][]any, len(bus.Asientos))
	for i, a := range bus.Asientos {
		asientos[i] = []any{id, a.Numero, a.Piso, a.Fila, a.Columna}
	}
	if _, err := t.tx.CopyFrom(ctx, pgx.Identifier{"asientos"}, []string{"bus_id", "numero", "piso", "fila", "columna"}, pgx.CopyFromRows(asientos)); err != nil {
		return 0, fmt.Errorf("guardar los asientos: %w", err)
	}
	return id, nil
}

// traducir convierte las reglas que cuida la base en errores del negocio.
func traducir(err error) error {
	var errPG *pgconn.PgError
	if !errors.As(err, &errPG) {
		return err
	}
	switch errPG.Code {
	case codigoExclusion:
		return fmt.Errorf("%w: %s", dominio.ErrBusOcupado, errPG.Detail)
	case codigoSinReferencia:
		return fmt.Errorf("%w: %s", dominio.ErrNoExiste, errPG.Detail)
	}
	return err
}
