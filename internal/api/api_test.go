package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/leo-gargitter/calculadora-rtc/internal/api/erros"
	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/middleware"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
	"github.com/leo-gargitter/calculadora-rtc/internal/simples"
)

type regimeFake struct {
	recebida  regime.Requisicao
	resultado regime.Resultado
	err       error
	chamadas  int
}

func (r *regimeFake) Calcular(_ context.Context, requisicao regime.Requisicao) (regime.Resultado, error) {
	r.chamadas++
	r.recebida = requisicao
	return r.resultado, r.err
}

func echoTeste(op Opcoes) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestID(), middleware.Cabecalhos("1.2.3", "V0074"))
	Registrar(e, op)
	return e
}

func requisitar(e *echo.Echo, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	if corpo != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestRotasComHeadersECabecalhosDeVersao(t *testing.T) {
	e := echoTeste(Opcoes{Servico: "rtc"})

	rec := requisitar(e, http.MethodPost, "/api/calculadora/regime-geral", `{"id":"1"}`)
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get(middleware.HeaderServiceVersion) != "1.2.3" ||
		rec.Header().Get(middleware.HeaderCatalogoVersao) != "V0074" {
		t.Fatalf("headers ausentes: %v", rec.Header())
	}
	var resposta middleware.ErroResposta
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if resposta.Codigo != "REG-090" {
		t.Fatalf("código=%q", resposta.Codigo)
	}

	rec = requisitar(e, http.MethodPost, "/api/calculadora/observabilidade/simples-nacional", `{}`)
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status simples=%d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil || resposta.Codigo != "SIMPLES-090" {
		t.Fatalf("erro simples inesperado: %+v err=%v", resposta, err)
	}
}

func TestTodasAsRotasRegistradas(t *testing.T) {
	e := echoTeste(Opcoes{Servico: "rtc"})
	for _, r := range rotas() {
		caminho := r.Caminho
		for _, nome := range []string{"{idSituacaoTributaria}", "{cst}", "{cClassTrib}", "{siglaDfe}", "{codigo}"} {
			caminho = strings.ReplaceAll(caminho, nome, "1")
		}
		corpo := ""
		if r.Metodo == http.MethodPost {
			corpo = "{}"
		}
		rec := requisitar(e, r.Metodo, caminho, corpo)
		if rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed {
			t.Errorf("rota não registrada: %s %s -> %d", r.Metodo, r.Caminho, rec.Code)
		}
	}
}

func TestDespachoParaRegime(t *testing.T) {
	fake := &regimeFake{
		resultado: regime.Resultado{
			Status:       http.StatusCreated,
			Corpo:        json.RawMessage(`{"resultado":"ok"}`),
			TipoConteudo: echo.MIMEApplicationJSON,
			Cabecalhos:   map[string]string{"X-Calculo": "sim"},
		},
	}
	e := echoTeste(Opcoes{Servico: "rtc", Regular: fake})

	rec := requisitar(e, http.MethodPost, "/api/calculadora/regime-geral?data=2026-01-01&tx=1&tx=2", `{"id":"abc"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Calculo") != "sim" {
		t.Fatalf("header de resposta ausente: %v", rec.Header())
	}
	if rec.Body.String() != `{"resultado":"ok"}` {
		t.Fatalf("corpo=%q", rec.Body.String())
	}
	if fake.chamadas != 1 || fake.recebida.Operacao != "calcularRegimeGeral" {
		t.Fatalf("chamada inesperada: %+v", fake.recebida)
	}
	if fake.recebida.Parametros["data"] != "2026-01-01" || fake.recebida.Parametros["tx"] != "1,2" {
		t.Fatalf("parâmetros=%v", fake.recebida.Parametros)
	}
	if string(fake.recebida.Corpo) != `{"id":"abc"}` {
		t.Fatalf("corpo recebido=%q", string(fake.recebida.Corpo))
	}
	if fake.recebida.TipoConteudo != echo.MIMEApplicationJSON {
		t.Fatalf("tipo=%q", fake.recebida.TipoConteudo)
	}
	if fake.recebida.Cabecalhos[middleware.HeaderRequestID] == "" {
		t.Fatalf("request id não propagado: %v", fake.recebida.Cabecalhos)
	}
}

func TestRegimeSemConteudoEErros(t *testing.T) {
	regular := &regimeFake{resultado: regime.Resultado{Status: http.StatusNoContent}}
	e := echoTeste(Opcoes{Servico: "rtc", Regular: regular})

	rec := requisitar(e, http.MethodGet, "/api/calculadora/dados-abertos/ufs", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d", rec.Code)
	}

	regular.err = erros.NovaFalha("REG-020", "uf")
	rec = requisitar(e, http.MethodGet, "/api/calculadora/dados-abertos/ufs", "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d", rec.Code)
	}
	var resposta middleware.ErroResposta
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if resposta.Codigo != "REG-020" || len(resposta.Detalhes) != 1 {
		t.Fatalf("resposta=%+v", resposta)
	}

	regular.err = errors.New("falha inesperada com 12345678909")
	rec = requisitar(e, http.MethodGet, "/api/calculadora/dados-abertos/ufs", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil || resposta.Codigo != "REG-099" {
		t.Fatalf("resposta=%+v err=%v", resposta, err)
	}
	if strings.Contains(rec.Body.String(), "12345678909") {
		t.Fatalf("erro interno vazou detalhe: %s", rec.Body.String())
	}
}

func TestFiltragemPorServico(t *testing.T) {
	regular := echoTeste(Opcoes{Servico: "rtc-regular"})
	if rec := requisitar(regular, http.MethodPost, "/api/calculadora/regime-geral", "{}"); rec.Code != http.StatusNotImplemented {
		t.Fatalf("regular status=%d", rec.Code)
	}
	if rec := requisitar(regular, http.MethodGet, "/api/versao", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("rota simples deveria ausentar no regular: %d", rec.Code)
	}

	simples := echoTeste(Opcoes{Servico: "rtc-simples"})
	if rec := requisitar(simples, http.MethodGet, "/api/versao", ""); rec.Code != http.StatusOK {
		t.Fatalf("simples versão status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := requisitar(simples, http.MethodPost, "/api/calculadora/regime-geral", "{}"); rec.Code != http.StatusNotFound {
		t.Fatalf("rota regular deveria ausentar no simples: %d", rec.Code)
	}
	if rec := requisitar(simples, http.MethodGet, "/api/versao/status", ""); rec.Code != http.StatusOK {
		t.Fatalf("versão status=%d", rec.Code)
	}
}

func TestConsultaCatalogoDeErros(t *testing.T) {
	e := echoTeste(Opcoes{Servico: "rtc"})

	rec := requisitar(e, http.MethodGet, "/api/calculadora/observabilidade/erros?codigo=REG-020", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	var d erros.Descricao
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if d.Codigo != "REG-020" || d.Titulo != "UF não encontrada" {
		t.Fatalf("descrição=%+v", d)
	}

	for _, codigo := range []string{"CAL-007", "CAL-999", "VAL-004"} {
		rec = requisitar(e, http.MethodGet, "/api/calculadora/observabilidade/erros?codigo="+codigo, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("código %s: status=%d body=%s", codigo, rec.Code, rec.Body.String())
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil || d.Codigo != codigo {
			t.Fatalf("descrição %s inesperada: %+v err=%v", codigo, d, err)
		}
	}

	if rec := requisitar(e, http.MethodGet, "/api/calculadora/observabilidade/erros?codigo=NAO-1", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("desconhecido status=%d", rec.Code)
	}
	if rec := requisitar(e, http.MethodGet, "/api/calculadora/observabilidade/erros", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("sem código status=%d", rec.Code)
	}

	rec = requisitar(e, http.MethodGet, "/api/calculadora/observabilidade/simples-nacional/erros?codigo=SIMPLES-001", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("simples status=%d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil || d.Codigo != "SIMPLES-001" {
		t.Fatalf("descrição simples=%+v err=%v", d, err)
	}
}

func TestTodoCodigoDoCatalogoConsultavelPelaAPI(t *testing.T) {
	e := echoTeste(Opcoes{Servico: "rtc"})
	for _, esperado := range erros.Listar() {
		caminho := "/api/calculadora/observabilidade/erros?codigo=" + esperado.Codigo
		rec := requisitar(e, http.MethodGet, caminho, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("código %s: status=%d body=%s", esperado.Codigo, rec.Code, rec.Body.String())
		}
		var obtido erros.Descricao
		if err := json.Unmarshal(rec.Body.Bytes(), &obtido); err != nil {
			t.Fatalf("código %s: json inválido: %v", esperado.Codigo, err)
		}
		if obtido.Codigo != esperado.Codigo {
			t.Fatalf("código %s: obtido %s", esperado.Codigo, obtido.Codigo)
		}
	}
}

func rotasOpenAPI(t *testing.T) map[string]bool {
	t.Helper()
	conteudo, err := os.ReadFile(filepath.Join("..", "..", "openapi.yaml"))
	if err != nil {
		t.Fatalf("ler openapi.yaml: %v", err)
	}
	metodos := map[string]bool{
		"get": true, "post": true, "put": true, "delete": true, "patch": true,
	}
	rotas := map[string]bool{}
	caminhoAtual := ""
	emPaths := false
	for _, linha := range strings.Split(string(conteudo), "\n") {
		if linha == "paths:" {
			emPaths = true
			continue
		}
		if emPaths && linha == "components:" {
			break
		}
		if !emPaths {
			continue
		}
		if strings.HasPrefix(linha, "  /") {
			caminhoAtual = strings.TrimRight(strings.TrimSpace(linha), ":")
			continue
		}
		if caminhoAtual != "" && strings.HasPrefix(linha, "    ") && !strings.HasPrefix(linha, "      ") {
			metodo := strings.TrimSuffix(strings.TrimSpace(linha), ":")
			if metodos[metodo] {
				rotas[strings.ToUpper(metodo)+" "+caminhoAtual] = true
			}
		}
	}
	if len(rotas) == 0 {
		t.Fatal("nenhuma rota lida do openapi.yaml")
	}
	return rotas
}

func rotasParidade(t *testing.T) map[string]bool {
	t.Helper()
	conteudo, err := os.ReadFile(filepath.Join("..", "..", "docs", "paridade.md"))
	if err != nil {
		t.Fatalf("ler docs/paridade.md: %v", err)
	}
	rotas := map[string]bool{}
	for _, linha := range strings.Split(string(conteudo), "\n") {
		if !strings.HasPrefix(linha, "|") {
			continue
		}
		colunas := strings.Split(linha, "|")
		if len(colunas) < 8 {
			continue
		}
		rota := strings.TrimSpace(colunas[3])
		if rota == "" || rota == "Rota / operação" || strings.HasPrefix(rota, "---") {
			continue
		}
		if !strings.Contains(rota, " ") || strings.HasPrefix(rota, "/") {
			continue
		}
		rotas[rota] = true
	}
	return rotas
}

func TestParidadeOpenAPIExigeLinhaPorRota(t *testing.T) {
	openapi := rotasOpenAPI(t)
	paridade := rotasParidade(t)

	for rota := range openapi {
		if !paridade[rota] {
			t.Errorf("rota do openapi.yaml sem linha em docs/paridade.md: %s", rota)
		}
	}
	for rota := range paridade {
		if !openapi[rota] {
			t.Errorf("linha em docs/paridade.md sem rota no openapi.yaml: %s", rota)
		}
	}

	registradas := map[string]bool{}
	for _, r := range rotas() {
		registradas[r.Metodo+" "+r.Caminho] = true
	}
	for rota := range registradas {
		if !openapi[rota] {
			t.Errorf("rota registrada sem entrada no openapi.yaml: %s", rota)
		}
	}
	for rota := range openapi {
		if !registradas[rota] {
			t.Errorf("rota do openapi.yaml não registrada em internal/api: %s", rota)
		}
	}
}

func TestSimplesNacionalViaAPI(t *testing.T) {
	cat, err := catalogo.AbrirComOpcoes(context.Background(), catalogo.Opcoes{DirCache: t.TempDir()})
	if err != nil {
		t.Fatalf("abrir catálogo: %v", err)
	}
	defer cat.Close()

	e := echoTeste(Opcoes{Servico: "rtc-simples", Simples: simples.NovoServico(cat)})
	corpo := `{"id":"api1","versao":"2","data":"2027-03-15","tpDoc":"55","CRT":"1","itens":[{"numero":1,"cAtivSN":"01","cClassTrib":"000001","baseCalculo":"1000.00","valorImpostoSeletivo":"0.00","pIBSSN":"0.0129","pCBSSN":"1.1612"}]}`
	rec := requisitar(e, http.MethodPost, "/api/calculadora/observabilidade/simples-nacional", corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"totalTributos":"11.74"`) {
		t.Fatalf("resposta inesperada: %s", rec.Body.String())
	}

	rec = requisitar(e, http.MethodPost, "/api/calculadora/observabilidade/simples-nacional", "{")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("json inválido status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resposta middleware.ErroResposta
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil || resposta.Codigo != "HTTP-400" {
		t.Fatalf("erro de corpo inválido inesperado: %+v err=%v", resposta, err)
	}

	rec = requisitar(e, http.MethodPost, "/api/calculadora/observabilidade/simples-nacional", `{"id":"api1","versao":"2","data":"2027-03-15","tpDoc":"55","CRT":"1","itens":[{"numero":1,"cAtivSN":"01","cClassTrib":"000001","baseCalculo":"10.00","valorImpostoSeletivo":"0.00"}]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("item inválido deveria ser resposta de negócio: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"INCONSISTENCIA_ENTRADA"`) {
		t.Fatalf("estado inesperado: %s", rec.Body.String())
	}

	rec = requisitar(e, http.MethodPost, "/api/calculadora/observabilidade/simples-nacional/nao-assistido", `{"id":"n","versao":"3","data":"2027-03-15","tpDoc":"55","CRT":"1","itens":[{"numero":1,"cClassTrib":"000001","baseCalculo":"10.00","valorImpostoSeletivo":"0.00"}]}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("erro global status=%d body=%s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil || resposta.Codigo != "SIMPLES-039" {
		t.Fatalf("erro global inesperado: %+v err=%v", resposta, err)
	}
}
