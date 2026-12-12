package dominio

import "errors"

// Los motivos por los que un boleto no embarca. La pantalla del agente los muestra tal cual.
var (
	ErrBoletoNoExiste = errors.New("no encontramos ese boleto")
	ErrCodigoInvalido = errors.New("el código del boleto no es válido")
	ErrOtraSalida     = errors.New("este boleto es de otra salida")
	ErrBoletoAnulado  = errors.New("este boleto fue anulado")
	ErrBoletoYaUsado  = errors.New("este boleto ya se usó")
)

// Embarcado es quien ya subió al bus: su asiento, sus datos tal como se guardaron (cifrados) y las
// ciudades de su tramo.
type Embarcado struct {
	Asiento int
	Datos   []byte
	Origen  string
	Destino string
}
