package regular

import "testing"

func TestHelpersDecimais(t *testing.T) {
	if got := decZero(); got.Sinal() != 0 || got.Escala() != 0 {
		t.Fatalf("decZero() = %s (escala %d)", got.String(), got.Escala())
	}
	if got := decInteiro(42); got.String() != "42" || got.Escala() != 0 {
		t.Fatalf("decInteiro(42) = %s (escala %d)", got.String(), got.Escala())
	}
	valor := decInteiro(7)
	if got := decValor(nil); got.Sinal() != 0 {
		t.Fatalf("decValor(nil) = %s", got.String())
	}
	if got := decValor(&valor); !got.Igual(valor) {
		t.Fatalf("decValor = %s, quer %s", got.String(), valor.String())
	}
	if got := decTextoOuZero("invalido"); got.Sinal() != 0 {
		t.Fatalf("decTextoOuZero inválido = %s", got.String())
	}
}
