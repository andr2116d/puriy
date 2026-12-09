package cognito

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/andr2116d/puriy/backend/internal/acceso/dominio"
)

const (
	vigenciaLlaves = time.Hour
	esperaBusqueda = time.Minute
	maximoLlaves   = 1 << 20
)

// llavero guarda en memoria las llaves públicas de un grupo de usuarios, para no depender de
// Cognito en cada pedido. Es seguro para uso concurrente.
type llavero struct {
	url     string
	cliente *http.Client

	mu             sync.Mutex
	llaves         map[string]*rsa.PublicKey
	cargadas       time.Time
	ultimaBusqueda time.Time
	actualizando   bool
}

// llave devuelve la llave con ese ID. Las llaves se vuelven a pedir cada hora, o antes si llega un
// ID desconocido, porque Cognito puede rotarlas; un ID desconocido solo provoca un pedido por minuto,
// para que tokens inventados no saturen a Cognito.
func (l *llavero) llave(ctx context.Context, id string, ahora time.Time) (*rsa.PublicKey, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.llaves == nil {
		if err := l.cargar(ctx, ahora); err != nil {
			return nil, err
		}
		return l.buscar(id)
	}

	llave, ok := l.llaves[id]
	vencidas := ahora.Sub(l.cargadas) >= vigenciaLlaves
	desconocidaSinBuscar := !ok && ahora.Sub(l.ultimaBusqueda) >= esperaBusqueda
	if l.actualizando || (!vencidas && !desconocidaSinBuscar) {
		return l.buscar(id)
	}

	// Mientras uno actualiza, los demás pedidos siguen con las llaves que ya hay.
	l.actualizando = true
	l.mu.Unlock()
	nuevas, err := l.descargar(ctx)
	l.mu.Lock()
	l.actualizando = false
	if err == nil {
		l.llaves, l.cargadas = nuevas, ahora
	}
	if _, ok = l.llaves[id]; !ok {
		l.ultimaBusqueda = ahora
	}
	if llave != nil {
		return llave, nil
	}
	return l.buscar(id)
}

func (l *llavero) cargar(ctx context.Context, ahora time.Time) error {
	llaves, err := l.descargar(ctx)
	if err != nil {
		return err
	}
	l.llaves, l.cargadas = llaves, ahora
	return nil
}

func (l *llavero) buscar(id string) (*rsa.PublicKey, error) {
	llave, ok := l.llaves[id]
	if !ok {
		return nil, fmt.Errorf("llave %q desconocida: %w", id, dominio.ErrSinSesion)
	}
	return llave, nil
}

func (l *llavero) descargar(ctx context.Context) (llaves map[string]*rsa.PublicKey, err error) {
	pedido, err := http.NewRequestWithContext(ctx, http.MethodGet, l.url, nil)
	if err != nil {
		return nil, fmt.Errorf("armar pedido de llaves: %w", err)
	}
	respuesta, err := l.cliente.Do(pedido)
	if err != nil {
		return nil, fmt.Errorf("pedir llaves: %w", err)
	}
	defer func() {
		if errCerrar := respuesta.Body.Close(); errCerrar != nil && err == nil {
			err = fmt.Errorf("cerrar respuesta de llaves: %w", errCerrar)
		}
	}()
	if respuesta.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pedir llaves: respuesta %d", respuesta.StatusCode)
	}

	var juego struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			Use string `json:"use"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(io.LimitReader(respuesta.Body, maximoLlaves)).Decode(&juego); err != nil {
		return nil, fmt.Errorf("leer llaves: %w", err)
	}

	llaves = make(map[string]*rsa.PublicKey, len(juego.Keys))
	for _, k := range juego.Keys {
		if k.Kty != "RSA" || (k.Use != "" && k.Use != "sig") {
			continue
		}
		llave, err := llavePublica(k.N, k.E)
		if err != nil {
			return nil, fmt.Errorf("leer llave %q: %w", k.Kid, err)
		}
		llaves[k.Kid] = llave
	}
	if len(llaves) == 0 {
		return nil, errors.New("leer llaves: no hay llaves de firma")
	}
	return llaves, nil
}

func llavePublica(modulo, exponente string) (*rsa.PublicKey, error) {
	n, err := base64.RawURLEncoding.DecodeString(modulo)
	if err != nil {
		return nil, fmt.Errorf("módulo: %w", err)
	}
	e, err := base64.RawURLEncoding.DecodeString(exponente)
	if err != nil {
		return nil, fmt.Errorf("exponente: %w", err)
	}
	exp := new(big.Int).SetBytes(e)
	if !exp.IsInt64() || exp.Int64() < 3 || exp.Int64() > 1<<31-1 {
		return nil, errors.New("exponente fuera de rango")
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(exp.Int64())}, nil
}
