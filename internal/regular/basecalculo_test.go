package regular

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

func executarOperacaoRegular(t *testing.T, operacao, corpo string) (string, error) {
	t.Helper()
	res, err := servicoRegularTeste.Calcular(context.Background(), regime.Requisicao{
		Operacao:     operacao,
		Corpo:        []byte(corpo),
		TipoConteudo: "application/json",
	})
	if err != nil {
		return "", err
	}
	return string(res.Corpo), nil
}

func TestBaseUnificadaGoXJavaT10(t *testing.T) {
	corpo := `{"anoFatoGerador":2026,"tipoDocumento":55,"natureza":"BEM","vProd":1000.0,"vFrete":10.005,"vDesc":0.0,"vPIS":9.25,"vCOFINS":46.25}`
	obtido, err := executarOperacaoRegular(t, "calcularBaseUnificada", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	esperado := `{"baseRG":954.50,"baseIS":954.50,"baseSN":1010.00,"avisos":[]}`
	compararJSONRegular(t, "T10", []byte(obtido), []byte(esperado))
}

func TestBaseUnificadaSomenteRetangulosAtivosSemAviso(t *testing.T) {
	corpo := `{"anoFatoGerador":2026,"tipoDocumento":55,"natureza":"BEM","vProd":1000.00,"vFrete":50.00,"vSeg":20.00,"vOutro":10.00,"vII":150.00,"vDesc":50.00,"vPIS":9.25,"vCOFINS":46.25,"vICMS":180.00,"vICMSUFDest":20.00,"vFCP":10.00,"vFCPUFDest":5.00,"vICMSMono":100.00}`
	obtido, err := executarOperacaoRegular(t, "calcularBaseUnificada", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	esperado := `{"baseRG":809.50,"baseIS":809.50,"baseSN":1030.00,"avisos":[]}`
	compararJSONRegular(t, "todos_ativos", []byte(obtido), []byte(esperado))
}

func TestBaseUnificadaAvisosEPeriodos(t *testing.T) {
	corpo := `{"anoFatoGerador":2027,"tipoDocumento":55,"natureza":"BEM","vProd":1000.00,"vPIS":100.00,"vIS":30.00}`
	obtido, err := executarOperacaoRegular(t, "calcularBaseUnificada", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	var resp struct {
		BaseRG json.Number `json:"baseRG"`
		BaseIS json.Number `json:"baseIS"`
		BaseSN json.Number `json:"baseSN"`
		Avisos []string    `json:"avisos"`
	}
	dec := json.NewDecoder(strings.NewReader(obtido))
	dec.UseNumber()
	if err := dec.Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.BaseRG.String() != "1030.00" || resp.BaseIS.String() != "1000.00" || resp.BaseSN.String() != "1030.00" {
		t.Fatalf("bases inesperadas: %s", obtido)
	}
	if len(resp.Avisos) != 1 || !strings.Contains(resp.Avisos[0], "vPIS") {
		t.Fatalf("avisos inesperados: %v", resp.Avisos)
	}
}

func TestBaseUnificadaTipoDocumentoInvalido(t *testing.T) {
	_, err := executarOperacaoRegular(t, "calcularBaseUnificada", `{"anoFatoGerador":2026,"tipoDocumento":57,"natureza":"BEM","vProd":1000}`)
	if err == nil {
		t.Fatal("esperava erro")
	}
	e, ok := err.(*Erro)
	if !ok || e.StatusHTTP() != 400 || !strings.Contains(e.Mensagem, "") && !strings.Contains(strings.Join(e.Detalhes, ""), "55") {
		t.Fatalf("erro inesperado: %#v", err)
	}
}

func TestBaseCalculoISMercadorias(t *testing.T) {
	casos := []struct {
		nome     string
		corpo    string
		esperado string
	}{
		{"basico", `{"anoFatoGerador":2027,"valorBem":100.00,"ajusteAcrescimos":10.00,"juros":5.00,"icms":15.00}`, `{"baseCalculo":100.00}`},
		{"todos_integram", `{"anoFatoGerador":2027,"valorBem":1000.00,"ajusteAcrescimos":50.00,"juros":20.00,"multas":10.00,"encargos":30.00,"freteCobrado":40.00,"outrosTributos":25.00,"demaisImportancias":15.00}`, `{"baseCalculo":1190.00}`},
		{"bonificacao_devolucao", `{"anoFatoGerador":2027,"valorBem":1000.00,"bonificacao":100.00,"devolucaoVendas":50.00}`, `{"baseCalculo":850.00}`},
		{"zeros", `{"anoFatoGerador":2027}`, `{"baseCalculo":0}`},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			obtido, err := executarOperacaoRegular(t, "calcularIsMercadorias", caso.corpo)
			if err != nil {
				t.Fatalf("erro: %v", err)
			}
			compararJSONRegular(t, caso.nome, []byte(obtido), []byte(caso.esperado))
		})
	}
}

func TestBaseCalculoISMercadoriasErros(t *testing.T) {
	casos := []struct {
		nome  string
		corpo string
		parte string
	}{
		{"ano_anterior", `{"anoFatoGerador":2026,"valorBem":1000}`, "2027 ou superior"},
		{"negativa", `{"anoFatoGerador":2027,"valorBem":100,"bonificacao":50,"devolucaoVendas":60}`, "Base de cálculo não pode ser negativa"},
		{"limite_2033", `{"anoFatoGerador":2033,"valorBem":1000,"icms":100,"iss":50}`, "Os seguintes campos não podem ser informados a partir de 2033: ICMS, ISS"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			_, err := executarOperacaoRegular(t, "calcularIsMercadorias", caso.corpo)
			if err == nil {
				t.Fatal("esperava erro")
			}
			e, ok := err.(*Erro)
			if !ok || e.StatusHTTP() != 400 {
				t.Fatalf("erro deve ser 400: %#v", err)
			}
			if !strings.Contains(strings.Join(e.Detalhes, ""), caso.parte) {
				t.Fatalf("detalhe %q não contém %q", e.Detalhes, caso.parte)
			}
		})
	}
}

func TestBaseCalculoCibsIbsMercadorias(t *testing.T) {
	casos := []struct {
		nome     string
		corpo    string
		esperado string
	}{
		{"basico", `{"anoFatoGerador":2027,"valorBem":100.00,"ajusteAcrescimos":10.00,"juros":5.00,"icms":15.00}`, `{"baseCalculo":100.00}`},
		{"todos_integram", `{"anoFatoGerador":2027,"valorBem":1000.00,"ajusteAcrescimos":50.00,"juros":20.00,"multas":10.00,"encargos":30.00,"frete":40.00,"impostoSeletivo":100.00,"outrosTributos":25.00,"demaisImportancias":15.00}`, `{"baseCalculo":1290.00}`},
		{"todos_nao_integram_2026", `{"anoFatoGerador":2026,"valorBem":1000.00,"icms":100.00,"iss":50.00,"pis":16.50,"pisImportacao":10.00,"cofins":76.00,"cofinsImportacao":20.00,"cosip":5.00,"ipi":150.00,"descontoIncondicional":50.00}`, `{"baseCalculo":522.50}`},
		{"is_integra", `{"anoFatoGerador":2027,"valorBem":500.00,"impostoSeletivo":100.00,"icms":50.00}`, `{"baseCalculo":550.00}`},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			obtido, err := executarOperacaoRegular(t, "calcularCbsIbsMercadorias", caso.corpo)
			if err != nil {
				t.Fatalf("erro: %v", err)
			}
			compararJSONRegular(t, caso.nome, []byte(obtido), []byte(caso.esperado))
		})
	}
}

func TestBaseCalculoCibsIbsErros(t *testing.T) {
	casos := []struct {
		nome  string
		corpo string
		parte string
	}{
		{"ano_anterior", `{"anoFatoGerador":2025,"valorBem":1000}`, "2026 ou superior"},
		{"pis_2027", `{"anoFatoGerador":2027,"valorBem":1000,"pis":10,"cofins":20,"pisImportacao":5,"cofinsImportacao":8}`, "COFINS, COFINS Importação, PIS, PIS Importação"},
		{"negativa", `{"anoFatoGerador":2027,"valorBem":100,"icms":200}`, "Base de cálculo não pode ser negativa"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			_, err := executarOperacaoRegular(t, "calcularCbsIbsMercadorias", caso.corpo)
			if err == nil {
				t.Fatal("esperava erro")
			}
			e, ok := err.(*Erro)
			if !ok || e.StatusHTTP() != 400 || !strings.Contains(strings.Join(e.Detalhes, ""), caso.parte) {
				t.Fatalf("erro inesperado: %#v", err)
			}
		})
	}
}

func TestBaseUnificadaNfseCenarios(t *testing.T) {
	casos := []struct {
		nome     string
		corpo    string
		esperado string
	}{
		{
			"comum_nao_optante",
			`{"anoFatoGerador":2026,"opSimpNac":"1","situacao":"comum","vServ":"100.00","vDescIncond":"5.00","vISSQN":"5.00","vPIS":"5.00","vCOFINS":"5.00"}`,
			`{"baseRG":80.00,"baseSN":null,"avisos":[],"erros":[]}`,
		},
		{
			"locacao_nao_optante",
			`{"anoFatoGerador":2026,"opSimpNac":"1","situacao":"locacao9903","locacao":{"somaAjustesLocImoveis":"5.00","pCopropriedade":"10.00","vTotOper":"1000.00","vDescIncondTot":"5.00"},"vPIS":"5.00","vCOFINS":"5.00"}`,
			`{"baseRG":89.00,"baseSN":null,"avisos":[],"erros":[]}`,
		},
		{
			"locacao_optante_erro",
			`{"anoFatoGerador":2026,"opSimpNac":"3","situacao":"locacao9903","regApIBSCBSSN":"1","locacao":{"somaAjustesLocImoveis":"5.00","pCopropriedade":"10.00","vTotOper":"1000.00","vDescIncondTot":"5.00"},"vPIS":"5.00","vCOFINS":"5.00"}`,
			`{"baseRG":89.00,"baseSN":99.50,"avisos":[],"erros":[{"codigo":"REG-040","mensagem":"Locação de imóveis incompatível com optante do Simples Nacional"}]}`,
		},
		{
			"base_negativa",
			`{"anoFatoGerador":2026,"opSimpNac":"1","situacao":"comum","documentos":[{"tpAjusteBC":"101","vAjusteAplic":"0"}],"vServ":"0","vDescIncond":"1.313"}`,
			`{"baseRG":-1.31,"baseSN":null,"avisos":[],"erros":[{"codigo":"REG-041","mensagem":"Base de cálculo RG negativa: -1.31"}]}`,
		},
		{
			"mei_retorno_antecipado",
			`{"anoFatoGerador":2026,"opSimpNac":"2","situacao":"comum","vServ":"1000"}`,
			`{"baseRG":null,"baseSN":null,"avisos":["E1302: Operação MEI: bases de cálculo não aplicáveis"],"erros":[]}`,
		},
		{
			"mei_com_reg_ap_proibido",
			`{"anoFatoGerador":2026,"opSimpNac":"2","situacao":"comum","regApIBSCBSSN":"1","vServ":"1000"}`,
			`{"baseRG":null,"baseSN":null,"avisos":["E1302: Operação MEI: bases de cálculo não aplicáveis"],"erros":[{"codigo":"REG-039","mensagem":"Campo regApIBSCBSSN proibido para não optante do Simples Nacional"}]}`,
		},
		{
			"nao_optante_com_reg_ap_proibido",
			`{"anoFatoGerador":2026,"opSimpNac":"1","situacao":"comum","regApIBSCBSSN":"1","vServ":"1000"}`,
			`{"baseRG":1000.00,"baseSN":null,"avisos":[],"erros":[{"codigo":"REG-039","mensagem":"Campo regApIBSCBSSN proibido para não optante do Simples Nacional"}]}`,
		},
		{
			"comum_optante_regAp1",
			`{"anoFatoGerador":2026,"opSimpNac":"3","situacao":"comum","regApIBSCBSSN":"1","vServ":"500","vDescIncond":"20","vISSQN":"15","vPIS":"0.65","vCOFINS":"3.00"}`,
			`{"baseRG":461.35,"baseSN":480.00,"avisos":[],"erros":[]}`,
		},
		{
			"salao_parceiro_doc9",
			`{"anoFatoGerador":2026,"opSimpNac":"3","situacao":"salaoParceiro","regApIBSCBSSN":"1","documentos":[{"tpAjusteBC":"9","vAjusteAplic":"15"}],"vServ":"500","vDescIncond":"20","vISSQN":"15","vPIS":"0.65","vCOFINS":"3.00"}`,
			`{"baseRG":461.35,"baseSN":465.00,"avisos":[],"erros":[]}`,
		},
		{
			"tipo199_sem_descricao",
			`{"anoFatoGerador":2026,"opSimpNac":"3","situacao":"comum","regApIBSCBSSN":"1","documentos":[{"tpAjusteBC":"199","vAjusteAplic":"10"}],"vServ":"100"}`,
			`{"baseRG":100.00,"baseSN":100.00,"avisos":[],"erros":[{"codigo":"REG-042","mensagem":"Campo xTpAjusteBC obrigatório para tipo de ajuste 199"}]}`,
		},
		{
			"ano_2027_sem_pis_cofins",
			`{"anoFatoGerador":2027,"opSimpNac":"3","situacao":"comum","regApIBSCBSSN":"1","vServ":"100","vDescIncond":"10"}`,
			`{"baseRG":90.00,"baseSN":90.00,"avisos":[],"erros":[]}`,
		},
		{
			"optante_reg_ap3_calcula_base_sn",
			`{"anoFatoGerador":2026,"opSimpNac":"3","situacao":"comum","regApIBSCBSSN":"3","vServ":"500","vDescIncond":"20","vISSQN":"15","vPIS":"0.65","vCOFINS":"3.00"}`,
			`{"baseRG":461.35,"baseSN":480.00,"avisos":[],"erros":[]}`,
		},
		{
			"salao_parceiro_reg_ap3_calcula_base_sn",
			`{"anoFatoGerador":2026,"opSimpNac":"3","situacao":"salaoParceiro","regApIBSCBSSN":"3","vServ":"100","vDescIncond":"5","vISSQN":"5","vPIS":"5","vCOFINS":"5"}`,
			`{"baseRG":80.00,"baseSN":95.00,"avisos":[],"erros":[]}`,
		},
		{
			"salao_parceiro_reg_ap3_doc9_nao_deduz_sn",
			`{"anoFatoGerador":2026,"opSimpNac":"3","situacao":"salaoParceiro","regApIBSCBSSN":"3","documentos":[{"tpAjusteBC":"102","vAjusteAplic":"5"},{"tpAjusteBC":"9","vAjusteAplic":"3"}],"vServ":"100","vDescIncond":"5","vISSQN":"5","vPIS":"5","vCOFINS":"5"}`,
			`{"baseRG":75.00,"baseSN":90.00,"avisos":[],"erros":[]}`,
		},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			obtido, err := executarOperacaoRegular(t, "calcularBaseUnificadaNfse", caso.corpo)
			if err != nil {
				t.Fatalf("erro: %v", err)
			}
			compararJSONRegular(t, caso.nome, []byte(obtido), []byte(caso.esperado))
		})
	}
}

func TestRegimeGeralComponentesBaseCalculo(t *testing.T) {
	corpo := `{
		"id":"comp-1","versao":"0.0.1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001",
			"gComponentesBC":{"vProd":1000.00,"vFrete":50.00,"vSeg":20.00,"vDesc":40.00,"vICMS":180.00}
		}]
	}`
	obtido, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	corpoComBase := `{
		"id":"comp-1","versao":"0.0.1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001",
			"baseCalculo":850.00
		}]
	}`
	esperado, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpoComBase)
	if err != nil {
		t.Fatalf("erro base: %v", err)
	}
	compararJSONRegular(t, "componentes", []byte(obtido), []byte(esperado))
}

func TestRegimeGeralComponentesBaseInconsistente(t *testing.T) {
	corpo := `{
		"id":"comp-2","versao":"0.0.1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":900.00,
			"gComponentesBC":{"vProd":1000.00,"vFrete":50.00,"vSeg":20.00,"vDesc":40.00,"vICMS":180.00}
		}]
	}`
	_, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err == nil {
		t.Fatal("esperava erro")
	}
	e, ok := err.(*Erro)
	if !ok || e.Codigo != "REG-034" || e.StatusHTTP() != 422 {
		t.Fatalf("erro inesperado: %#v", err)
	}
	if !strings.Contains(strings.Join(e.Detalhes, ""), "850.00") {
		t.Fatalf("detalhe inesperado: %v", e.Detalhes)
	}
}

func TestBaseUnificadaComponentesInvalidos(t *testing.T) {
	casos := []struct {
		nome  string
		corpo string
		parte string
	}{
		{
			"decimal_invalido",
			`{"anoFatoGerador":2026,"tipoDocumento":55,"natureza":"BEM","vProd":"abc"}`,
			"Campo vProd inválido",
		},
		{
			"decimal_negativo",
			`{"anoFatoGerador":2026,"tipoDocumento":55,"natureza":"BEM","vProd":-10}`,
			"Campo vProd não pode ser negativo",
		},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			_, err := executarOperacaoRegular(t, "calcularBaseUnificada", caso.corpo)
			if err == nil {
				t.Fatal("esperava erro")
			}
			e, ok := err.(*Erro)
			if !ok || e.Codigo != "REG-024" || e.StatusHTTP() != 400 {
				t.Fatalf("erro inesperado: %#v", err)
			}
			if !strings.Contains(strings.Join(e.Detalhes, ""), caso.parte) {
				t.Fatalf("detalhe %q não contém %q", e.Detalhes, caso.parte)
			}
		})
	}
}

func TestRegimeGeralComponentesBaseInvalidos(t *testing.T) {
	casos := []struct {
		nome       string
		componente string
		parte      string
	}{
		{"decimal_invalido", `"vProd":"abc"`, "Campo vProd inválido"},
		{"decimal_negativo", `"vProd":-10`, "Campo vProd não pode ser negativo"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			corpo := `{
				"id":"comp-inv","versao":"0.0.1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
				"municipio":4314902,"uf":"RS","tpDoc":55,
				"itens":[{
					"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001",
					"gComponentesBC":{` + caso.componente + `}
				}]
			}`
			_, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
			if err == nil {
				t.Fatal("esperava erro")
			}
			e, ok := err.(*Erro)
			if !ok || e.Codigo != "REG-024" || e.StatusHTTP() != 422 {
				t.Fatalf("erro inesperado: %#v", err)
			}
			if !strings.Contains(strings.Join(e.Detalhes, ""), caso.parte) {
				t.Fatalf("detalhe %q não contém %q", e.Detalhes, caso.parte)
			}
		})
	}
}

func TestRegimeGeralComponentesSemTpDoc(t *testing.T) {
	corpo := `{
		"id":"comp-3","versao":"0.0.1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001",
			"gComponentesBC":{"vProd":1000.00}
		}]
	}`
	_, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err == nil {
		t.Fatal("esperava erro")
	}
	e, ok := err.(*Erro)
	if !ok || e.StatusHTTP() != 400 {
		t.Fatalf("erro inesperado: %#v", err)
	}
}
