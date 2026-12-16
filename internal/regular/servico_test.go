package regular

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

func executarRegular(t *testing.T, corpo string) (regime.Resultado, error) {
	t.Helper()
	return servicoRegularTeste.Calcular(context.Background(), regime.Requisicao{
		Operacao:     "calcularRegimeGeral",
		Corpo:        []byte(corpo),
		TipoConteudo: "application/json",
	})
}

func erroRegular(t *testing.T, corpo string) *Erro {
	t.Helper()
	_, err := executarRegular(t, corpo)
	if err == nil {
		t.Fatal("esperava erro de negócio, obtido sucesso")
	}
	e, ok := err.(*Erro)
	if !ok {
		t.Fatalf("esperava *Erro, obtido %T: %v", err, err)
	}
	return e
}

func exigirCodigoErro(t *testing.T, corpo, codigo string) {
	t.Helper()
	e := erroRegular(t, corpo)
	if e.Codigo != codigo {
		t.Fatalf("esperava %s, obtido %s: %s", codigo, e.Codigo, e.Mensagem)
	}
	if e.StatusHTTP() != statusPorCodigo(codigo) {
		t.Fatalf("esperava HTTP %d para %s, obtido %d", statusPorCodigo(codigo), codigo, e.StatusHTTP())
	}
}

func TestCSTDivergenteSemNomenclaturaIgnorado(t *testing.T) {
	corpo := `{
		"id":"cst-sem-ncm","versao":"1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"cst":"200","cClassTrib":"000001","baseCalculo":200
		}]
	}`
	res, err := executarRegular(t, corpo)
	if err != nil {
		t.Fatalf("esperava sucesso como no Java, obtido erro: %v", err)
	}
	if res.Status != 200 || len(res.Corpo) == 0 {
		t.Fatalf("resposta inesperada: status=%d", res.Status)
	}
}

func TestTributacaoRegularInformadaIndevidamenteIgnorada(t *testing.T) {
	corpo := `{
		"id":"trib-regular-indevido","versao":"1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
			"tributacaoRegular":{"cst":"000","cClassTrib":"000000"}
		}]
	}`
	res, err := executarRegular(t, corpo)
	if err != nil {
		t.Fatalf("esperava sucesso como no Java, obtido erro: %v", err)
	}
	if res.Status != 200 || len(res.Corpo) == 0 {
		t.Fatalf("resposta inesperada: status=%d", res.Status)
	}
}

func TestImpostoSeletivoSemIncidenciaIgnorado(t *testing.T) {
	corpo := `{
		"id":"is-indevido","versao":"1","dhFatoGerador":"2027-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"ncm":"87044100","cst":"000","cClassTrib":"000001","baseCalculo":200,
			"impostoSeletivo":{
				"cst":"000","cClassTrib":"000001","baseCalculo":200,"quantidade":1,"unidade":"UN","impostoInformado":0
			},
			"aliquotasNominais":{"cbs":"8.4","ibsEstadual":"0.1","ibsMunicipal":"0.1"}
		}]
	}`
	res, err := executarRegular(t, corpo)
	if err != nil {
		t.Fatalf("esperava sucesso como no Java, obtido erro: %v", err)
	}
	if res.Status != 200 || len(res.Corpo) == 0 {
		t.Fatalf("resposta inesperada: status=%d", res.Status)
	}
}

func TestValidacaoNomenclaturaObrigatoriaComTpDoc(t *testing.T) {
	corpo := `{
		"id":"nfse-misto-sem-nomenclatura","versao":"1","dhFatoGerador":"2026-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":91,
		"itens":[{
			"numero":1,"cst":"200","cClassTrib":"200043","baseCalculo":200
		}]
	}`
	exigirCodigoErro(t, corpo, "REG-033")
}

func TestValidacaoNomenclaturaIncompativelComTpDoc(t *testing.T) {
	corpo := `{
		"id":"nfe-com-nbs","versao":"1","dhFatoGerador":"2026-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[{
			"numero":1,"nbs":"115012000","cst":"200","cClassTrib":"200043","baseCalculo":200
		}]
	}`
	exigirCodigoErro(t, corpo, "REG-030")
}

func TestValidacaoVinculoTributacaoRegularComTpDoc(t *testing.T) {
	corpo := `{
		"id":"trib-regular-sem-vinculo","versao":"1","dhFatoGerador":"2026-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
			"tributacaoRegular":{"cst":"200","cClassTrib":"200044"}
		}]
	}`
	exigirCodigoErro(t, corpo, "REG-029")
}

func TestValidacaoImpostoSeletivoSemIncidenciaComGrupoIncompleto(t *testing.T) {
	corpo := `{
		"id":"is-sem-incidencia-2026","versao":"1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
			"impostoSeletivo":{
				"cst":"000","cClassTrib":"000000","baseCalculo":200,"quantidade":1,"unidade":"LT","impostoInformado":0
			}
		}]
	}`
	exigirCodigoErro(t, corpo, "REG-004")
}

func TestImpostoSeletivoNominalSemIncidenciaCalcula(t *testing.T) {
	corpo := `{
		"id":"is-nominal-sem-incidencia","versao":"1","dhFatoGerador":"2027-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"ncm":"87044100","cst":"000","cClassTrib":"000001","baseCalculo":200,
			"impostoSeletivo":{
				"cst":"000","cClassTrib":"000001","baseCalculo":200,"quantidade":1,"unidade":"UN","impostoInformado":0
			},
			"aliquotasNominais":{
				"cbs":"8.4","ibsEstadual":"0.1","ibsMunicipal":"0.1",
				"impostoSeletivo":{"adValorem":13,"adRem":21.3}
			}
		}]
	}`
	res, err := executarRegular(t, corpo)
	if err != nil {
		t.Fatalf("esperava sucesso como no Java, obtido erro: %v", err)
	}
	if res.Status != 200 || len(res.Corpo) == 0 {
		t.Fatalf("resposta inesperada: status=%d", res.Status)
	}
}

func TestValidacaoImpostoSeletivoNaoAdmitidoTipoDfe(t *testing.T) {
	corpo := `{
		"id":"is-nfcom","versao":"1","dhFatoGerador":"2027-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":62,
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
			"impostoSeletivo":{
				"cst":"000","cClassTrib":"000001","baseCalculo":200,"quantidade":1,"unidade":"VN","impostoInformado":0
			},
			"aliquotasNominais":{"cbs":8.4,"ibsEstadual":0.05,"ibsMunicipal":0.05,"impostoSeletivo":{"adValorem":13,"adRem":21.3}}
		}]
	}`
	exigirCodigoErro(t, corpo, "REG-032")
}

func TestValidacaoImpostoSeletivoAceitoEmNfeENfce(t *testing.T) {
	for _, tpDoc := range []int{55, 65} {
		t.Run(strconv.Itoa(tpDoc), func(t *testing.T) {
			corpo := `{
				"id":"is-aceito-` + strconv.Itoa(tpDoc) + `","versao":"1","dhFatoGerador":"2027-01-01T09:50:05-03:00",
				"municipio":4314902,"uf":"RS","tpDoc":` + strconv.Itoa(tpDoc) + `,
				"itens":[{
					"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
					"impostoSeletivo":{
						"cst":"000","cClassTrib":"000001","baseCalculo":200,"quantidade":1,"unidade":"VN","impostoInformado":0
					},
					"aliquotasNominais":{
						"cbs":8.4,"ibsEstadual":0.05,"ibsMunicipal":0.05,
						"impostoSeletivo":{"adValorem":13,"adRem":21.3}
					}
				}]
			}`
			res, err := executarRegular(t, corpo)
			if err != nil {
				t.Fatalf("esperava sucesso, obtido erro: %v", err)
			}
			if res.Status != 200 || len(res.Corpo) == 0 {
				t.Fatalf("resposta inesperada: status=%d corpo=%s", res.Status, res.Corpo)
			}
		})
	}
}

func TestNomenclaturaEPermissaoPorTpDoc(t *testing.T) {
	casos := []struct {
		nome      string
		tpDoc     int
		ncm       string
		nbs       string
		cst       string
		cClass    string
		codigoErr string
	}{
		{"nfe_200043_ncm_ok", 55, "87100000", "", "200", "200043", ""},
		{"nfe_200043_ncm_fora_anexo", 55, "24021000", "", "200", "200043", "REG-011"},
		{"nfe_200043_nbs_incompativel", 55, "", "115012000", "200", "200043", "REG-030"},
		{"nfe_200043_sem_nomenclatura", 55, "", "", "200", "200043", "REG-015"},
		{"nfse_200043_nbs_ok", 91, "", "115012000", "200", "200043", ""},
		{"nfse_200043_ncm_ok", 91, "87100000", "", "200", "200043", ""},
		{"nfse_200043_sem_nomenclatura", 91, "", "", "200", "200043", "REG-033"},
		{"nfse_200043_nbs_fora_anexo", 91, "", "109052100", "200", "200043", "REG-012"},
		{"nfcom_200044_sem_nomenclatura", 62, "", "", "200", "200044", ""},
		{"nfcom_200044_ncm_ok", 62, "87100000", "", "200", "200044", ""},
		{"nfcom_200044_ncm_fora_anexo", 62, "24021000", "", "200", "200044", "REG-011"},
		{"nfcom_200044_nbs_ok", 62, "", "115012000", "200", "200044", ""},
		{"nfcom_200044_nbs_fora_anexo", 62, "", "109052100", "200", "200044", "REG-012"},
		{"nfe_000001_sem_anexo_ncm_ok", 55, "24021000", "", "000", "000001", ""},
		{"nfe_000001_sem_anexo_vazio_ok", 55, "", "", "000", "000001", ""},
		{"nfe_000001_nbs_incompativel", 55, "", "109052100", "000", "000001", "REG-030"},
		{"nfse_000001_nbs_ok", 91, "", "109052100", "000", "000001", ""},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			campos := ""
			if caso.ncm != "" {
				campos += `,"ncm":"` + caso.ncm + `"`
			}
			if caso.nbs != "" {
				campos += `,"nbs":"` + caso.nbs + `"`
			}
			corpo := `{
				"id":"tpdoc-` + caso.nome + `","versao":"1","dhFatoGerador":"2026-01-01T09:50:05-03:00",
				"municipio":4314902,"uf":"RS","tpDoc":` + strconv.Itoa(caso.tpDoc) + `,
				"itens":[{"numero":1,"cst":"` + caso.cst + `","cClassTrib":"` + caso.cClass + `","baseCalculo":200` + campos + `}]
			}`
			if caso.codigoErr == "" {
				res, err := executarRegular(t, corpo)
				if err != nil {
					t.Fatalf("esperava sucesso, obtido erro: %v", err)
				}
				if res.Status != 200 || len(res.Corpo) == 0 {
					t.Fatalf("resposta inesperada: status=%d corpo=%s", res.Status, res.Corpo)
				}
				return
			}
			e := erroRegular(t, corpo)
			if e.Codigo != caso.codigoErr {
				t.Fatalf("esperava %s, obtido %s: %s", caso.codigoErr, e.Codigo, e.Mensagem)
			}
		})
	}
}

func TestNomenclaturaExcecaoAnexoIX(t *testing.T) {
	casos := []struct {
		nome      string
		ncm       string
		nbs       string
		codigoErr string
	}{
		{"nfse_515001_nbs_ok", "", "114109000", ""},
		{"nfse_515001_ncm_bloqueado", "31010000", "", "REG-030"},
		{"nfse_515001_sem_nomenclatura", "", "", "REG-016"},
		{"nfse_515001_nbs_fora_anexo", "", "115012000", "REG-012"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			campos := ""
			if caso.ncm != "" {
				campos += `,"ncm":"` + caso.ncm + `"`
			}
			if caso.nbs != "" {
				campos += `,"nbs":"` + caso.nbs + `"`
			}
			corpo := `{
				"id":"excecao-` + caso.nome + `","versao":"1","dhFatoGerador":"2026-01-01T09:50:05-03:00",
				"municipio":4314902,"uf":"RS","tpDoc":91,
				"itens":[{"numero":1,"cst":"515","cClassTrib":"515001","baseCalculo":200` + campos + `}]
			}`
			if caso.codigoErr == "" {
				if _, err := executarRegular(t, corpo); err != nil {
					t.Fatalf("esperava sucesso, obtido erro: %v", err)
				}
				return
			}
			e := erroRegular(t, corpo)
			if e.Codigo != caso.codigoErr {
				t.Fatalf("esperava %s, obtido %s: %s", caso.codigoErr, e.Codigo, e.Mensagem)
			}
		})
	}
}

func TestTributacaoRegularComTpDoc(t *testing.T) {
	casos := []struct {
		nome      string
		ncm       string
		cst       string
		cClass    string
		regCST    string
		regClass  string
		codigoErr string
	}{
		{"vinculada_ok", "87100000", "550", "550001", "200", "200043", ""},
		{"regular_sem_vinculo", "87100000", "550", "550001", "200", "200044", "REG-029"},
		{"ncm_fora_anexo", "24021000", "550", "550001", "200", "200043", "REG-011"},
		{"regular_sem_exigencia_sem_vinculo", "24021000", "000", "000001", "200", "200044", "REG-029"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			corpo := `{
				"id":"trib-` + caso.nome + `","versao":"1","dhFatoGerador":"2026-01-01T09:50:05-03:00",
				"municipio":4314902,"uf":"RS","tpDoc":55,
				"itens":[{"numero":1,"ncm":"` + caso.ncm + `","cst":"` + caso.cst + `","cClassTrib":"` + caso.cClass + `","baseCalculo":200,
					"tributacaoRegular":{"cst":"` + caso.regCST + `","cClassTrib":"` + caso.regClass + `"}}]
			}`
			if caso.codigoErr == "" {
				if _, err := executarRegular(t, corpo); err != nil {
					t.Fatalf("esperava sucesso, obtido erro: %v", err)
				}
				return
			}
			e := erroRegular(t, corpo)
			if e.Codigo != caso.codigoErr {
				t.Fatalf("esperava %s, obtido %s: %s", caso.codigoErr, e.Codigo, e.Mensagem)
			}
		})
	}
}

func TestClassificacaoComAjusteRetornaCAL007(t *testing.T) {
	corpo := `{
		"id":"monofasia-620001","versao":"1","dhFatoGerador":"2027-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"ncm":"27101259","cst":"620","cClassTrib":"620001","baseCalculo":200,
			"quantidade":10,"unidade":"VN"
		}]
	}`
	e := erroRegular(t, corpo)
	if e.Codigo != "CAL-007" || e.StatusHTTP() != 422 {
		t.Fatalf("esperava CAL-007/422, obtido %s/%d: %s", e.Codigo, e.StatusHTTP(), e.Mensagem)
	}
	res, err := servicoRegularTeste.Calcular(context.Background(), regime.Requisicao{
		Operacao:     "calcularObservabilidadeRegimeGeral",
		Corpo:        []byte(corpo),
		TipoConteudo: "application/json",
	})
	if err != nil {
		t.Fatalf("observabilidade falhou: %v", err)
	}
	var saida ObservabilidadeROCSaida
	if err := json.Unmarshal(res.Corpo, &saida); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if len(saida.Objetos) != 1 || saida.Objetos[0].EstadoItem != "NAO_IMPLEMENTADO" ||
		len(saida.Objetos[0].Erros) != 1 || saida.Objetos[0].Erros[0].Code != "CAL-007" ||
		saida.Objetos[0].Erros[0].Pointer != "#/itens/0/cClassTrib" {
		t.Fatalf("observabilidade inesperada: %+v", saida.Objetos)
	}
}

func TestValidacaoRegimeGlobalNaoPrefixaItens(t *testing.T) {
	corpo := `{
		"dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{"numero":1,"cst":"000","cClassTrib":"000001"}]
	}`
	e := erroRegular(t, corpo)
	if e.Codigo != "REG-024" {
		t.Fatalf("esperava REG-024, obtido %s", e.Codigo)
	}
	detalhe := strings.Join(e.Detalhes, "")
	if !strings.Contains(detalhe, "[id: must not be null]") ||
		!strings.Contains(detalhe, "[versao: must not be null]") {
		t.Fatalf("detalhe global inesperado: %s", detalhe)
	}
	if strings.Contains(detalhe, "itens[0].id") || strings.Contains(detalhe, "itens[0].versao") {
		t.Fatalf("erro global prefixado com itens: %s", detalhe)
	}
}

func TestValidacaoRegimeCampoItemComIndice(t *testing.T) {
	corpo := `{
		"id":"item-sem-cst","versao":"1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{"numero":1,"cClassTrib":"000001"}]
	}`
	e := erroRegular(t, corpo)
	if e.Codigo != "REG-024" {
		t.Fatalf("esperava REG-024, obtido %s", e.Codigo)
	}
	detalhe := strings.Join(e.Detalhes, "")
	if !strings.Contains(detalhe, "[itens[0].cst: must not be null]") {
		t.Fatalf("detalhe de item inesperado: %s", detalhe)
	}
}

func TestObservabilidadeErrosGlobaisComPrefixoAPI(t *testing.T) {
	corpo := `{
		"municipio":4314902,"uf":"RS",
		"itens":[{"numero":1}]
	}`
	res, err := servicoRegularTeste.Calcular(context.Background(), regime.Requisicao{
		Operacao:     "calcularObservabilidadeRegimeGeral",
		Corpo:        []byte(corpo),
		TipoConteudo: "application/json",
	})
	if err != nil {
		t.Fatalf("observabilidade falhou: %v", err)
	}
	if res.Status != 422 {
		t.Fatalf("esperava status 422, obtido %d: %s", res.Status, res.Corpo)
	}
	var p problemDetailErros
	if err := json.Unmarshal(res.Corpo, &p); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if len(p.Errors) == 0 {
		t.Fatal("esperava erros globais de validação")
	}
	for _, item := range p.Errors {
		if !strings.HasPrefix(item.Type, "http://localhost/api/calculadora/observabilidade/erros?codigo=") {
			t.Fatalf("type sem prefixo /api: %s", item.Type)
		}
		if strings.HasPrefix(item.Pointer, "#/itens") {
			t.Fatalf("erro global com pointer de item: %+v", item)
		}
	}
}

func TestObservabilidadeValidacaoItemUsaJSONPointer(t *testing.T) {
	corpo := `{
		"id":"obs-pointer","versao":"1","dataHoraEmissao":"2027-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{"numero":1,"cst":"000","cClassTrib":"000001","baseCalculo":200,
			"impostoSeletivo":{"cst":"3","cClassTrib":"000001","baseCalculo":200}}]
	}`
	res, err := servicoRegularTeste.Calcular(context.Background(), regime.Requisicao{
		Operacao:     "calcularObservabilidadeRegimeGeral",
		Corpo:        []byte(corpo),
		TipoConteudo: "application/json",
	})
	if err != nil {
		t.Fatalf("observabilidade falhou: %v", err)
	}
	var saida ObservabilidadeROCSaida
	if err := json.Unmarshal(res.Corpo, &saida); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if len(saida.Objetos) != 1 || len(saida.Objetos[0].Erros) == 0 {
		t.Fatalf("esperava erros de validação: %+v", saida.Objetos)
	}
	encontrou := false
	for _, e := range saida.Objetos[0].Erros {
		if e.Code == "VAL-004" && e.Pointer == "#/itens/0/impostoSeletivo/cst" {
			encontrou = true
		}
		if strings.Contains(e.Pointer, ".cst") || strings.Contains(e.Pointer, "impostoSeletivo.cst") {
			t.Fatalf("pointer deveria usar barras: %s", e.Pointer)
		}
	}
	if !encontrou {
		t.Fatalf("esperava pointer #/itens/0/impostoSeletivo/cst, obtido %+v", saida.Objetos[0].Erros)
	}
}
