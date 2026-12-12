package dominio_test

import (
	"testing"
	"time"

	peru "github.com/andr2116d/puriy/backend/internal/peru/dominio"
)

func TestLima(t *testing.T) {
	// El Perú no cambia de hora en el año: en enero y en julio está cinco horas detrás de UTC.
	for _, instante := range []time.Time{time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC), time.Date(2027, 7, 10, 12, 0, 0, 0, time.UTC)} {
		if hora := instante.In(peru.Lima()).Hour(); hora != 7 {
			t.Errorf("%v en Lima = %d h, quiere 7 h", instante, hora)
		}
	}
}
