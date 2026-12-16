package simples

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

var (
	catTeste     *catalogo.Catalogo
	servicoTeste *Servico
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "rtc-simples-teste-*")
	if err != nil {
		panic(err)
	}
	cat, err := catalogo.AbrirComOpcoes(context.Background(), catalogo.Opcoes{DirCache: dir})
	if err != nil {
		os.RemoveAll(dir)
		panic(err)
	}
	catTeste = cat
	servicoTeste = NovoServico(cat)
	code := m.Run()
	cat.Close()
	os.RemoveAll(dir)
	os.Exit(code)
}

func calcularTeste(t *testing.T, operacao, corpo string) (OperacaoSaida, int, error) {
	t.Helper()
	res, err := servicoTeste.Calcular(context.Background(), regime.Requisicao{
		Operacao:     operacao,
		Corpo:        []byte(corpo),
		TipoConteudo: "application/json",
	})
	if err != nil {
		return OperacaoSaida{}, 0, err
	}
	var saida OperacaoSaida
	if err := json.Unmarshal(res.Corpo, &saida); err != nil {
		t.Fatalf("json inválido: %v corpo=%s", err, res.Corpo)
	}
	return saida, res.Status, nil
}

func TestServicoClassicoBasico(t *testing.T) {
	corpo := `{"id":"c1","versao":"2.0.0","data":"2027-03-15","tpDoc":"55","CRT":"1","itens":[{"numero":1,"cAtivSN":"01","cClassTrib":"000001","baseCalculo":"1000.00","valorImpostoSeletivo":"0.00","pIBSSN":"0.0129","pCBSSN":"1.1612"}]}`
	saida, status, err := calcularTeste(t, "calcularTributosSimplesNacional", corpo)
	if err != nil || status != http.StatusOK {
		t.Fatalf("status=%d err=%v", status, err)
	}
	if saida.ResolucaoAliquotas != nil {
		t.Fatal("endpoint clássico não deve retornar resolucaoAliquotas")
	}
	if len(saida.Objetos) != 1 || saida.Objetos[0].EstadoItem != "CALCULADO" {
		t.Fatalf("objetos inesperados: %+v", saida.Objetos)
	}
	trib := saida.Objetos[0].TribCalc
	if *trib.VIBSSN != "0.13" || *trib.VCBSSN != "11.61" || *trib.TotalItem != "11.74" {
		t.Fatalf("tributos inesperados: %+v", trib)
	}
	if saida.Total == nil || *saida.Total.TotalTributos != "11.74" {
		t.Fatalf("total inesperado: %+v", saida.Total)
	}
}

func TestServicoNaoAssistidoBasicoEResolucao(t *testing.T) {
	corpo := `{"id":"n1","versao":"3.0.0","data":"2027-03-15","tpDoc":"55","CRT":"1","aliquotasEfetivas":{"fatorR":false,"impedimentoSublimite":false,"anexoI":{"pCBSSN":"1.1612","pIBSSN":"0.0129"}},"itens":[{"numero":1,"cAtivSN":"01","cClassTrib":"000001","baseCalculo":"1000.00","valorImpostoSeletivo":"10.00"}]}`
	saida, _, err := calcularTeste(t, "calcularTributosSimplesNacionalNaoAssistido", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if saida.ResolucaoAliquotas == nil || len(saida.ResolucaoAliquotas.Itens) != 1 {
		t.Fatalf("resolução ausente: %+v", saida.ResolucaoAliquotas)
	}
	res := saida.ResolucaoAliquotas.Itens[0]
	if res.AnexoAplicado == nil || *res.AnexoAplicado != "I" || res.Motivo != "RESOLVIDA" {
		t.Fatalf("resolução inesperada: %+v", res)
	}
	if res.PIBSSN == nil || *res.PIBSSN != "0.0129" || res.PCBSSN == nil || *res.PCBSSN != "1.1612" {
		t.Fatalf("alíquotas da resolução inesperadas: %+v", res)
	}
	if *saida.Objetos[0].TribCalc.TotalItem != "21.74" {
		t.Fatalf("total item=%s", *saida.Objetos[0].TribCalc.TotalItem)
	}
	if *saida.Total.TotalIs != "10.00" || *saida.Total.TotalTributos != "21.74" {
		t.Fatalf("total inesperado: %+v", saida.Total)
	}
}

func TestServicoNaoAssistidoSomenteReceita(t *testing.T) {
	corpo := `{"id":"n2","versao":"3.0.0","data":"2027-03-15","tpDoc":"55","CRT":"1","tpRegimeIBSCBS":"1","itens":[{"numero":1,"cClassTrib":"000001","baseCalculo":"1000.00","valorImpostoSeletivo":"0.00"}]}`
	saida, _, err := calcularTeste(t, "calcularTributosSimplesNacionalNaoAssistido", corpo)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if saida.ResolucaoAliquotas != nil {
		t.Fatal("SOMENTE_RECEITA não deve retornar resolução")
	}
	obj := saida.Objetos[0]
	if obj.EstadoItem != "NAO_CALCULADO" || obj.MotivoEstado == nil || obj.MotivoEstado.Codigo != "REGIME_SOMENTE_RECEITA" {
		t.Fatalf("objeto inesperado: %+v", obj)
	}
	if saida.Total == nil || *saida.Total.VRBSNtot != "1000.00" || saida.Total.VBC != nil {
		t.Fatalf("total inesperado: %+v", saida.Total)
	}
}

func TestServicoErrosEstruturados(t *testing.T) {
	_, _, err := calcularTeste(t, "calcularTributosSimplesNacionalNaoAssistido",
		`{"id":"n","versao":"3","data":"2027-03-15","tpDoc":"55","CRT":"1","itens":[{"numero":1,"cClassTrib":"000001","baseCalculo":"10.00","valorImpostoSeletivo":"0.00"}]}`)
	var estruturado *Erro
	if !errors.As(err, &estruturado) {
		t.Fatalf("erro não estruturado: %T %v", err, err)
	}
	if estruturado.StatusHTTP() != 422 || estruturado.Codigo != "SIMPLES-039" {
		t.Fatalf("erro inesperado: %+v", estruturado)
	}
	if len(estruturado.Detalhes) != 1 || !strings.Contains(estruturado.Detalhes[0], "#/aliquotasEfetivas") {
		t.Fatalf("detalhes inesperados: %v", estruturado.Detalhes)
	}

	corpoInvalido := `{"id":"n","versao":"3","data":"2027-03-15","tpDoc":"55","CRT":"1","aliquotasEfetivas":{"anexoI":{"pCBSSN":"1.0","pIBSSN":"0.1"}},"itens":[{"numero":1,"cAtivSN":"01","cClassTrib":"000001","baseCalculo":"abc","valorImpostoSeletivo":"0.00"}]}`
	saida, _, err := calcularTeste(t, "calcularTributosSimplesNacionalNaoAssistido", corpoInvalido)
	if err != nil {
		t.Fatalf("erro item não deveria ser global: %v", err)
	}
	obj := saida.Objetos[0]
	if obj.EstadoItem != "INCONSISTENCIA_ENTRADA" || len(obj.Erros) != 1 {
		t.Fatalf("item inesperado: %+v", obj)
	}
	if obj.Erros[0].Codigo != "SIMPLES-002" || obj.Erros[0].Pointer != "#/itens/0/baseCalculo" {
		t.Fatalf("detalhe inesperado: %+v", obj.Erros[0])
	}
	if saida.Total != nil {
		t.Fatalf("item com erro não deve gerar total: %+v", saida.Total)
	}
}

func TestServicoCorpoInvalidoOuOperacaoDesconhecida(t *testing.T) {
	_, err := servicoTeste.Calcular(context.Background(), regime.Requisicao{Operacao: "calcularTributosSimplesNacional", Corpo: []byte("{")})
	var estruturado *Erro
	if !errors.As(err, &estruturado) || estruturado.StatusHTTP() != http.StatusBadRequest {
		t.Fatalf("json inválido deveria dar 400: %v", err)
	}
	_, err = servicoTeste.Calcular(context.Background(), regime.Requisicao{Operacao: "outra"})
	if !errors.As(err, &estruturado) || estruturado.StatusHTTP() != http.StatusNotImplemented {
		t.Fatalf("operação desconhecida deveria dar 501: %v", err)
	}
}
