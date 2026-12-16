package regular

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

func erroRegular(t *testing.T, corpo string) *Erro {
	t.Helper()
	_, err := servicoRegularTeste.Calcular(context.Background(), regime.Requisicao{
		Operacao:     "calcularRegimeGeral",
		Corpo:        []byte(corpo),
		TipoConteudo: "application/json",
	})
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
	if e.StatusHTTP() != 422 {
		t.Fatalf("esperava HTTP 422 para %s, obtido %d", codigo, e.StatusHTTP())
	}
}

func TestValidacaoCSTDivergenteSemNomenclatura(t *testing.T) {
	corpo := `{
		"id":"cst-sem-ncm","versao":"1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"cst":"200","cClassTrib":"000001","baseCalculo":200
		}]
	}`
	exigirCodigoErro(t, corpo, "REG-006")
}

func TestTributacaoRegularNaoExigidaIgnorada(t *testing.T) {
	corpo := `{
		"id":"trib-regular-indevido","versao":"1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
			"tributacaoRegular":{"cst":"000","cClassTrib":"000001"}
		}]
	}`
	if _, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo); err != nil {
		t.Fatalf("tributação regular não exigida deve ser ignorada: %v", err)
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
	obtido, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("grupo de IS sem incidência deve ser ignorado: %v", err)
	}
	if strings.Contains(obtido, `"IS"`) {
		t.Fatalf("resposta não deve conter IS sem incidência: %s", obtido)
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

func TestClassificacaoMonofasicaRetornaCAL007(t *testing.T) {
	corpo := `{
		"id":"mono-combustivel","versao":"1","dhFatoGerador":"2027-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"cst":"620","cClassTrib":"620001","baseCalculo":200,
			"quantidade":10
		}]
	}`
	e := erroRegular(t, corpo)
	if e.Codigo != "CAL-007" || e.StatusHTTP() != 422 {
		t.Fatalf("esperava CAL-007 com 422, obtido %s/%d: %s", e.Codigo, e.StatusHTTP(), e.Mensagem)
	}
	if e.Mensagem != "Classificação tributária em desenvolvimento" {
		t.Fatalf("título inesperado: %s", e.Mensagem)
	}
	if len(e.Detalhes) == 0 || !strings.Contains(e.Detalhes[0], "620001") || !strings.Contains(e.Detalhes[0], "roadmap") {
		t.Fatalf("detalhe inesperado: %v", e.Detalhes)
	}
}

func TestObservabilidadeClassificacaoMonofasicaNaoImplementada(t *testing.T) {
	corpo := `{
		"id":"mono-obs","versao":"1","dhFatoGerador":"2026-01-01T23:59:59-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"ncm":"29051100","cst":"620","cClassTrib":"620001","baseCalculo":200,
			"quantidade":1,"unidade":"LT"
		}]
	}`
	obtido, err := executarOperacaoRegular(t, "calcularObservabilidadeRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	var saida ObservabilidadeROCSaida
	if err := json.Unmarshal([]byte(obtido), &saida); err != nil {
		t.Fatalf("decode: %v corpo=%s", err, obtido)
	}
	if len(saida.Objetos) != 1 || len(saida.Objetos[0].Erros) != 1 {
		t.Fatalf("saída inesperada: %s", obtido)
	}
	obj := saida.Objetos[0]
	if obj.EstadoItem != "NAO_IMPLEMENTADO" {
		t.Fatalf("estado inesperado: %s", obj.EstadoItem)
	}
	erro := obj.Erros[0]
	if erro.Code != "CAL-007" || erro.Title != "Classificação tributária em desenvolvimento" {
		t.Fatalf("erro inesperado: %+v", erro)
	}
	if erro.Pointer != "#/itens/0/cClassTrib" {
		t.Fatalf("pointer inesperado: %s", erro.Pointer)
	}
}

func TestImpostoSeletivoComComponentesIgnoraValidacaoLegada(t *testing.T) {
	corpo := `{
		"id":"comp-is-1","versao":"1","dhFatoGerador":"2027-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":500,
			"impostoSeletivo":{
				"cst":"000","cClassTrib":"000001","baseCalculo":1000,"quantidade":1,"unidade":"UN","impostoInformado":10
			},
			"aliquotasNominais":{
				"cbs":"8.4","ibsEstadual":"0.05","ibsMunicipal":"0.05",
				"impostoSeletivo":{"adValorem":13,"adRem":21.3}
			},
			"gComponentesBC":{"vProd":1000}
		}]
	}`
	obtido, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("componentes com IS não devem rodar validação legada: %v", err)
	}
	for _, trecho := range []string{`"vBCIS":"1000.00"`, `"vIS":"151.30"`, `"vBC":"641.30"`} {
		if !strings.Contains(obtido, trecho) {
			t.Fatalf("resposta não contém %s: %s", trecho, obtido)
		}
	}
}

func TestImpostoSeletivoComComponentesSemBaseDeclarada(t *testing.T) {
	corpo := `{
		"id":"comp-is-2","versao":"1","dhFatoGerador":"2027-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":55,
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001",
			"impostoSeletivo":{
				"cst":"000","cClassTrib":"000001","baseCalculo":1000,"quantidade":1,"unidade":"UN","impostoInformado":10
			},
			"aliquotasNominais":{
				"cbs":"8.4","ibsEstadual":"0.05","ibsMunicipal":"0.05",
				"impostoSeletivo":{"adValorem":13,"adRem":21.3}
			},
			"gComponentesBC":{"vProd":1000}
		}]
	}`
	obtido, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("componentes com IS sem base declarada devem calcular: %v", err)
	}
	if !strings.Contains(obtido, `"vBC":"141.30"`) {
		t.Fatalf("base CBS/IBS inesperada: %s", obtido)
	}
}

func TestValidacaoImpostoSeletivoNaoAdmitidoPorTipoDocumento(t *testing.T) {
	corpo := `{
		"id":"cte-is-2027","versao":"1","dhFatoGerador":"2027-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS","tpDoc":57,
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
			"quantidade":1,"unidade":"VN",
			"impostoSeletivo":{
				"cst":"000","cClassTrib":"000001","baseCalculo":200,
				"quantidade":1,"unidade":"VN","impostoInformado":0
			},
			"aliquotasNominais":{
				"cbs":8.4,"ibsEstadual":0.05,"ibsMunicipal":0.05,
				"impostoSeletivo":{"adValorem":13,"adRem":21.3}
			}
		}]
	}`
	exigirCodigoErro(t, corpo, "REG-032")
}

func TestValidacaoImpostoSeletivoAdmitidoEmNFeENFCe(t *testing.T) {
	for _, tpDoc := range []int{55, 65} {
		corpo := fmt.Sprintf(`{
			"id":"nfe-is-2027","versao":"1","dhFatoGerador":"2027-01-01T09:50:05-03:00",
			"municipio":4314902,"uf":"RS","tpDoc":%d,
			"itens":[{
				"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
				"quantidade":1,"unidade":"VN",
				"impostoSeletivo":{
					"cst":"000","cClassTrib":"000001","baseCalculo":200,
					"quantidade":1,"unidade":"VN","impostoInformado":0
				},
				"aliquotasNominais":{
					"cbs":8.4,"ibsEstadual":0.05,"ibsMunicipal":0.05,
					"impostoSeletivo":{"adValorem":13,"adRem":21.3}
				}
			}]
		}`, tpDoc)
		if _, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo); err != nil {
			t.Fatalf("tpDoc %d deve admitir Imposto Seletivo: %v", tpDoc, err)
		}
	}
}

func TestImpostoSeletivoAdRemNominalSemUnidadeRetornaREG023(t *testing.T) {
	corpo := `{
		"id":"is-adrem-sem-unidade","versao":"1","dhFatoGerador":"2027-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
			"quantidade":1,"unidade":"VN",
			"impostoSeletivo":{
				"cst":"000","cClassTrib":"000001","baseCalculo":200,"quantidade":1,"impostoInformado":0
			},
			"aliquotasNominais":{
				"cbs":8.4,"ibsEstadual":0.05,"ibsMunicipal":0.05,
				"impostoSeletivo":{"adValorem":13,"adRem":21.3}
			}
		}]
	}`
	e := erroRegular(t, corpo)
	if e.Codigo != "REG-023" || e.StatusHTTP() != 422 {
		t.Fatalf("esperava REG-023/422, obtido %s/%d: %s", e.Codigo, e.StatusHTTP(), e.Mensagem)
	}
	if len(e.Detalhes) == 0 || !strings.Contains(e.Detalhes[0], "unidade de medida do Imposto Seletivo") {
		t.Fatalf("detalhe inesperado: %v", e.Detalhes)
	}

	obtido, err := executarOperacaoRegular(t, "calcularObservabilidadeRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("observabilidade falhou: %v", err)
	}
	var saida ObservabilidadeROCSaida
	if err := json.Unmarshal([]byte(obtido), &saida); err != nil {
		t.Fatalf("json inválido: %v corpo=%s", err, obtido)
	}
	if len(saida.Objetos) != 1 || len(saida.Objetos[0].Erros) != 1 {
		t.Fatalf("saída inesperada: %s", obtido)
	}
	if saida.Objetos[0].Erros[0].Code != "REG-023" {
		t.Fatalf("código inesperado: %+v", saida.Objetos[0].Erros[0])
	}
}

func TestValidacaoAdRemConformeOraculo(t *testing.T) {
	casos := []struct {
		nome     string
		adRem    string
		codigo   string
		detalhes string
	}{
		{"ad_rem_negativo", "-1", "VAL-013", "greater than or equal to 0"},
		{"ad_rem_mais_de_13_digitos", "12345678901234", "VAL-010", "13 digits"},
		{"ad_rem_mais_de_4_casas", "21.30001", "VAL-010", "4 digits"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			corpo := fmt.Sprintf(`{
				"id":"is-adrem-%s","versao":"1","dhFatoGerador":"2027-01-01T09:50:05-03:00",
				"municipio":4314902,"uf":"RS",
				"itens":[{
					"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
					"quantidade":1,"unidade":"VN",
					"impostoSeletivo":{
						"cst":"000","cClassTrib":"000001","baseCalculo":200,"quantidade":1,"unidade":"VN","impostoInformado":0
					},
					"aliquotasNominais":{
						"cbs":8.4,"ibsEstadual":0.05,"ibsMunicipal":0.05,
						"impostoSeletivo":{"adValorem":13,"adRem":%s}
					}
				}]
			}`, caso.nome, caso.adRem)
			obtido, err := executarOperacaoRegular(t, "calcularObservabilidadeRegimeGeral", corpo)
			if err != nil {
				t.Fatalf("observabilidade falhou: %v", err)
			}
			var saida ObservabilidadeROCSaida
			if err := json.Unmarshal([]byte(obtido), &saida); err != nil {
				t.Fatalf("json inválido: %v corpo=%s", err, obtido)
			}
			if len(saida.Objetos) != 1 || len(saida.Objetos[0].Erros) == 0 {
				t.Fatalf("esperava erro de validação: %s", obtido)
			}
			encontrou := false
			for _, e := range saida.Objetos[0].Erros {
				if e.Code == caso.codigo &&
					e.Pointer == "#/itens/0/aliquotasNominais/impostoSeletivo/adRem" &&
					strings.Contains(e.Detail, caso.detalhes) {
					encontrou = true
				}
			}
			if !encontrou {
				t.Fatalf("esperava %s no pointer de adRem com %q, obtido %+v", caso.codigo, caso.detalhes, saida.Objetos[0].Erros)
			}
		})
	}
}

func TestCompraGovernamentalAntesDe2027ComDiferimento(t *testing.T) {
	corpo := `{
		"id":"cg-2026-dif","versao":"1","dhFatoGerador":"2026-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS",
		"gCompraGov":{"tpEnteGov":1,"tpOperGov":1},
		"itens":[{"numero":1,"cst":"510","cClassTrib":"510001","baseCalculo":1000}]
	}`
	obtido, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	var bruto struct {
		Objetos []struct {
			TribCalc struct {
				IBSCBS struct {
					GIBSCBS struct {
						GCBS struct {
							PCBS string `json:"pCBS"`
							VCBS string `json:"vCBS"`
							GDif struct {
								PDif string `json:"pDif"`
								VDif string `json:"vDif"`
							} `json:"gDif"`
						} `json:"gCBS"`
						GTribCompraGov struct {
							PAliqCBS string `json:"pAliqCBS"`
							VTribCBS string `json:"vTribCBS"`
							PAliqUF  string `json:"pAliqIBSUF"`
							VTribUF  string `json:"vTribIBSUF"`
						} `json:"gTribCompraGov"`
					} `json:"gIBSCBS"`
				} `json:"IBSCBS"`
			} `json:"tribCalc"`
		} `json:"objetos"`
	}
	if err := json.Unmarshal([]byte(obtido), &bruto); err != nil {
		t.Fatalf("decode: %v corpo=%s", err, obtido)
	}
	g := bruto.Objetos[0].TribCalc.IBSCBS.GIBSCBS
	if g.GCBS.VCBS != "0.00" || g.GCBS.PCBS != "0.90" || g.GCBS.GDif.VDif != "9.00" || g.GCBS.GDif.PDif != "100.00" {
		t.Fatalf("CBS com diferimento inesperada: %+v", g.GCBS)
	}
	if g.GTribCompraGov.PAliqCBS != "0.90" || g.GTribCompraGov.VTribCBS != "0.00" ||
		g.GTribCompraGov.PAliqUF != "0.10" || g.GTribCompraGov.VTribUF != "0.00" {
		t.Fatalf("compra governamental deve manter valores originais antes de 2027: %+v", g.GTribCompraGov)
	}
}

func TestCompraGovEfetivaAntesDe2027MantemValoresOriginais(t *testing.T) {
	cg := &TributacaoCompraGovernamentalSaida{
		PAliqCBS: "8.40", VTribCBS: "0.00",
		PAliqIBSUF: "0.05", VTribIBSUF: "0.00",
		PAliqIBSMun: "0.05", VTribIBSMun: "0.00",
	}
	efetiva := calcularCompraGovEfetiva(cg, 1, decZero(), "2026-12-31", decInteiro(200))
	if efetiva == nil {
		t.Fatal("esperava valores efetivos")
	}
	if efetiva.VTribCBS.String() != "0.00" || efetiva.VTribIBSUF.String() != "0.00" || efetiva.VTribIBSMun.String() != "0.00" {
		t.Fatalf("não deve recalcular tributo devido pela alíquota antes de 2027: %+v", efetiva)
	}
	if efetiva.PAliqCBS.String() != "8.4" && efetiva.PAliqCBS.String() != "8.40" {
		t.Fatalf("alíquota CBS original inesperada: %s", efetiva.PAliqCBS.String())
	}
}

func TestObservabilidadeGlobalDiferenciaAusenteEmBranco(t *testing.T) {
	casos := []struct {
		nome    string
		corpo   string
		codigo  string
		pointer string
		detalhe string
	}{
		{
			nome:    "id_ausente",
			corpo:   `{"versao":"1","municipio":4314902,"itens":[{"numero":1}]}`,
			codigo:  "VAL-001",
			pointer: "#/id",
			detalhe: "must not be null",
		},
		{
			nome:    "id_vazio",
			corpo:   `{"id":"","versao":"1","municipio":4314902,"itens":[{"numero":1}]}`,
			codigo:  "VAL-002",
			pointer: "#/id",
			detalhe: "must not be blank",
		},
		{
			nome:    "id_espacos",
			corpo:   `{"id":"   ","versao":"1","municipio":4314902,"itens":[{"numero":1}]}`,
			codigo:  "VAL-002",
			pointer: "#/id",
			detalhe: "must not be blank",
		},
		{
			nome:    "versao_ausente",
			corpo:   `{"id":"op","municipio":4314902,"itens":[{"numero":1}]}`,
			codigo:  "VAL-001",
			pointer: "#/versao",
			detalhe: "must not be null",
		},
		{
			nome:    "versao_em_branco",
			corpo:   `{"id":"op","versao":"  ","municipio":4314902,"itens":[{"numero":1}]}`,
			codigo:  "VAL-002",
			pointer: "#/versao",
			detalhe: "must not be blank",
		},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			res, err := servicoRegularTeste.Calcular(context.Background(), regime.Requisicao{
				Operacao:     "calcularObservabilidadeRegimeGeral",
				Corpo:        []byte(caso.corpo),
				TipoConteudo: "application/json",
			})
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if res.Status != http.StatusUnprocessableEntity {
				t.Fatalf("status inesperado: %d corpo=%s", res.Status, res.Corpo)
			}
			var p problemDetailErros
			if err := json.Unmarshal(res.Corpo, &p); err != nil {
				t.Fatalf("json inválido: %v corpo=%s", err, res.Corpo)
			}
			if p.Status != http.StatusUnprocessableEntity {
				t.Fatalf("status do problem inesperado: %d", p.Status)
			}
			encontrou := false
			for _, e := range p.Errors {
				if e.Code == caso.codigo && e.Pointer == caso.pointer && strings.Contains(e.Detail, caso.detalhe) {
					encontrou = true
				}
			}
			if !encontrou {
				t.Fatalf("esperava %s em %s com %q, obtido %+v", caso.codigo, caso.pointer, caso.detalhe, p.Errors)
			}
		})
	}
}

func TestRespostaErrosGlobaisObservabilidadeRespeitaStatus(t *testing.T) {
	casos := []struct {
		nome   string
		erros  []ErroDetalheSaida
		status int
	}{
		{
			nome:   "validacao",
			erros:  []ErroDetalheSaida{{Code: "VAL-002", Title: "Campo obrigatório em branco"}},
			status: http.StatusUnprocessableEntity,
		},
		{
			nome:   "nao_implementado",
			erros:  []ErroDetalheSaida{{Code: "REG-090", Title: "Operação não implementada"}},
			status: http.StatusNotImplemented,
		},
		{
			nome:   "erro_interno",
			erros:  []ErroDetalheSaida{{Code: "REG-099", Title: "Erro interno do sistema"}},
			status: http.StatusInternalServerError,
		},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			res, err := respostaErrosGlobaisObservabilidade("http://localhost", caso.erros)
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if res.Status != caso.status {
				t.Fatalf("status inesperado: %d, esperado %d", res.Status, caso.status)
			}
			var p problemDetailErros
			if err := json.Unmarshal(res.Corpo, &p); err != nil {
				t.Fatalf("json inválido: %v corpo=%s", err, res.Corpo)
			}
			if p.Status != caso.status {
				t.Fatalf("status do problem inesperado: %d, esperado %d", p.Status, caso.status)
			}
		})
	}
}
