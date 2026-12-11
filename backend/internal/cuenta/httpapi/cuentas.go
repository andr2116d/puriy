// Package httpapi atiende en HTTP la creación de las cuentas de los pasajeros y la confirmación de su
// correo. Nada de lo que llega en el pedido se escribe en los logs: son datos personales.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
)

// Los datos de una persona, con sus nombres más largos, caben de sobra.
const maximoCuerpo = 4 * 1024

type Cuentas interface {
	Registrar(ctx context.Context, conexion string, r dominio.Registro) error
	ReenviarCodigo(ctx context.Context, conexion, correo string) error
	Confirmar(ctx context.Context, correo, codigo string) error
}

type manejador struct {
	cuentas Cuentas
	// proxies son cuántos saltos de confianza agregan una IP al final de X-Forwarded-For: CloudFront
	// y el balanceador en AWS, ninguno en local.
	proxies int
}

// Registrar conecta las rutas de las cuentas. No piden sesión: quien llega todavía no tiene cuenta.
func Registrar(ruteador *http.ServeMux, cuentas Cuentas, proxiesConfiables int) {
	m := manejador{cuentas: cuentas, proxies: proxiesConfiables}
	ruteador.HandleFunc("POST /api/cuentas", m.crear)
	ruteador.HandleFunc("POST /api/cuentas/confirmacion", m.confirmar)
	ruteador.HandleFunc("POST /api/cuentas/codigo", m.reenviar)
}

type registro struct {
	Nombres         string `json:"nombres"`
	Apellidos       string `json:"apellidos"`
	TipoDocumento   string `json:"tipoDocumento"`
	NumeroDocumento string `json:"numeroDocumento"`
	Celular         string `json:"celular"`
	Correo          string `json:"correo"`
	Contrasena      string `json:"contrasena"`
	Terminos        string `json:"terminos"`
}

type confirmacion struct {
	Correo string `json:"correo"`
	Codigo string `json:"codigo"`
}

func (m manejador) crear(w http.ResponseWriter, r *http.Request) {
	var cuerpo registro
	if !leer(w, r, &cuerpo) {
		return
	}
	nuevo := dominio.Registro(cuerpo)
	if err := m.cuentas.Registrar(r.Context(), m.conexion(r), nuevo); err != nil {
		responderError(w, r, err, nuevo.Normalizar().TipoDocumento, "No pudimos crear tu cuenta. Intenta de nuevo en unos minutos.")
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (m manejador) confirmar(w http.ResponseWriter, r *http.Request) {
	var cuerpo confirmacion
	if !leer(w, r, &cuerpo) {
		return
	}
	if err := m.cuentas.Confirmar(r.Context(), cuerpo.Correo, cuerpo.Codigo); err != nil {
		responderError(w, r, err, "", "No pudimos confirmar tu correo. Intenta de nuevo en unos minutos.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m manejador) reenviar(w http.ResponseWriter, r *http.Request) {
	var cuerpo confirmacion
	if !leer(w, r, &cuerpo) {
		return
	}
	if err := m.cuentas.ReenviarCodigo(r.Context(), m.conexion(r), cuerpo.Correo); err != nil {
		responderError(w, r, err, "", "No pudimos mandar el código. Intenta de nuevo en unos minutos.")
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

// conexion es la IP de quien pide. Las IP que agregan los saltos de confianza van al final de
// X-Forwarded-For; lo que esté a la izquierda pudo escribirlo cualquiera.
func (m manejador) conexion(r *http.Request) string {
	if m.proxies > 0 {
		saltos := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if len(saltos) >= m.proxies {
			if ip := strings.TrimSpace(saltos[len(saltos)-m.proxies]); ip != "" {
				return ip
			}
		}
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

func leer(w http.ResponseWriter, r *http.Request, destino any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximoCuerpo)).Decode(destino); err != nil {
		responder(w, r, http.StatusBadRequest, map[string]string{"error": "El pedido no es válido."})
		return false
	}
	return true
}

type rechazo struct {
	regla   error
	estado  int
	codigo  string
	mensaje string
}

// rechazos son las reglas que la persona puede encontrar; la web decide por el código, no por el
// texto.
func rechazos() []rechazo {
	return []rechazo{
		{dominio.ErrDocumentoRegistrado, http.StatusConflict, "documento-registrado", "Ya existe una cuenta con este documento."},
		{dominio.ErrCorreoRegistrado, http.StatusConflict, "correo-registrado", "Ya existe una cuenta con este correo."},
		{dominio.ErrCodigoInvalido, http.StatusUnprocessableEntity, "codigo-invalido", "El código no coincide. Revísalo en tu correo."},
		{dominio.ErrCodigoVencido, http.StatusUnprocessableEntity, "codigo-vencido", "El código venció. Pide uno nuevo."},
	}
}

func responderError(w http.ResponseWriter, r *http.Request, err error, tipoDocumento, caido string) {
	var invalidos dominio.DatosInvalidos
	if errors.As(err, &invalidos) {
		campos := make(map[string]string, len(invalidos))
		for campo, regla := range invalidos {
			campos[campo] = mensajeDeCampo(campo, regla, tipoDocumento)
		}
		responder(w, r, http.StatusBadRequest, map[string]any{"error": "Revisa los datos marcados.", "codigo": "datos-invalidos", "campos": campos})
		return
	}
	if errors.Is(err, dominio.ErrDemasiadosIntentos) {
		responderDemasiados(w, r)
		return
	}
	for _, regla := range rechazos() {
		if errors.Is(err, regla.regla) {
			responder(w, r, regla.estado, map[string]string{"error": regla.mensaje, "codigo": regla.codigo})
			return
		}
	}
	slog.ErrorContext(r.Context(), "falló la cuenta del pasajero", "ruta", r.Pattern, "error", err)
	responder(w, r, http.StatusServiceUnavailable, map[string]string{"error": caido, "codigo": "no-disponible"})
}

// responderDemasiados distingue el límite de la conexión, que vale una hora, del de los códigos
// equivocados, que se libera pidiendo otro.
func responderDemasiados(w http.ResponseWriter, r *http.Request) {
	if r.Pattern == "POST /api/cuentas/confirmacion" {
		responder(w, r, http.StatusTooManyRequests, map[string]string{"error": "Te equivocaste demasiadas veces. Pide un código nuevo.", "codigo": "codigo-bloqueado"})
		return
	}
	responder(w, r, http.StatusTooManyRequests, map[string]string{"error": "Hiciste demasiados intentos. Vuelve a intentarlo en una hora.", "codigo": "demasiados-intentos"})
}

// mensajeDeCampo es lo que se le dice a la persona junto al campo; los mismos textos que muestra la
// web mientras escribe.
func mensajeDeCampo(campo string, regla error, tipoDocumento string) string {
	if campo == "numeroDocumento" {
		return mensajeDeDocumento(tipoDocumento)
	}
	mensajes := map[string]string{
		"nombres":    "Escribe tus nombres, hasta 50 letras.",
		"apellidos":  "Escribe tus apellidos, hasta 50 letras.",
		"celular":    "El celular debe tener 9 dígitos y empezar con 9.",
		"correo":     "Revisa el correo.",
		"contrasena": "La contraseña debe tener de 8 a 64 caracteres, con al menos una letra y un número.",
		"terminos":   "Acepta los términos y la política de privacidad.",
	}
	if mensaje, conocido := mensajes[campo]; conocido {
		return mensaje
	}
	return regla.Error()
}

func mensajeDeDocumento(tipo string) string {
	switch tipo {
	case "CE":
		return "El carné de extranjería debe tener de 9 a 12 letras o números."
	case "PAS":
		return "El pasaporte debe tener de 6 a 12 letras o números."
	}
	return "El DNI debe tener 8 dígitos."
}

func responder(w http.ResponseWriter, r *http.Request, estado int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		slog.ErrorContext(r.Context(), "falló la respuesta", "ruta", r.Pattern, "error", err)
	}
}
