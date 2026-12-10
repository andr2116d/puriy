package main

import (
	"testing"
)

func TestConstruir(t *testing.T) {
	if _, err := construir(t.Context(), func(string) string { return "" }); err == nil {
		t.Error("construir() sin TIEMPO_REAL_URL = nil, quiere un error")
	}
}
