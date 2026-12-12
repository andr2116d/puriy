// Package postgres guarda en PostgreSQL los registros que esperan su confirmación y los perfiles de
// los pasajeros.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/cuenta/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
	eventos "github.com/andr2116d/puriy/backend/internal/eventos/dominio"
	eventospostgres "github.com/andr2116d/puriy/backend/internal/eventos/postgres"
)

const codigoRepetido = "23505"

var (
	_ aplicacion.Registros = (*Repositorio)(nil)
	_ aplicacion.Perfiles  = (*Repositorio)(nil)
)

type Repositorio struct {
	pool *pgxpool.Pool
}

func NuevoRepositorio(pool *pgxpool.Pool) *Repositorio {
	return &Repositorio{pool: pool}
}

func (r *Repositorio) DocumentoConCuenta(ctx context.Context, huella []byte) (bool, error) {
	var existe bool
	if err := r.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM perfiles WHERE huella = $1)", huella).Scan(&existe); err != nil {
		return false, fmt.Errorf("buscar el documento en los perfiles: %w", err)
	}
	return existe, nil
}

func (r *Repositorio) GuardarRegistro(ctx context.Context, p aplicacion.Pendiente) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO registros (usuario, huella, datos, terminos_version, terminos_aceptados_en)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (usuario) DO UPDATE SET huella = EXCLUDED.huella, datos = EXCLUDED.datos,
			terminos_version = EXCLUDED.terminos_version, terminos_aceptados_en = EXCLUDED.terminos_aceptados_en,
			creado_en = now()`,
		p.Usuario, p.Huella, p.Datos, p.Terminos, p.AceptadosEn,
	)
	if err != nil {
		return fmt.Errorf("guardar el registro pendiente: %w", err)
	}
	return nil
}

func (r *Repositorio) BorrarRegistro(ctx context.Context, usuario string) error {
	if _, err := r.pool.Exec(ctx, "DELETE FROM registros WHERE usuario = $1", usuario); err != nil {
		return fmt.Errorf("borrar el registro de la cuenta sin confirmar: %w", err)
	}
	return nil
}

func (r *Repositorio) EnTransaccion(ctx context.Context, hacer func(aplicacion.TransaccionPerfiles) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		return hacer(&transaccion{tx: tx})
	})
}

type transaccion struct {
	tx pgx.Tx
}

func (t *transaccion) RegistroPendiente(ctx context.Context, usuario string) (aplicacion.Pendiente, bool, error) {
	p := aplicacion.Pendiente{Usuario: usuario}
	err := t.tx.QueryRow(ctx,
		"SELECT huella, datos, terminos_version, terminos_aceptados_en FROM registros WHERE usuario = $1 FOR UPDATE",
		usuario,
	).Scan(&p.Huella, &p.Datos, &p.Terminos, &p.AceptadosEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return aplicacion.Pendiente{}, false, nil
	}
	if err != nil {
		return aplicacion.Pendiente{}, false, fmt.Errorf("leer el registro pendiente: %w", err)
	}
	return p, true, nil
}

func (t *transaccion) CrearPerfil(ctx context.Context, p aplicacion.Pendiente) error {
	_, err := t.tx.Exec(ctx,
		"INSERT INTO perfiles (usuario, huella, datos, terminos_version, terminos_aceptados_en) VALUES ($1, $2, $3, $4, $5)",
		p.Usuario, p.Huella, p.Datos, p.Terminos, p.AceptadosEn,
	)
	var errPG *pgconn.PgError
	if errors.As(err, &errPG) && errPG.Code == codigoRepetido {
		return dominio.ErrDocumentoRegistrado
	}
	if err != nil {
		return fmt.Errorf("crear el perfil: %w", err)
	}
	return nil
}

func (t *transaccion) BorrarRegistro(ctx context.Context, usuario string) error {
	if _, err := t.tx.Exec(ctx, "DELETE FROM registros WHERE usuario = $1", usuario); err != nil {
		return fmt.Errorf("borrar el registro pendiente: %w", err)
	}
	return nil
}

func (t *transaccion) GuardarEvento(ctx context.Context, e eventos.Evento) error {
	return eventospostgres.Guardar(ctx, t.tx, e)
}
