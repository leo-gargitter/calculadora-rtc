package api

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/leo-gargitter/calculadora-rtc/internal/api/erros"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/config"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/middleware"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/servidor"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/versao"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

type regimeFake struct {
	chamadas  []regime.Requisicao
	resultado regime.Resultado
	err       error
}

func (f *regimeFake) Calcular(_ context.Context, req regime.Requisicao) (regime.Resultado, error) {
	f.chamadas = append(f.chamadas, req)
	return f.resultado, f.err
}

func novoServidorTeste(t *testing.T, opcoes Opcoes) (*servidor.Servidor, *bytes.Buffer) {
	t.Helper()
	var saida bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&saida, &slog.HandlerOptions{Level: slog.LevelDebug}))
	cfg := config.Config{
		Servico:         "rtc-teste",
		Ambiente:        "teste",
		LogLevel:        slog.LevelDebug,
		Endereco:        "127.0.0.1:0",
		BodyLimitBytes:  1 << 20,
		RequestTimeout:  5 * time.Second,
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    5 * time.Second,
		IdleTimeout:     5 * time.Second,
		ShutdownTimeout: time.Second,
	}
	s, err := servidor.Novo(servidor.Dependencias{Config: cfg, Logger: logger})
	if err != nil {
		t.Fatalf("servidor.Novo: %v", err)
	}
	Novo(opcoes).Registrar(s.Echo())
	return s, &saida
}

func requisitar(s *servidor.Servidor, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestRotasTodasRegistradas(t *testing.T) {
	e := echo.New()
	Novo(Opcoes{Rotas: RotasTodas()}).Registrar(e)

	esperadas := make(map[string]bool)
	for _, rota := range RotasTodas() {
		esperadas[rota.Metodo+" /api"+caminhoEcho(rota.Caminho)] = true
	}
	registradas := make(map[string]bool)
	for _, rota := range e.Routes() {
		chave := rota.Method + " " + rota.Path
		if registradas[chave] {
			t.Fatalf("rota duplicada: %s", chave)
		}
		registradas[chave] = true
	}
	if len(esperadas) != len(registradas) {
		t.Fatalf("rotas esperadas=%d registradas=%d", len(esperadas), len(registradas))
	}
	for chave := range esperadas {
		if !registradas[chave] {
			t.Fatalf("rota não registrada: %s", chave)
		}
	}
}

func TestCabecalhosEVersao(t *testing.T) {
	versao.Version = "1.2.3"
	versao.Commit = "deadbeef"
	versao.DataBuild = "2026-12-16T12:00:00Z"
	versao.CatalogoVersao = "2026.1"
	t.Cleanup(func() {
		versao.Version = "dev"
		versao.Commit = "unknown"
		versao.DataBuild = "unknown"
		versao.CatalogoVersao = "nao-embutido"
	})

	s, _ := novoServidorTeste(t, Opcoes{Rotas: RotasTodas()})

	rec := requisitar(s, http.MethodGet, "/api/versao", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get(middleware.HeaderServiceVersion) != "1.2.3" || rec.Header().Get(middleware.HeaderCatalogoVersao) != "2026.1" {
		t.Fatalf("headers de versão ausentes: %v", rec.Header())
	}
	var v VersaoOutput
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if v.VersaoApp != "1.2.3" || v.VersaoDb != "2026.1" || v.Ambiente != "Online" {
		t.Fatalf("versão inesperada: %+v", v)
	}

	rec = requisitar(s, http.MethodGet, "/api/versao/status", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var offline VersaoOfflineOutput
	if err := json.Unmarshal(rec.Body.Bytes(), &offline); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if !offline.AplicacaoAtualizada || offline.VersaoAplicacaoLocal != "1.2.3" || offline.VersaoDBLocal != "2026.1" {
		t.Fatalf("status offline inesperado: %+v", offline)
	}
}

func TestCatalogoErrosHTTP(t *testing.T) {
	versao.Version = "1.2.3"
	versao.CatalogoVersao = "2026.1"
	t.Cleanup(func() {
		versao.Version = "dev"
		versao.CatalogoVersao = "nao-embutido"
	})

	s, _ := novoServidorTeste(t, Opcoes{Rotas: RotasTodas()})

	casos := []struct {
		caminho string
		codigo  string
	}{
		{"/api/calculadora/observabilidade/erros?codigo=REG-011", "REG-011"},
		{"/api/calculadora/observabilidade/simples-nacional/erros?codigo=SIMPLES-011", "SIMPLES-011"},
		{"/api/calculadora/observabilidade/simples-nacional/erros?codigo=VSN-011", "SIMPLES-011"},
	}
	for _, caso := range casos {
		rec := requisitar(s, http.MethodGet, caso.caminho, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d body=%s", caso.caminho, rec.Code, rec.Body.String())
		}
		if rec.Header().Get(middleware.HeaderCatalogoVersao) != "2026.1" || rec.Header().Get(middleware.HeaderServiceVersion) != "1.2.3" {
			t.Fatalf("%s sem headers de versão", caso.caminho)
		}
		var descricao erros.Descricao
		if err := json.Unmarshal(rec.Body.Bytes(), &descricao); err != nil {
			t.Fatalf("%s json inválido: %v", caso.caminho, err)
		}
		if descricao.Codigo != caso.codigo || descricao.Titulo == "" || descricao.Descricao == "" {
			t.Fatalf("%s descrição inesperada: %+v", caso.caminho, descricao)
		}
	}

	rec := requisitar(s, http.MethodGet, "/api/calculadora/observabilidade/erros?codigo=SIMPLES-011", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("código de outro regime deveria dar 404: %d %s", rec.Code, rec.Body.String())
	}
	rec = requisitar(s, http.MethodGet, "/api/calculadora/observabilidade/erros", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("codigo ausente deveria dar 400: %d %s", rec.Code, rec.Body.String())
	}
	var resposta middleware.ErroResposta
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatalf("json de erro inválido: %v", err)
	}
	if resposta.Codigo != "HTTP-400" {
		t.Fatalf("codigo=%q", resposta.Codigo)
	}
}

func TestHandlerDelegaAoRegimeSemRegraDeNegocio(t *testing.T) {
	fake := &regimeFake{resultado: regime.Resultado{
		Status:      http.StatusOK,
		ContentType: "application/json",
		Corpo:       []byte(`{"ok":true}`),
		Cabecalhos:  map[string]string{"X-Teste": "1"},
	}}
	s, saida := novoServidorTeste(t, Opcoes{Rotas: RotasRegular(), RegimeRegular: fake})

	corpo := `{"id":"abc","cpf":"12345678909"}`
	rec := requisitar(s, http.MethodPost, "/api/calculadora/regime-geral?versao=1", corpo)
	if rec.Code != http.StatusOK || rec.Body.String() != `{"ok":true}` {
		t.Fatalf("resposta inesperada: %d %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Teste") != "1" {
		t.Fatal("cabeçalho do resultado não propagado")
	}
	if len(fake.chamadas) != 1 {
		t.Fatalf("chamadas=%d", len(fake.chamadas))
	}
	req := fake.chamadas[0]
	if req.Operacao != "calcularTributos" || req.Caminho != "/calculadora/regime-geral" {
		t.Fatalf("requisição inesperada: %+v", req)
	}
	if req.Parametros.Get("versao") != "1" {
		t.Fatalf("parâmetro não repassado: %v", req.Parametros)
	}
	if string(req.Corpo) != corpo {
		t.Fatalf("corpo=%q", string(req.Corpo))
	}
	if strings.Contains(saida.String(), "12345678909") {
		t.Fatalf("log contém PII: %s", saida.String())
	}
}

func TestErroEstruturadoDoRegime(t *testing.T) {
	fake := &regimeFake{err: erros.Novo("REG-029", "classificação sem vínculo", "campo cClassTrib")}
	s, saida := novoServidorTeste(t, Opcoes{Rotas: RotasRegular(), RegimeRegular: fake})

	rec := requisitar(s, http.MethodPost, "/api/calculadora/regime-geral", `{"cpf":"12345678909"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get(middleware.HeaderServiceVersion) == "" || rec.Header().Get(middleware.HeaderCatalogoVersao) == "" {
		t.Fatal("headers ausentes no erro")
	}
	var resposta middleware.ErroResposta
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if resposta.Codigo != "REG-029" || resposta.Mensagem != "classificação sem vínculo" || len(resposta.Detalhes) != 1 {
		t.Fatalf("erro inesperado: %+v", resposta)
	}
	if !strings.Contains(saida.String(), `"codigo":"REG-029"`) {
		t.Fatalf("log deveria registrar o código estável: %s", saida.String())
	}
	if strings.Contains(saida.String(), "12345678909") {
		t.Fatalf("log contém PII: %s", saida.String())
	}
}

func TestRegimeSimplesSelecionadoERotaNaoImplementada(t *testing.T) {
	regular := &regimeFake{resultado: regime.Resultado{Corpo: []byte(`{"regime":"regular"}`)}}
	simples := &regimeFake{resultado: regime.Resultado{Corpo: []byte(`{"regime":"simples"}`)}}
	s, _ := novoServidorTeste(t, Opcoes{Rotas: RotasTodas(), RegimeRegular: regular, RegimeSimples: simples})

	rec := requisitar(s, http.MethodPost, "/api/calculadora/observabilidade/simples-nacional", `{}`)
	if rec.Code != http.StatusOK || rec.Body.String() != `{"regime":"simples"}` || len(simples.chamadas) != 1 || len(regular.chamadas) != 0 {
		t.Fatalf("regime simples não selecionado: %d %s", rec.Code, rec.Body.String())
	}

	rec = requisitar(s, http.MethodGet, "/api/calculadora/dados-abertos/ufs", "")
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("rota pendente deveria dar 501: %d %s", rec.Code, rec.Body.String())
	}
	var resposta middleware.ErroResposta
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if resposta.Codigo != "HTTP-501" {
		t.Fatalf("codigo=%q", resposta.Codigo)
	}
}
