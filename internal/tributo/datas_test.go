package tributo

import (
	"errors"
	"testing"
	"time"
)

func TestDataISO(t *testing.T) {
	d, err := DataISO("2028-02-29")
	if err != nil {
		t.Fatalf("DataISO válida: %v", err)
	}
	esperado := time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC)
	if !d.Equal(esperado) {
		t.Fatalf("DataISO = %v, quer %v", d, esperado)
	}

	invalidas := []string{
		"",
		"2026-1-01",
		"2026-13-01",
		"2026-02-29",
		"2026-01-01T00:00:00",
		" 2026-01-01",
		"01/01/2026",
	}
	for _, texto := range invalidas {
		if _, err := DataISO(texto); !errors.Is(err, ErrDataInvalida) {
			t.Errorf("DataISO(%q) = %v, quer ErrDataInvalida", texto, err)
		}
	}
}
