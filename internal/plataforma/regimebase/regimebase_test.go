package regimebase

import (
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
)

func TestNovoEPronto(t *testing.T) {
	vazia := Novo(nil)
	if vazia.Catalogo != nil || vazia.Pronto() {
		t.Fatalf("base sem catálogo deveria estar indisponível: %+v", vazia)
	}

	cat := &catalogo.Catalogo{}
	base := Novo(cat)
	if base.Catalogo != cat || !base.Pronto() {
		t.Fatalf("base com catálogo inesperada: %+v", base)
	}
}
