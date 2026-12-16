package regular

import (
	"bytes"
	"context"
	"encoding/json"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/versao"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

func executarM9(t *testing.T, operacao string, corpo []byte, params map[string]string) (regime.Resultado, error) {
	t.Helper()
	return servicoRegularTeste.Calcular(context.Background(), regime.Requisicao{
		Operacao:   operacao,
		Parametros: params,
		Corpo:      corpo,
	})
}

func TestPedagioRateioGoXJava(t *testing.T) {
	entrada, err := os.ReadFile("testdata/m9/pedagio_entrada.json")
	if err != nil {
		// usa o caso oficial embutido no teste quando o arquivo não existe
		entrada = []byte(`{
			"dataHoraEmissao":"2026-06-03T03:00:00-03:00",
			"ufMunicipioOrigem":"AC","codigoMunicipioOrigem":1200013,
			"cst":"000","cClassTrib":"000002","baseCalculo":200,
			"trechos":[
				{"numero":1,"uf":"AC","municipio":1200013,"extensao":10},
				{"numero":2,"uf":"AC","municipio":1200054,"extensao":20},
				{"numero":3,"uf":"AL","municipio":2700102,"extensao":30},
				{"numero":4,"uf":"AL","municipio":2700201,"extensao":40}
			]}`)
	}
	res, err := executarM9(t, "calcularPedagio", entrada, nil)
	if err != nil {
		t.Fatalf("pedágio falhou: %v", err)
	}
	if res.Status != 200 {
		t.Fatalf("status=%d", res.Status)
	}
	var saida PedagioSaida
	if err := json.Unmarshal(res.Corpo, &saida); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if saida.MunicipioOrigem != 1200013 || string(saida.BaseCalculo) != "200.00" || string(saida.ExtensaoTotal) != "100" {
		t.Fatalf("cabeçalho inesperado: %+v", saida)
	}
	if len(saida.Trechos) != 4 {
		t.Fatalf("trechos=%d", len(saida.Trechos))
	}
	t1 := saida.Trechos[0]
	if string(t1.CBS.TributoCalculado) != "0.18" || string(t1.IBSEstadual.TributoCalculado) != "0.02" ||
		string(t1.IBSMunicipal.TributoCalculado) != "0.00" {
		t.Fatalf("trecho 1 inesperado: %+v %+v %+v", t1.CBS, t1.IBSEstadual, t1.IBSMunicipal)
	}
	t4 := saida.Trechos[3]
	if string(t4.CBS.TributoCalculado) != "0.72" || string(t4.IBSEstadual.TributoCalculado) != "0.08" {
		t.Fatalf("trecho 4 inesperado: %+v %+v", t4.CBS, t4.IBSEstadual)
	}
	if saida.Total.CBSTotal.ValorApurado != "1.80" || saida.Total.IBSEstadualTotal.ValorApurado != "0.20" {
		t.Fatalf("totais inesperados: %+v", saida.Total)
	}
}

func TestPedagioValidacoes(t *testing.T) {
	casos := []string{
		`{"dataHoraEmissao":"2026-06-03T03:00:00-03:00","ufMunicipioOrigem":"AC","codigoMunicipioOrigem":1200013,"cst":"000","cClassTrib":"000002","baseCalculo":200,"trechos":[{"numero":1,"uf":"AC","municipio":1200013,"extensao":10},{"numero":1,"uf":"AC","municipio":1200054,"extensao":20}]}`,
		`{"dataHoraEmissao":"2026-06-03T03:00:00-03:00","ufMunicipioOrigem":"RS","codigoMunicipioOrigem":1200013,"cst":"000","cClassTrib":"000002","baseCalculo":200,"trechos":[{"numero":1,"uf":"AC","municipio":1200013,"extensao":10}]}`,
	}
	for _, corpo := range casos {
		if _, err := executarM9(t, "calcularPedagio", []byte(corpo), nil); err == nil {
			t.Fatalf("esperava erro para %s", corpo)
		}
	}
}

func TestNfseBaseCalculo(t *testing.T) {
	res, err := executarM9(t, "calcularBaseCalculoNfse", []byte(`{"anoFatoGerador":2026,"valorServico":105,"descontoIncondicional":5,"iss":0,"pis":0,"cofins":0,"vCalcReeRepRes":0,"vCalcDedRedIBSCBS":0}`), nil)
	if err != nil {
		t.Fatalf("base NFS-e falhou: %v", err)
	}
	if string(res.Corpo) != `{"baseCalculo":100.00}` {
		t.Fatalf("corpo=%s", res.Corpo)
	}
	if _, err := executarM9(t, "calcularBaseCalculoNfse", []byte(`{"anoFatoGerador":2025,"valorServico":100}`), nil); err == nil {
		t.Fatal("ano 2025 deveria falhar")
	}
	if _, err := executarM9(t, "calcularBaseCalculoNfse", []byte(`{"anoFatoGerador":2026,"valorServico":100,"descontoIncondicional":200}`), nil); err == nil {
		t.Fatal("base negativa deveria falhar")
	}
	if _, err := executarM9(t, "calcularBaseCalculoNfse", []byte(`{"anoFatoGerador":2027,"valorServico":100,"pis":1}`), nil); err == nil {
		t.Fatal("PIS em 2027 deveria falhar")
	}
}

func TestNfseIndicadoresELocais(t *testing.T) {
	params := map[string]string{"cIndOp": "020301", "dataOcorrenciaFatoGerador": "2026-06-15"}
	res, err := executarM9(t, "consultarLocalOperacao", nil, params)
	if err != nil {
		t.Fatalf("local operação falhou: %v", err)
	}
	var local NfseLocalOperacaoOutput
	if err := json.Unmarshal(res.Corpo, &local); err != nil {
		t.Fatal(err)
	}
	if local.CodigoLocalFornecimento == nil || *local.CodigoLocalFornecimento != 14 ||
		local.CodigoLocalIncidencia == nil || *local.CodigoLocalIncidencia != 6 {
		t.Fatalf("local inesperado: %+v", local)
	}

	res, err = executarM9(t, "consultarIndicadoresOperacao", nil, map[string]string{
		"dataOcorrenciaFatoGerador": "2026-06-15", "nbs": "115021000",
	})
	if err != nil {
		t.Fatalf("indicadores falhou: %v", err)
	}
	if !strings.Contains(string(res.Corpo), `"cIndOp":"100301"`) {
		t.Fatalf("indicadores inesperados: %s", res.Corpo)
	}

	res, err = executarM9(t, "consultarLocaisFornecimento", nil, nil)
	if err != nil {
		t.Fatalf("locais fornecimento falhou: %v", err)
	}
	var locais []NfseCodigoDescricaoOutput
	if err := json.Unmarshal(res.Corpo, &locais); err != nil || len(locais) != 29 {
		t.Fatalf("locais=%d err=%v", len(locais), err)
	}
	res, err = executarM9(t, "consultarLocaisIncidencia", nil, map[string]string{"codigo": "3"})
	if err != nil {
		t.Fatalf("local incidência falhou: %v", err)
	}
	if !strings.Contains(string(res.Corpo), `"codigo":3`) {
		t.Fatalf("local incidência inesperado: %s", res.Corpo)
	}

	res, err = executarM9(t, "validarIndicadorOperacao", []byte(`{"cIndOp":"100301","cClassTrib":"000001","nbs":"115021000","cTribNac":"0101","dataOcorrenciaFatoGerador":"2026-06-15"}`), nil)
	if err != nil {
		t.Fatalf("validar indicador falhou: %v", err)
	}
	if !strings.Contains(string(res.Corpo), `"valido":true`) {
		t.Fatalf("validação inesperada: %s", res.Corpo)
	}

	res, err = executarM9(t, "consultarSituacoesClassificacoesPorNbs", nil, map[string]string{
		"nbs": "115021000", "data": "2026-06-15",
	})
	if err != nil {
		t.Fatalf("situações por NBS falhou: %v", err)
	}
	if !strings.Contains(string(res.Corpo), `"codigoClassificacaoTributaria":"000001"`) {
		t.Fatalf("situações inesperadas: %s", res.Corpo)
	}
}

func TestDadosAbertosM9(t *testing.T) {
	casos := []struct {
		op     string
		params map[string]string
		trecho string
	}{
		{"consultarUfs", nil, `"sigla":"SP"`},
		{"consultarMunicipiosPorSiglaUf", map[string]string{"siglaUf": "SP"}, `"codigo":3550308`},
		{"consultarCstsComClassificacoesCbsIbs", map[string]string{"data": "2026-06-15"}, `"classificacoesTributarias"`},
		{"consultarClassificacoesTributariasPorIdSituacaoTributaria", map[string]string{"idSituacaoTributaria": "1", "data": "2026-06-15"}, `"codigo"`},
		{"listarPorCstImpostoSeletivo", map[string]string{"cst": "000", "data": "2027-01-15"}, `"tiposDfeClassificacao"`},
		{"listarPorCstCbsIbs", map[string]string{"cst": "000", "data": "2026-06-15"}, `"tiposDfeClassificacao"`},
		{"consultarClassificacaoTributariaCbsIbsPorCodigo", map[string]string{"cClassTrib": "000001", "data": "2026-06-15"}, `"codigo":"000001"`},
		{"consultarClassificacaoTributariaIsPorCodigo", map[string]string{"cClassTrib": "000001", "data": "2027-01-15"}, `"codigo":"000001"`},
		{"consultarClassificacoesTributariasCbsIbs", map[string]string{"data": "2026-06-15"}, `"percentualReducaoCbs"`},
		{"consultarClassificacoesTributariasCbsIbsPorAtores", map[string]string{"data": "2026-06-15", "siglaDfe": "NF-e"}, `"codigo"`},
		{"consultarClassificacoesTributariasImpostoSeletivo", map[string]string{"data": "2027-01-15"}, `"codigo"`},
		{"listarClassificacoesTributariasPorNbs", map[string]string{"nbs": "115021000", "data": "2026-06-15"}, `"000001"`},
		{"consultarSituacoesTributariasImpostoSeletivo", map[string]string{"data": "2027-01-15"}, `"codigo"`},
		{"consultarNcm", map[string]string{"ncm": "24021000", "data": "2026-06-15"}, `"tributadoPeloImpostoSeletivo"`},
		{"consultarNcmsVigentes", map[string]string{"data": "2026-06-15"}, `"ncm":"24021000"`},
		{"consultarNbs", map[string]string{"nbs": "115021000", "data": "2026-06-15"}, `"tributadoPeloImpostoSeletivo"`},
		{"listarNbs", map[string]string{"data": "2026-06-15"}, `"codigo":"115021000"`},
		{"listarNbsAplicaveisPorClassificacao", map[string]string{"cClassTrib": "000001", "data": "2026-06-15"}, `"codigo"`},
		{"consultarFundamentacoesLegais", map[string]string{"data": "2026-06-15"}, `"conjuntoTributo":"CBS e IBS"`},
		{"consultarAliquotaUniao", map[string]string{"data": "2026-06-15"}, `"aliquotaReferencia"`},
		{"consultarAliquotaUf", map[string]string{"codigoUf": "35", "data": "2026-06-15"}, `"aliquotaReferencia"`},
		{"consultarAliquotaMunicipio", map[string]string{"codigoMunicipio": "3550308", "data": "2026-06-15"}, `"aliquotaReferencia"`},
		{"consultarValidadeDfeClassificacaoTributaria", map[string]string{"siglaDfe": "NF-e", "cClassTrib": "000001", "data": "2026-06-15"}, `"nomenclatura"`},
		{"consultarCstsComClassificacoesIs", map[string]string{"data": "2027-01-15"}, `"classificacoesTributarias"`},
		{"consultarTiposDfeAgrupados", map[string]string{"data": "2026-06-15"}, `"grupos"`},
		{"consultarVersaoDadosAbertos", nil, `"versaoDb":"V0074"`},
		{"consultarRedutoresCompraGovernamental", nil, `"inicioVigencia"`},
		{"consultarTransferenciasCBS", nil, `"inicioVigencia"`},
		{"consultarTransferenciasIBS", nil, `"valor":100`},
		{"consultarNomenclatura", map[string]string{"siglaDfe": "NF-e", "cClassTrib": "000001", "data": "2026-06-15"}, `"nomenclatura"`},
		{"consultarAtoresAgrupados", map[string]string{"data": "2026-06-15"}, `"atores"`},
		{"validarNbsAplicavel", map[string]string{"cClassTrib": "000001", "nbs": "115021000", "dataOcorrenciaFatoGerador": "2026-06-15"}, `"valido"`},
		{"validarNcmAplicavel", map[string]string{"cClassTrib": "000001", "ncm": "24021000", "dataOcorrenciaFatoGerador": "2026-06-15"}, `"valido"`},
	}
	for _, caso := range casos {
		res, err := executarM9(t, caso.op, nil, caso.params)
		if err != nil {
			t.Errorf("%s falhou: %v", caso.op, err)
			continue
		}
		if caso.op == "consultarTiposDfeAgrupados" {
			if !strings.Contains(string(res.Corpo), `"id"`) || !strings.Contains(string(res.Corpo), `"tipos"`) {
				t.Errorf("%s resposta inesperada: %s", caso.op, res.Corpo)
			}
			continue
		}
		if !strings.Contains(string(res.Corpo), caso.trecho) {
			t.Errorf("%s sem %q: %s", caso.op, caso.trecho, res.Corpo)
		}
	}
}

func TestXmlListasGeracaoEValidacao(t *testing.T) {
	res, err := executarM9(t, "listarDocumentosGeracao", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(res.Corpo), `"nfe"`) || strings.Contains(string(res.Corpo), `"nfse"`) {
		t.Fatalf("lista geração inesperada: %s", res.Corpo)
	}
	res, err = executarM9(t, "listarDocumentosValidacao", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(res.Corpo), `"nfse"`) {
		t.Fatalf("lista validação inesperada: %s", res.Corpo)
	}

	roc, err := os.ReadFile("testdata/m9/roc_entrada.json")
	if err != nil {
		t.Fatal(err)
	}
	raizes := map[string]string{
		"nfe": "infNFe", "nfce": "infNFe", "cte": "infCte", "cte-simplificado": "infCte",
		"bpe": "infBPe", "bpe-tm": "infBPe", "nf3e": "infNF3e",
	}
	for tipo, raiz := range raizes {
		res, err := executarM9(t, "gerarXml", roc, map[string]string{"tipo": tipo})
		if err != nil {
			t.Errorf("gerarXml %s falhou: %v", tipo, err)
			continue
		}
		if res.TipoConteudo != "application/xml" || !strings.Contains(string(res.Corpo), "<"+raiz) {
			t.Errorf("xml %s inesperado: %s", tipo, res.Corpo)
		}
		validacao, err := executarM9(t, "validarXml", res.Corpo, map[string]string{"tipo": tipo, "subtipo": "grupo"})
		if err != nil || !strings.Contains(string(validacao.Corpo), "true") {
			t.Errorf("validarXml %s falhou: err=%v corpo=%s", tipo, err, validacao.Corpo)
		}
	}

	nfe, err := os.ReadFile("testdata/m9/nfe_grupo.xml")
	if err != nil {
		t.Fatal(err)
	}
	res, err = executarM9(t, "validarXml", nfe, map[string]string{"tipo": "nfe", "subtipo": "grupo"})
	if err != nil || string(res.Corpo) != "true" {
		t.Fatalf("validar NFe de entrada falhou: err=%v corpo=%s", err, res.Corpo)
	}
	cte, err := os.ReadFile("testdata/m9/cte_grupo.xml")
	if err != nil {
		t.Fatal(err)
	}
	res, err = executarM9(t, "validarXml", cte, map[string]string{"tipo": "cte", "subtipo": "grupo"})
	if err != nil || string(res.Corpo) != "true" {
		t.Fatalf("validar CTe de entrada falhou: err=%v corpo=%s", err, res.Corpo)
	}
	if _, err := executarM9(t, "validarXml", []byte("<infNFe><x></infNFe>"), map[string]string{"tipo": "nfe", "subtipo": "grupo"}); err == nil {
		t.Fatal("XML malformado deveria falhar")
	}
	if _, err := executarM9(t, "validarXml", []byte("<infCte/>"), map[string]string{"tipo": "nfe", "subtipo": "grupo"}); err == nil {
		t.Fatal("raiz errada deveria falhar")
	}
	if _, err := executarM9(t, "gerarXml", []byte(`{}`), map[string]string{"tipo": "nfse"}); err == nil {
		t.Fatal("NFSe não é suportada para geração")
	}
}

type casoDiferencialM9 struct {
	Nome         string            `json:"nome"`
	Metodo       string            `json:"metodo"`
	Caminho      string            `json:"caminho"`
	Operacao     string            `json:"operacao"`
	Parametros   map[string]string `json:"parametros"`
	Corpo        json.RawMessage   `json:"corpo"`
	CorpoTexto   string            `json:"corpoTexto"`
	Status       int               `json:"status"`
	TipoConteudo string            `json:"tipoConteudo"`
	Resposta     json.RawMessage   `json:"resposta"`
	RespostaXML  string            `json:"respostaXml"`
}

// TestDiferencialM9CuradoGoXJava compara as respostas do serviço regular com
// respostas gravadas do oráculo Java para todos os endpoints do M9.
func TestDiferencialM9CuradoGoXJava(t *testing.T) {
	dados, err := os.ReadFile("testdata/diferencial/m9.json")
	if err != nil {
		t.Fatalf("ler casos diferenciais do M9: %v", err)
	}
	var casos []casoDiferencialM9
	if err := json.Unmarshal(dados, &casos); err != nil {
		t.Fatalf("json de casos diferenciais do M9: %v", err)
	}
	if len(casos) == 0 {
		t.Fatal("nenhum caso diferencial do M9")
	}
	versaoAnterior := versao.Version
	versao.Version = "1.7.3"
	t.Cleanup(func() { versao.Version = versaoAnterior })
	t.Setenv("RTC_AMBIENTE", "offline")

	for _, caso := range casos {
		caso := caso
		t.Run(caso.Nome, func(t *testing.T) {
			corpo := caso.Corpo
			if caso.CorpoTexto != "" {
				corpo = []byte(caso.CorpoTexto)
			}
			res, err := servicoRegularTeste.Calcular(context.Background(), regime.Requisicao{
				Operacao:   caso.Operacao,
				Parametros: caso.Parametros,
				Corpo:      corpo,
			})
			if err != nil {
				t.Fatalf("cálculo Go falhou: %v", err)
			}
			if res.Status != caso.Status {
				t.Fatalf("status Go=%d, Java=%d", res.Status, caso.Status)
			}
			if strings.HasPrefix(caso.TipoConteudo, "application/xml") {
				if !strings.HasPrefix(res.TipoConteudo, "application/xml") {
					t.Fatalf("content-type Go=%q, esperado XML", res.TipoConteudo)
				}
				if string(res.Corpo) != caso.RespostaXML {
					t.Fatalf("XML divergente em %s\nGo:\n%s\nJava:\n%s", caso.Nome, res.Corpo, caso.RespostaXML)
				}
				return
			}
			if !strings.HasPrefix(res.TipoConteudo, "application/json") {
				t.Fatalf("content-type Go=%q, esperado JSON", res.TipoConteudo)
			}
			compararJSONM9(t, caso.Nome, res.Corpo, caso.Resposta)
		})
	}
}

func numeroJSONIgualM9(a, b json.Number) bool {
	ra, okA := new(big.Rat).SetString(a.String())
	rb, okB := new(big.Rat).SetString(b.String())
	return okA && okB && ra.Cmp(rb) == 0
}

func valoresJSONIgualM9(a, b any) bool {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k, v := range x {
			yv, existe := y[k]
			if !existe || !valoresJSONIgualM9(v, yv) {
				return false
			}
		}
		return true
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !valoresJSONIgualM9(x[i], y[i]) {
				return false
			}
		}
		return true
	case json.Number:
		y, ok := b.(json.Number)
		return ok && numeroJSONIgualM9(x, y)
	default:
		return a == b
	}
}

func compararJSONM9(t *testing.T, nome string, obtido, esperado []byte) {
	t.Helper()
	var a, b any
	decA := json.NewDecoder(bytes.NewReader(obtido))
	decA.UseNumber()
	if err := decA.Decode(&a); err != nil {
		t.Fatalf("json Go inválido em %s: %v corpo=%s", nome, err, obtido)
	}
	decB := json.NewDecoder(bytes.NewReader(esperado))
	decB.UseNumber()
	if err := decB.Decode(&b); err != nil {
		t.Fatalf("json Java inválido em %s: %v corpo=%s", nome, err, esperado)
	}
	if valoresJSONIgualM9(a, b) {
		return
	}
	as, _ := json.MarshalIndent(a, "", "  ")
	bs, _ := json.MarshalIndent(b, "", "  ")
	t.Fatalf("divergência em %s\nGo:\n%s\nEsperado (Java):\n%s", nome, as, bs)
}
