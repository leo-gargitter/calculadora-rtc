package tributo

import "testing"

func TestInteiroEValorOuZero(t *testing.T) {
	if got := Inteiro(42); got.Escala() != 0 || got.String() != "42" {
		t.Fatalf("Inteiro(42) = %s (escala %d)", got.String(), got.Escala())
	}
	if got := Inteiro(-7); got.String() != "-7" || got.Escala() != 0 {
		t.Fatalf("Inteiro(-7) = %s (escala %d)", got.String(), got.Escala())
	}
	if got := ValorOuZero(nil); got.String() != "0" || got.Escala() != 0 {
		t.Fatalf("ValorOuZero(nil) = %s (escala %d)", got.String(), got.Escala())
	}
	valor := deveParse(t, "12.34")
	if got := ValorOuZero(&valor); !got.Igual(valor) {
		t.Fatalf("ValorOuZero = %s, quer %s", got.String(), valor.String())
	}

	var zero Decimal
	esperado, err := Zero(0)
	if err != nil {
		t.Fatalf("Zero(0): %v", err)
	}
	if !zero.Igual(esperado) || zero.String() != "0" {
		t.Fatalf("valor zero de Decimal = %s (escala %d), quer %s", zero.String(), zero.Escala(), esperado.String())
	}
}

func TestParseOuZero(t *testing.T) {
	if got := ParseOuZero(" 1.25 "); got.String() != "1.25" {
		t.Fatalf("ParseOuZero válido = %q", got.String())
	}
	for _, entrada := range []string{"", "abc", "1,25"} {
		got := ParseOuZero(entrada)
		if got.Sinal() != 0 || got.Escala() != 0 {
			t.Fatalf("ParseOuZero(%q) = %s (escala %d), quer zero", entrada, got.String(), got.Escala())
		}
	}
}

func TestFormatarMoedaBR(t *testing.T) {
	casos := []struct {
		entrada string
		saida   string
	}{
		{"0", "0,00"},
		{"1234567.89", "1.234.567,89"},
		{"-1234.565", "-1.234,56"},
		{"0.005", "0,00"},
		{"0.015", "0,02"},
		{"999.999", "1.000,00"},
	}
	for _, caso := range casos {
		if got := deveParse(t, caso.entrada).FormatarMoedaBR(); got != caso.saida {
			t.Errorf("FormatarMoedaBR(%q) = %q, quer %q", caso.entrada, got, caso.saida)
		}
	}
	if got := deveParse(t, "1234.567").FormatarMoeda(); got != "1234.57" {
		t.Errorf("FormatarMoeda = %q, quer %q", got, "1234.57")
	}
}

func TestFormatarPercentualBR(t *testing.T) {
	casos := []struct {
		entrada string
		saida   string
	}{
		{"1.04508", "1,0451"},
		{"1.0450", "1,045"},
		{"1.0400", "1,04"},
		{"60", "60,00"},
		{"0.005", "0,005"},
		{"0.015", "0,015"},
	}
	for _, caso := range casos {
		if got := deveParse(t, caso.entrada).FormatarPercentualBR(); got != caso.saida {
			t.Errorf("FormatarPercentualBR(%q) = %q, quer %q", caso.entrada, got, caso.saida)
		}
	}
}
