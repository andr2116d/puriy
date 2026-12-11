// Package cola lee los eventos que SNS entrega en las colas SQS de cada consumidor.
package cola

import "github.com/aws/aws-lambda-go/events"

// Tipo es el tipo del evento, como VentaConfirmada, que el publicador manda como atributo del
// mensaje. Sin el atributo devuelve vacío.
func Tipo(mensaje events.SQSMessage) string {
	atributo, ok := mensaje.MessageAttributes["tipo"]
	if !ok || atributo.StringValue == nil {
		return ""
	}
	return *atributo.StringValue
}
