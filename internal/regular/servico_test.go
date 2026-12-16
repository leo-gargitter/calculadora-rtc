package regular

import (
	"context"
	"fmt"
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

func TestValidacaoTributacaoRegularInformadaIndevidamente(t *testing.T) {
	corpo := `{
		"id":"trib-regular-indevido","versao":"1","dataHoraEmissao":"2026-01-01T09:50:05-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"ncm":"24021000","cst":"000","cClassTrib":"000001","baseCalculo":200,
			"tributacaoRegular":{"cst":"000","cClassTrib":"000001"}
		}]
	}`
	exigirCodigoErro(t, corpo, "REG-022")
}

func TestValidacaoImpostoSeletivoInformadoIndevidamente(t *testing.T) {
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
	exigirCodigoErro(t, corpo, "REG-014")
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

func TestClassificacaoMonofasicaNaoBloqueadaPorAjuste(t *testing.T) {
	corpo := `{
		"id":"mono-combustivel","versao":"1","dhFatoGerador":"2027-01-01T00:00:00-03:00",
		"municipio":4314902,"uf":"RS",
		"itens":[{
			"numero":1,"cst":"620","cClassTrib":"620001","baseCalculo":200,
			"quantidade":10
		}]
	}`
	if _, err := executarOperacaoRegular(t, "calcularRegimeGeral", corpo); err != nil {
		t.Fatalf("classificação monofásica não deve ser bloqueada pelo ajuste: %v", err)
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
