package simples

import "testing"

func TestValidarDataISOSimples(t *testing.T) {
	for _, data := range []string{"2026-06-15", " 2026-06-15 "} {
		if d := validarDataISO(data); d == nil || d.Format("2006-01-02") != "2026-06-15" {
			t.Errorf("validarDataISO(%q) = %v", data, d)
		}
	}
	for _, data := range []string{"", "   ", "2026-6-15", "2026-06-31", "data"} {
		if d := validarDataISO(data); d != nil {
			t.Errorf("validarDataISO(%q) = %v, quer nil", data, d)
		}
	}
}
