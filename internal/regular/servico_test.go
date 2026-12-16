package regular

import (
	"strings"
	"testing"
)

func TestTributacaoRegularInformadaSemExigenciaValidaVinculoTpDoc(t *testing.T) {
	base := func(tributacaoRegular string) string {
		return `{
			"id":"tpdoc-reg","versao":"0.0.1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
			"municipio":4314902,"uf":"RS","tpDoc":55,
			"itens":[{
				"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
				"tributacaoRegular":` + tributacaoRegular + `
			}]
		}`
	}

	_, err := executarOperacaoRegular(t, "calcularRegimeGeral", base(`{"cst":"200","cClassTrib":"200044"}`))
	e, ok := err.(*Erro)
	if !ok || e.Codigo != "REG-029" || e.StatusHTTP() != 422 {
		t.Fatalf("esperava REG-029, obtido: %#v", err)
	}

	_, err = executarOperacaoRegular(t, "calcularRegimeGeral", base(`{"cst":"200","cClassTrib":"999999"}`))
	e, ok = err.(*Erro)
	if !ok || e.Codigo != "REG-005" || e.StatusHTTP() != 422 {
		t.Fatalf("esperava REG-005, obtido: %#v", err)
	}

	_, err = executarOperacaoRegular(t, "calcularRegimeGeral", base(`{"cst":"200","cClassTrib":"200043"}`))
	if err != nil {
		t.Fatalf("classificação regular vinculada deveria ser aceita: %v", err)
	}
}

func TestTributacaoRegularInformadaSemTpDocNaoValidaVinculo(t *testing.T) {
	corpo := `{
		"id":"sem-tpdoc","versao":"0.0.1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
			"tributacaoRegular":{"cst":"200","cClassTrib":"200044"}
		}]
	}`
	if _, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo); err != nil && strings.Contains(err.Error(), "REG-029") {
		t.Fatalf("sem tpDoc não deve validar vínculo: %v", err)
	}
}
