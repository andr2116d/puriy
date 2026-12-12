package main

import "testing"

// La API toma el secreto como la sesión de un navegador, que tiene de 32 a 64 caracteres. Con otro
// largo, nadie podría pagar el enlace.
func TestSecretoDeEnlace(t *testing.T) {
	uno, otro := secretoDeEnlace(), secretoDeEnlace()
	if len(uno) < 32 || len(uno) > 64 || uno == otro {
		t.Errorf("secretoDeEnlace() = %d caracteres, iguales: %v", len(uno), uno == otro)
	}
}
