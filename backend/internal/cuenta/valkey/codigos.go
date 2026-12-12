// Package valkey guarda en Valkey los códigos que confirman el correo y cuenta los registros de cada
// conexión. Lo guardado vence solo, así no queda nada viejo.
package valkey

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	valkeygo "github.com/valkey-io/valkey-go"

	"github.com/andr2116d/puriy/backend/internal/cuenta/aplicacion"
)

var _ aplicacion.Codigos = (*Codigos)(nil)

// ErrSinConexion avisa que Valkey todavía no responde. Sin él no hay códigos ni límite, así que el
// registro espera en lugar de dejar pasar a todos.
var ErrSinConexion = errors.New("valkey todavía no responde")

// Cada script corre entero en Valkey, así la vigencia nunca queda sin poner aunque la conexión se
// corte a la mitad.
var (
	guardar = valkeygo.NewLuaScript(`redis.call('HSET', KEYS[1], 'h', ARGV[1], 'i', 0)
return redis.call('PEXPIRE', KEYS[1], ARGV[2])`)
	sumarIntento = valkeygo.NewLuaScript(`if redis.call('EXISTS', KEYS[1]) == 1 then
  return redis.call('HINCRBY', KEYS[1], 'i', 1)
end
return 0`)
	contar = valkeygo.NewLuaScript(`local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return n`)
)

// Codigos recibe cómo pedir el cliente de Valkey, que es nil mientras la conexión no se logra.
type Codigos struct {
	cliente func() valkeygo.Client
}

func NuevosCodigos(cliente func() valkeygo.Client) *Codigos {
	return &Codigos{cliente: cliente}
}

func llaveCodigo(correo string) string { return "cuenta:codigo:" + correo }

func (c *Codigos) conectado() (valkeygo.Client, error) {
	cliente := c.cliente()
	if cliente == nil {
		return nil, ErrSinConexion
	}
	return cliente, nil
}

func (c *Codigos) Guardar(ctx context.Context, correo string, huella []byte, vigencia time.Duration) error {
	cliente, err := c.conectado()
	if err != nil {
		return err
	}
	argumentos := []string{string(huella), strconv.FormatInt(vigencia.Milliseconds(), 10)}
	if err := guardar.Exec(ctx, cliente, []string{llaveCodigo(correo)}, argumentos).Error(); err != nil {
		return fmt.Errorf("guardar el código: %w", err)
	}
	return nil
}

func (c *Codigos) Leer(ctx context.Context, correo string) (aplicacion.CodigoGuardado, bool, error) {
	cliente, err := c.conectado()
	if err != nil {
		return aplicacion.CodigoGuardado{}, false, err
	}
	campos, err := cliente.Do(ctx, cliente.B().Hgetall().Key(llaveCodigo(correo)).Build()).AsStrMap()
	if err != nil {
		return aplicacion.CodigoGuardado{}, false, fmt.Errorf("leer el código: %w", err)
	}
	huella, existe := campos["h"]
	if !existe {
		return aplicacion.CodigoGuardado{}, false, nil
	}
	intentos, err := strconv.Atoi(campos["i"])
	if err != nil {
		return aplicacion.CodigoGuardado{}, false, fmt.Errorf("leer los intentos del código: %w", err)
	}
	return aplicacion.CodigoGuardado{Huella: []byte(huella), Intentos: intentos}, true, nil
}

func (c *Codigos) SumarIntento(ctx context.Context, correo string) error {
	cliente, err := c.conectado()
	if err != nil {
		return err
	}
	if err := sumarIntento.Exec(ctx, cliente, []string{llaveCodigo(correo)}, nil).Error(); err != nil {
		return fmt.Errorf("sumar un intento al código: %w", err)
	}
	return nil
}

func (c *Codigos) Borrar(ctx context.Context, correo string) error {
	cliente, err := c.conectado()
	if err != nil {
		return err
	}
	if err := cliente.Do(ctx, cliente.B().Del().Key(llaveCodigo(correo)).Build()).Error(); err != nil {
		return fmt.Errorf("borrar el código: %w", err)
	}
	return nil
}

func (c *Codigos) ContarIntento(ctx context.Context, clave string, ventana time.Duration) (int, error) {
	cliente, err := c.conectado()
	if err != nil {
		return 0, err
	}
	n, err := contar.Exec(ctx, cliente, []string{"cuenta:" + clave}, []string{strconv.FormatInt(ventana.Milliseconds(), 10)}).AsInt64()
	if err != nil {
		return 0, fmt.Errorf("contar el intento: %w", err)
	}
	return int(n), nil
}
