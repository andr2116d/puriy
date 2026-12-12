// Package valkey guarda en Valkey el resumen del panel de cada cuenta y cuenta las búsquedas fallidas
// de cada conexión en «Mis compras». Todo vence solo, así nadie queda bloqueado para siempre.
package valkey

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	valkeygo "github.com/valkey-io/valkey-go"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// ErrSinConexion avisa que Valkey todavía no responde. Sin él no hay cómo frenar a quien prueba al
// azar, así que la búsqueda espera en lugar de dejar pasar a todos.
var ErrSinConexion = errors.New("valkey todavía no responde")

// sumarFallo corre entero en Valkey: la cuenta empieza con su ventana y, al llegar al máximo, se
// cambia por el bloqueo, aunque dos fallos lleguen a la vez.
var sumarFallo = valkeygo.NewLuaScript(`local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
if n >= tonumber(ARGV[2]) then
  redis.call('SET', KEYS[2], 1, 'PX', ARGV[3])
  redis.call('DEL', KEYS[1])
end
return n`)

// Intentos recibe cómo pedir el cliente de Valkey, que es nil mientras la conexión no se logra.
type Intentos struct {
	cliente func() valkeygo.Client
}

func NuevosIntentos(cliente func() valkeygo.Client) *Intentos {
	return &Intentos{cliente: cliente}
}

func llaveFallos(conexion string) string  { return "reserva:fallos:" + conexion }
func llaveBloqueo(conexion string) string { return "reserva:bloqueo:" + conexion }

func (i *Intentos) conectado() (valkeygo.Client, error) {
	cliente := i.cliente()
	if cliente == nil {
		return nil, ErrSinConexion
	}
	return cliente, nil
}

func (i *Intentos) Bloqueada(ctx context.Context, conexion string) (bool, error) {
	cliente, err := i.conectado()
	if err != nil {
		return false, err
	}
	existe, err := cliente.Do(ctx, cliente.B().Exists().Key(llaveBloqueo(conexion)).Build()).AsInt64()
	if err != nil {
		return false, fmt.Errorf("leer el bloqueo de la conexión: %w", err)
	}
	return existe == 1, nil
}

func (i *Intentos) SumarFallo(ctx context.Context, conexion string) error {
	cliente, err := i.conectado()
	if err != nil {
		return err
	}
	argumentos := []string{
		strconv.FormatInt(dominio.VentanaDeIntentos.Milliseconds(), 10),
		strconv.Itoa(dominio.MaximoIntentosFallidos),
		strconv.FormatInt(dominio.BloqueoPorIntentos.Milliseconds(), 10),
	}
	if err := sumarFallo.Exec(ctx, cliente, []string{llaveFallos(conexion), llaveBloqueo(conexion)}, argumentos).Error(); err != nil {
		return fmt.Errorf("sumar un fallo a la conexión: %w", err)
	}
	return nil
}
