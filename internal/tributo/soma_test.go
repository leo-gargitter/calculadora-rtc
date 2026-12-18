package tributo

import "testing"

func textoPtr(valor string) *string { return &valor }

func TestSoma(t *testing.T) {
	var soma Soma
	if soma.Texto() != nil || soma.TextoOuZero() != "0.00" || soma.Decimal().Sinal() != 0 {
		t.Fatalf("soma vazia inesperada: texto=%v zero=%q", soma.Texto(), soma.TextoOuZero())
	}
	soma.Adicionar(nil)
	soma.Adicionar(textoPtr("invalido"))
	if soma.Texto() != nil {
		t.Fatalf("valores inválidos não deveriam marcar ocorrência: %q", *soma.Texto())
	}
	soma.Adicionar(textoPtr("1.00"))
	soma.Adicionar(textoPtr("2.345"))
	if got := soma.Texto(); got == nil || *got != "3.34" {
		t.Fatalf("Texto() = %v, quer 3.34", got)
	}
	if got := soma.Decimal(); got.String() != "3.345" {
		t.Fatalf("Decimal() = %s, quer 3.345", got.String())
	}

	var comZero Soma
	comZero.AdicionarOuZero(nil)
	if got := comZero.Texto(); got == nil || *got != "0.00" {
		t.Fatalf("AdicionarOuZero(nil) = %v, quer 0.00", got)
	}
	comZero.AdicionarOuZero(textoPtr("invalid"))
	comZero.AdicionarOuZero(textoPtr("0.015"))
	if got := comZero.Texto(); got == nil || *got != "0.02" {
		t.Fatalf("AdicionarOuZero acumulado = %v, quer 0.02", got)
	}

	var comDecimal Soma
	comDecimal.AdicionarDecimal(Inteiro(2))
	comDecimal.AdicionarDecimal(Inteiro(3))
	if got := comDecimal.Texto(); got == nil || *got != "5.00" {
		t.Fatalf("AdicionarDecimal = %v, quer 5.00", got)
	}
}

func TestTotalizarCampo(t *testing.T) {
	type item struct {
		valor *string
	}
	itens := []item{
		{valor: textoPtr("10.00")},
		{valor: nil},
		{valor: textoPtr("invalido")},
		{valor: textoPtr("5.005")},
	}
	got := TotalizarCampo(itens, func(i item) *string { return i.valor })
	if got == nil || *got != "15.00" {
		t.Fatalf("TotalizarCampo = %v, quer 15.00", got)
	}
	if TotalizarCampo(itens[1:3], func(i item) *string { return i.valor }) != nil {
		t.Fatal("TotalizarCampo sem valores válidos deveria devolver nil")
	}
}
