package cognito_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/acceso/cognito"
	"github.com/andr2116d/puriy/backend/internal/acceso/dominio"
)

const (
	emisorPasajeros  = "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Pasajeros"
	emisorPersonal   = "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Personal"
	clientePasajeros = "cliente-pasajeros"
	clientePersonal  = "cliente-personal"
)

var ahora = time.Date(2026, 12, 8, 20, 0, 0, 0, time.UTC)

type llave struct {
	id      string
	privada *rsa.PrivateKey
}

func nuevaLlave(t *testing.T, id string) llave {
	t.Helper()
	privada, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generar llave: %v", err)
	}
	return llave{id: id, privada: privada}
}

// servidorLlaves publica las llaves públicas como lo hace Cognito y cuenta cuántas veces se las piden.
type servidorLlaves struct {
	mu      sync.Mutex
	llaves  []llave
	caido   bool
	pedidos atomic.Int32
	*httptest.Server
}

func nuevoServidorLlaves(t *testing.T, llaves ...llave) *servidorLlaves {
	t.Helper()
	s := &servidorLlaves{llaves: llaves}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		s.pedidos.Add(1)
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.caido {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		var claves []map[string]string
		for _, l := range s.llaves {
			claves = append(claves, map[string]string{
				"kty": "RSA",
				"alg": "RS256",
				"use": "sig",
				"kid": l.id,
				"n":   base64.RawURLEncoding.EncodeToString(l.privada.N.Bytes()),
				"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(l.privada.E)).Bytes()),
			})
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"keys": claves}); err != nil {
			t.Errorf("publicar llaves: %v", err)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *servidorLlaves) cambiar(caido bool, llaves ...llave) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.caido = caido
	if len(llaves) > 0 {
		s.llaves = llaves
	}
}

func firmar(t *testing.T, l llave, alg string, datos map[string]any) string {
	t.Helper()
	cabecera, err := json.Marshal(map[string]string{"alg": alg, "kid": l.id})
	if err != nil {
		t.Fatalf("armar cabecera: %v", err)
	}
	cuerpo, err := json.Marshal(datos)
	if err != nil {
		t.Fatalf("armar datos: %v", err)
	}
	firmado := base64.RawURLEncoding.EncodeToString(cabecera) + "." + base64.RawURLEncoding.EncodeToString(cuerpo)
	resumen := sha256.Sum256([]byte(firmado))
	firma, err := rsa.SignPKCS1v15(rand.Reader, l.privada, crypto.SHA256, resumen[:])
	if err != nil {
		t.Fatalf("firmar: %v", err)
	}
	return firmado + "." + base64.RawURLEncoding.EncodeToString(firma)
}

func datosAcceso(emisor, cliente string, emitido time.Time) map[string]any {
	return map[string]any{
		"sub":       "usuario-1",
		"iss":       emisor,
		"client_id": cliente,
		"token_use": "access",
		"iat":       emitido.Unix(),
		"exp":       emitido.Add(time.Hour).Unix(),
	}
}

func nuevoVerificador(servidor *servidorLlaves) *cognito.Verificador {
	return cognito.NuevoVerificador(
		[]cognito.Emisor{
			{URL: emisorPasajeros, URLLlaves: servidor.URL, ClienteID: clientePasajeros},
			{URL: emisorPersonal, URLLlaves: servidor.URL, ClienteID: clientePersonal, Personal: true},
		},
		servidor.Client(),
		func() time.Time { return ahora },
	)
}

func con(datos map[string]any, clave string, valor any) map[string]any {
	copia := make(map[string]any, len(datos)+1)
	for k, v := range datos {
		copia[k] = v
	}
	copia[clave] = valor
	return copia
}

func TestVerificar(t *testing.T) {
	propia := nuevaLlave(t, "llave-1")
	ajena := nuevaLlave(t, "llave-1")
	servidor := nuevoServidorLlaves(t, propia)
	recien := ahora.Add(-time.Minute)
	pasajero := datosAcceso(emisorPasajeros, clientePasajeros, recien)
	personal := datosAcceso(emisorPersonal, clientePersonal, recien)

	pruebas := []struct {
		nombre string
		token  string
		quiere dominio.Identidad
	}{
		{
			nombre: "pasajero válido",
			token:  firmar(t, propia, "RS256", pasajero),
			quiere: dominio.Identidad{UsuarioID: "usuario-1", Rol: dominio.Pasajero},
		},
		{
			nombre: "personal con su grupo",
			token:  firmar(t, propia, "RS256", con(personal, "cognito:groups", []string{"supervisor"})),
			quiere: dominio.Identidad{UsuarioID: "usuario-1", Rol: dominio.Supervisor},
		},
		{
			nombre: "pasajero con un grupo del personal sigue siendo pasajero",
			token:  firmar(t, propia, "RS256", con(pasajero, "cognito:groups", []string{"administracion"})),
			quiere: dominio.Identidad{UsuarioID: "usuario-1", Rol: dominio.Pasajero},
		},
		{
			nombre: "personal sin grupo queda sin rol",
			token:  firmar(t, propia, "RS256", personal),
			quiere: dominio.Identidad{UsuarioID: "usuario-1"},
		},
		{
			nombre: "emitido hace 59 minutos",
			token:  firmar(t, propia, "RS256", datosAcceso(emisorPasajeros, clientePasajeros, ahora.Add(-59*time.Minute))),
			quiere: dominio.Identidad{UsuarioID: "usuario-1", Rol: dominio.Pasajero},
		},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			obtenido, err := nuevoVerificador(servidor).Verificar(t.Context(), p.token)
			if err != nil {
				t.Fatalf("Verificar() error = %v", err)
			}
			if diff := cmp.Diff(p.quiere, obtenido); diff != "" {
				t.Errorf("Verificar() (-quiere +obtenido):\n%s", diff)
			}
		})
	}

	rechazados := []struct {
		nombre string
		token  string
	}{
		{nombre: "firmado por otra llave", token: firmar(t, ajena, "RS256", pasajero)},
		{nombre: "emitido hace 61 minutos", token: firmar(t, propia, "RS256", datosAcceso(emisorPasajeros, clientePasajeros, ahora.Add(-61*time.Minute)))},
		{nombre: "vence justo ahora", token: firmar(t, propia, "RS256", datosAcceso(emisorPasajeros, clientePasajeros, ahora.Add(-time.Hour)))},
		{nombre: "emisor desconocido", token: firmar(t, propia, "RS256", datosAcceso("https://otro.example.com", clientePasajeros, recien))},
		{nombre: "cliente de otro grupo", token: firmar(t, propia, "RS256", datosAcceso(emisorPasajeros, clientePersonal, recien))},
		{nombre: "token de identidad en lugar de acceso", token: firmar(t, propia, "RS256", con(pasajero, "token_use", "id"))},
		{nombre: "sin vencimiento", token: firmar(t, propia, "RS256", con(pasajero, "exp", nil))},
		{nombre: "algoritmo distinto", token: firmar(t, propia, "HS256", pasajero)},
		{nombre: "firma cambiada", token: firmar(t, propia, "RS256", pasajero) + "A"},
		{nombre: "datos cambiados después de firmar", token: cambiarDatos(t, firmar(t, propia, "RS256", pasajero))},
		{nombre: "sin firma", token: strings.Join(strings.Split(firmar(t, propia, "RS256", pasajero), ".")[:2], ".") + "."},
		{nombre: "texto que no es un token", token: "no-es-un-token"},
	}
	for _, r := range rechazados {
		t.Run(r.nombre, func(t *testing.T) {
			_, err := nuevoVerificador(servidor).Verificar(t.Context(), r.token)
			if !errors.Is(err, dominio.ErrSinSesion) {
				t.Errorf("Verificar() error = %v, quiere %v", err, dominio.ErrSinSesion)
			}
		})
	}
}

func cambiarDatos(t *testing.T, token string) string {
	t.Helper()
	partes := strings.Split(token, ".")
	cambiados, err := json.Marshal(datosAcceso(emisorPersonal, clientePersonal, ahora))
	if err != nil {
		t.Fatalf("armar datos: %v", err)
	}
	partes[1] = base64.RawURLEncoding.EncodeToString(cambiados)
	return strings.Join(partes, ".")
}

func TestVerificarGuardaLasLlavesEnMemoria(t *testing.T) {
	propia := nuevaLlave(t, "llave-1")
	servidor := nuevoServidorLlaves(t, propia)
	verificador := nuevoVerificador(servidor)
	token := firmar(t, propia, "RS256", datosAcceso(emisorPasajeros, clientePasajeros, ahora))

	for range 3 {
		if _, err := verificador.Verificar(t.Context(), token); err != nil {
			t.Fatalf("Verificar() error = %v", err)
		}
	}

	if pedidos := servidor.pedidos.Load(); pedidos != 1 {
		t.Errorf("pedidos de llaves = %d, quiere 1", pedidos)
	}
}

func TestVerificarSiCognitoCae(t *testing.T) {
	propia := nuevaLlave(t, "llave-1")
	servidor := nuevoServidorLlaves(t, propia)
	token := firmar(t, propia, "RS256", datosAcceso(emisorPasajeros, clientePasajeros, ahora))

	t.Run("con las llaves en memoria sigue verificando", func(t *testing.T) {
		verificador := nuevoVerificador(servidor)
		if _, err := verificador.Verificar(t.Context(), token); err != nil {
			t.Fatalf("Verificar() error = %v", err)
		}
		servidor.cambiar(true)
		t.Cleanup(func() { servidor.cambiar(false) })

		if _, err := verificador.Verificar(t.Context(), token); err != nil {
			t.Errorf("Verificar() con Cognito caído error = %v, quiere nil", err)
		}
	})

	t.Run("sin llaves en memoria no culpa al token", func(t *testing.T) {
		servidor.cambiar(true)
		t.Cleanup(func() { servidor.cambiar(false) })

		_, err := nuevoVerificador(servidor).Verificar(t.Context(), token)

		if err == nil || errors.Is(err, dominio.ErrSinSesion) {
			t.Errorf("Verificar() error = %v, quiere un error que no sea %v", err, dominio.ErrSinSesion)
		}
	})
}

func TestVerificarConLlaveNueva(t *testing.T) {
	vieja := nuevaLlave(t, "llave-vieja")
	nueva := nuevaLlave(t, "llave-nueva")
	servidor := nuevoServidorLlaves(t, vieja)
	verificador := nuevoVerificador(servidor)
	if _, err := verificador.Verificar(t.Context(), firmar(t, vieja, "RS256", datosAcceso(emisorPasajeros, clientePasajeros, ahora))); err != nil {
		t.Fatalf("Verificar() con la llave vieja error = %v", err)
	}
	servidor.cambiar(false, vieja, nueva)

	_, err := verificador.Verificar(t.Context(), firmar(t, nueva, "RS256", datosAcceso(emisorPasajeros, clientePasajeros, ahora)))

	if err != nil {
		t.Errorf("Verificar() con la llave nueva error = %v, quiere nil", err)
	}
}

func TestVerificarNoPideLlavesPorCadaTokenDesconocido(t *testing.T) {
	propia := nuevaLlave(t, "llave-1")
	desconocida := nuevaLlave(t, "llave-desconocida")
	servidor := nuevoServidorLlaves(t, propia)
	verificador := nuevoVerificador(servidor)
	token := firmar(t, desconocida, "RS256", datosAcceso(emisorPasajeros, clientePasajeros, ahora))

	for range 5 {
		if _, err := verificador.Verificar(t.Context(), token); !errors.Is(err, dominio.ErrSinSesion) {
			t.Fatalf("Verificar() error = %v, quiere %v", err, dominio.ErrSinSesion)
		}
	}

	if pedidos := servidor.pedidos.Load(); pedidos > 2 {
		t.Errorf("pedidos de llaves = %d, quiere como máximo 2", pedidos)
	}
}

func TestVerificarAlMismoTiempo(t *testing.T) {
	propia := nuevaLlave(t, "llave-1")
	servidor := nuevoServidorLlaves(t, propia)
	verificador := nuevoVerificador(servidor)
	token := firmar(t, propia, "RS256", datosAcceso(emisorPasajeros, clientePasajeros, ahora))

	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if _, err := verificador.Verificar(t.Context(), token); err != nil {
				t.Errorf("Verificar() error = %v", err)
			}
		})
	}
	wg.Wait()
}
