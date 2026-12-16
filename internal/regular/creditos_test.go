package regular

import (
	"encoding/json"
	"strings"
	"testing"
)

type creditoPresumidoEsperado struct {
	VBCCredPres  string `json:"vBCCredPres"`
	CCredPres    int    `json:"cCredPres"`
	GIBSCredPres *struct {
		PCredPres string `json:"pCredPres"`
		VCredPres string `json:"vCredPres"`
	} `json:"gIBSCredPres"`
	GCBSCredPres *struct {
		PCredPres string `json:"pCredPres"`
		VCredPres string `json:"vCredPres"`
	} `json:"gCBSCredPres"`
}

func executarRegimeComCredito(t *testing.T, data string) (creditoPresumidoEsperado, map[string]any) {
	t.Helper()
	corpo := `{
		"id":"credito-1","versao":"1","dhFatoGerador":"` + data + `T00:00:00-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[{
			"numero":1,"ncm":"87044100","cst":"410","cClassTrib":"410016",
			"baseCalculo":1000,"quantidade":1,"unidade":"UN"
		}]
	}`
	obtido, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	var bruto struct {
		Objetos []struct {
			TribCalc struct {
				IBSCBS struct {
					GCredPresOper *creditoPresumidoEsperado `json:"gCredPresOper"`
				} `json:"IBSCBS"`
			} `json:"tribCalc"`
		} `json:"objetos"`
		Total struct {
			TribCalc struct {
				IBSCBSTot struct {
					GIBS struct {
						VCredPres        string `json:"vCredPres"`
						VCredPresCondSus string `json:"vCredPresCondSus"`
					} `json:"gIBS"`
					GCBS struct {
						VCredPres        string `json:"vCredPres"`
						VCredPresCondSus string `json:"vCredPresCondSus"`
					} `json:"gCBS"`
				} `json:"IBSCBSTot"`
			} `json:"tribCalc"`
		} `json:"total"`
	}
	if err := json.Unmarshal([]byte(obtido), &bruto); err != nil {
		t.Fatalf("decode saída: %v corpo=%s", err, obtido)
	}
	if len(bruto.Objetos) != 1 || bruto.Objetos[0].TribCalc.IBSCBS.GCredPresOper == nil {
		t.Fatalf("gCredPresOper ausente: %s", obtido)
	}
	var total map[string]any
	if err := json.Unmarshal([]byte(obtido), &total); err != nil {
		t.Fatalf("decode total: %v", err)
	}
	return *bruto.Objetos[0].TribCalc.IBSCBS.GCredPresOper, total
}

func TestCreditoPresumidoOperacaoResiduos2027(t *testing.T) {
	cred, total := executarRegimeComCredito(t, "2027-01-01")
	if cred.VBCCredPres != "1000.00" || cred.CCredPres != 3 {
		t.Fatalf("cabeçalho do crédito inesperado: %+v", cred)
	}
	if cred.GCBSCredPres == nil || cred.GCBSCredPres.PCredPres != "7.00" || cred.GCBSCredPres.VCredPres != "70.00" {
		t.Fatalf("crédito CBS inesperado: %+v", cred.GCBSCredPres)
	}
	if cred.GIBSCredPres != nil {
		t.Fatalf("crédito IBS não deve existir em 2027: %+v", cred.GIBSCredPres)
	}
	ibs := total["total"].(map[string]any)["tribCalc"].(map[string]any)["IBSCBSTot"].(map[string]any)
	if got := ibs["gCBS"].(map[string]any)["vCredPres"]; got != "70.00" {
		t.Fatalf("total vCredPres CBS=%v", got)
	}
	if got := ibs["gIBS"].(map[string]any)["vCredPres"]; got != "0.00" {
		t.Fatalf("total vCredPres IBS=%v", got)
	}
}

func TestCreditoPresumidoOperacaoResiduos2030(t *testing.T) {
	cred, total := executarRegimeComCredito(t, "2030-01-01")
	if cred.GCBSCredPres == nil || cred.GCBSCredPres.VCredPres != "70.00" {
		t.Fatalf("crédito CBS inesperado: %+v", cred.GCBSCredPres)
	}
	if cred.GIBSCredPres == nil || cred.GIBSCredPres.PCredPres != "2.60" || cred.GIBSCredPres.VCredPres != "26.00" {
		t.Fatalf("crédito IBS inesperado: %+v", cred.GIBSCredPres)
	}
	ibs := total["total"].(map[string]any)["tribCalc"].(map[string]any)["IBSCBSTot"].(map[string]any)
	if got := ibs["gIBS"].(map[string]any)["vCredPres"]; got != "26.00" {
		t.Fatalf("total vCredPres IBS=%v", got)
	}
	if got := ibs["gCBS"].(map[string]any)["vCredPres"]; got != "70.00" {
		t.Fatalf("total vCredPres CBS=%v", got)
	}
}

func TestCreditoPresumidoOperacaoAntesDe2027(t *testing.T) {
	corpo := `{
		"id":"credito-2026","versao":"1","dhFatoGerador":"2026-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[{
			"numero":1,"ncm":"87044100","cst":"410","cClassTrib":"410016",
			"baseCalculo":1000,"quantidade":1,"unidade":"UN"
		}]
	}`
	obtido, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if strings.Contains(obtido, "gCredPresOper") {
		t.Fatalf("não deve emitir crédito antes de 2027: %s", obtido)
	}
}

func TestCreditoPresumidoOperacaoSomaItens(t *testing.T) {
	corpo := `{
		"id":"credito-soma","versao":"1","dhFatoGerador":"2030-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[
			{"numero":1,"ncm":"87044100","cst":"410","cClassTrib":"410016","baseCalculo":1000,"quantidade":1,"unidade":"UN"},
			{"numero":2,"ncm":"87044100","cst":"410","cClassTrib":"410016","baseCalculo":500,"quantidade":1,"unidade":"UN"}
		]
	}`
	obtido, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	for _, trecho := range []string{`"vCredPres":"105.00"`, `"vCredPres":"39.00"`} {
		if !strings.Contains(obtido, trecho) {
			t.Fatalf("totalização de créditos não contém %s: %s", trecho, obtido)
		}
	}
}

func executarCreditoPorClassificacao(t *testing.T, data, classificacao, cst string) (creditoPresumidoEsperado, map[string]any) {
	t.Helper()
	corpo := `{
		"id":"credito-classificacao","versao":"1","dhFatoGerador":"` + data + `T00:00:00-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[{
			"numero":1,"ncm":"87044100","cst":"` + cst + `","cClassTrib":"` + classificacao + `",
			"baseCalculo":1000,"quantidade":1,"unidade":"UN",
			"aliquotasNominais":{"cbs":"8.4","ibsEstadual":"0.05","ibsMunicipal":"0.05"}
		}]
	}`
	obtido, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	var bruto struct {
		Objetos []struct {
			TribCalc struct {
				IBSCBS struct {
					GCredPresOper *creditoPresumidoEsperado `json:"gCredPresOper"`
				} `json:"IBSCBS"`
			} `json:"tribCalc"`
		} `json:"objetos"`
	}
	if err := json.Unmarshal([]byte(obtido), &bruto); err != nil {
		t.Fatalf("decode saída: %v corpo=%s", err, obtido)
	}
	if len(bruto.Objetos) != 1 || bruto.Objetos[0].TribCalc.IBSCBS.GCredPresOper == nil {
		t.Fatalf("gCredPresOper ausente: %s", obtido)
	}
	var total map[string]any
	if err := json.Unmarshal([]byte(obtido), &total); err != nil {
		t.Fatalf("decode total: %v", err)
	}
	return *bruto.Objetos[0].TribCalc.IBSCBS.GCredPresOper, total
}

func TestCreditoPresumidoRegimeAutomotivoArt311(t *testing.T) {
	cred, total := executarCreditoPorClassificacao(t, "2027-01-01", "000003", "000")
	if cred.VBCCredPres != "1000.00" || cred.CCredPres != 5 {
		t.Fatalf("cabeçalho do crédito inesperado: %+v", cred)
	}
	if cred.GCBSCredPres == nil || cred.GCBSCredPres.PCredPres != "11.60" || cred.GCBSCredPres.VCredPres != "116.00" {
		t.Fatalf("crédito CBS inesperado: %+v", cred.GCBSCredPres)
	}
	if cred.GIBSCredPres != nil {
		t.Fatalf("art. 311 não possui crédito de IBS: %+v", cred.GIBSCredPres)
	}
	ibs := total["total"].(map[string]any)["tribCalc"].(map[string]any)["IBSCBSTot"].(map[string]any)
	if got := ibs["gCBS"].(map[string]any)["vCredPres"]; got != "116.00" {
		t.Fatalf("total vCredPres CBS=%v", got)
	}
}

func TestCreditoPresumidoRegimeAutomotivoArt312(t *testing.T) {
	cred, total := executarCreditoPorClassificacao(t, "2027-01-01", "000004", "000")
	if cred.VBCCredPres != "1000.00" || cred.CCredPres != 6 {
		t.Fatalf("cabeçalho do crédito inesperado: %+v", cred)
	}
	if cred.GCBSCredPres == nil || cred.GCBSCredPres.PCredPres != "32.00" || cred.GCBSCredPres.VCredPres != "320.00" {
		t.Fatalf("crédito CBS inesperado: %+v", cred.GCBSCredPres)
	}
	if cred.GIBSCredPres != nil {
		t.Fatalf("art. 312 não possui crédito de IBS: %+v", cred.GIBSCredPres)
	}
	ibs := total["total"].(map[string]any)["tribCalc"].(map[string]any)["IBSCBSTot"].(map[string]any)
	if got := ibs["gCBS"].(map[string]any)["vCredPres"]; got != "320.00" {
		t.Fatalf("total vCredPres CBS=%v", got)
	}
}

func TestCreditoPresumidoRegimeAutomotivoExtinto(t *testing.T) {
	corpo := `{
		"id":"credito-extinto","versao":"1","dhFatoGerador":"2033-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[{
			"numero":1,"ncm":"87044100","cst":"000","cClassTrib":"000003",
			"baseCalculo":1000,"quantidade":1,"unidade":"UN",
			"aliquotasNominais":{"cbs":"8.4","ibsEstadual":"0.05","ibsMunicipal":"0.05"}
		}]
	}`
	obtido, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if strings.Contains(obtido, "gCredPresOper") {
		t.Fatalf("não deve emitir crédito automotivo a partir de 2033: %s", obtido)
	}
}
