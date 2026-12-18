package regular

import "testing"

func TestValidarDataISORegular(t *testing.T) {
	if err := validarDataISO("2026-06-15"); err != nil {
		t.Fatalf("data válida: %v", err)
	}
	for _, data := range []string{"", "2026-6-15", "2026-06-31", " 2026-06-15"} {
		if err := validarDataISO(data); err == nil {
			t.Errorf("validarDataISO(%q) deveria falhar", data)
		}
	}
}
