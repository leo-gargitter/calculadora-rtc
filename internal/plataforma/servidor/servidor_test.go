package servidor

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/config"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/metricas"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/middleware"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/versao"
)

type prontidaoFunc func(context.Context) ResultadoProntidao

func (f prontidaoFunc) Verificar(ctx context.Context) ResultadoProntidao {
	return f(ctx)
}

func configTeste() config.Config {
	return config.Config{
		Servico:         "rtc-teste",
		Ambiente:        "teste",
		LogLevel:        slog.LevelInfo,
		Endereco:        "127.0.0.1:0",
		BodyLimitBytes:  64,
		RequestTimeout:  2 * time.Second,
		ReadTimeout:     2 * time.Second,
		WriteTimeout:    2 * time.Second,
		IdleTimeout:     2 * time.Second,
		ShutdownTimeout: time.Second,
	}
}

func novoServidorTeste(t *testing.T, prontidao VerificadorProntidao, logger *slog.Logger) (*Servidor, *metricas.Metricas) {
	t.Helper()
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	}
	m := metricas.Novas()
	s, err := Novo(Dependencias{
		Config:    configTeste(),
		Logger:    logger,
		Metricas:  m,
		Prontidao: prontidao,
	})
	if err != nil {
		t.Fatalf("Novo: %v", err)
	}
	return s, m
}

func requisitar(s *Servidor, metodo, caminho, corpo string, headers map[string]string) *httptest.ResponseRecorder {
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	for chave, valor := range headers {
		req.Header.Set(chave, valor)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestRotasBasicasECabecalhos(t *testing.T) {
	versao.Version = "1.2.3"
	versao.Commit = "deadbeef"
	versao.CatalogoVersao = "2026.1"
	t.Cleanup(func() {
		versao.Version = "dev"
		versao.Commit = "unknown"
		versao.CatalogoVersao = "nao-embutido"
	})

	s, _ := novoServidorTeste(t, nil, nil)

	rec := requisitar(s, http.MethodGet, "/health/live", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("live status=%d", rec.Code)
	}
	var vivo respostaVivo
	if err := json.Unmarshal(rec.Body.Bytes(), &vivo); err != nil || vivo.Status != "ok" {
		t.Fatalf("live json inválido: %q (%v)", rec.Body.String(), err)
	}
	if rec.Header().Get(middleware.HeaderServiceVersion) != "1.2.3" {
		t.Fatalf("X-Service-Version=%q", rec.Header().Get(middleware.HeaderServiceVersion))
	}
	if rec.Header().Get(middleware.HeaderCatalogoVersao) != "2026.1" {
		t.Fatalf("X-Catalogo-Versao=%q", rec.Header().Get(middleware.HeaderCatalogoVersao))
	}
	if rec.Header().Get(middleware.HeaderRequestID) == "" {
		t.Fatal("X-Request-ID ausente")
	}

	rec = requisitar(s, http.MethodGet, "/version", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("version status=%d", rec.Code)
	}
	var info versao.Info
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatalf("version json inválido: %v", err)
	}
	if info.Version != "1.2.3" || info.Commit != "deadbeef" || info.CatalogoVersao != "2026.1" || info.Go == "" || info.DataBuild == "" {
		t.Fatalf("version inesperado: %+v", info)
	}
}

func TestProntidaoPadraoEFalha(t *testing.T) {
	s, _ := novoServidorTeste(t, nil, nil)

	rec := requisitar(s, http.MethodGet, "/health/ready", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("ready status=%d", rec.Code)
	}
	var pronto respostaProntidao
	if err := json.Unmarshal(rec.Body.Bytes(), &pronto); err != nil {
		t.Fatalf("ready json inválido: %v", err)
	}
	if pronto.Status != "ok" || pronto.DB != "ok" || pronto.CatalogoVersao == "" {
		t.Fatalf("ready inesperado: %+v", pronto)
	}

	falhando := prontidaoFunc(func(context.Context) ResultadoProntidao {
		return ResultadoProntidao{Disponivel: false, DB: "indisponivel", CatalogoVersao: "2026.1"}
	})
	s2, m2 := novoServidorTeste(t, falhando, nil)
	rec = requisitar(s2, http.MethodGet, "/health/ready", "", nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("ready falho status=%d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &pronto); err != nil {
		t.Fatalf("ready falho json inválido: %v", err)
	}
	if pronto.Status != "indisponivel" || pronto.DB != "indisponivel" {
		t.Fatalf("ready falho inesperado: %+v", pronto)
	}

	rec = httptest.NewRecorder()
	m2.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(rec.Body.String(), "db_up 0") {
		t.Fatalf("db_up deveria ser 0: %s", rec.Body.String())
	}
}

func TestMetricsEContagemHTTP(t *testing.T) {
	s, _ := novoServidorTeste(t, nil, nil)
	requisitar(s, http.MethodGet, "/health/live", "", nil)

	rec := req(s, http.MethodGet, "/metrics")
	if rec.Code != http.StatusOK {
		t.Fatalf("metrics status=%d", rec.Code)
	}
	saida := rec.Body.String()
	for _, esperado := range []string{
		"http_requests_total",
		`route="/health/live"`,
		"build_info",
		`catalogo_versao="`,
	} {
		if !strings.Contains(saida, esperado) {
			t.Fatalf("métrica %q ausente em %s", esperado, saida)
		}
	}
}

func req(s *Servidor, metodo, caminho string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(metodo, caminho, nil))
	return rec
}

func TestErro404JSON(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	s, _ := novoServidorTeste(t, nil, logger)

	rec := requisitar(s, http.MethodGet, "/nao-existe", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d", rec.Code)
	}
	var erro middleware.ErroResposta
	if err := json.Unmarshal(rec.Body.Bytes(), &erro); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if erro.Codigo != "HTTP-404" || erro.Mensagem == "" {
		t.Fatalf("erro inesperado: %+v", erro)
	}
	if rec.Header().Get(middleware.HeaderServiceVersion) == "" {
		t.Fatal("headers deveriam estar presentes também em erro")
	}
}

type erroEstruturadoTeste struct{}

func (erroEstruturadoTeste) Error() string        { return "REG-029: classificacao sem vinculo" }
func (erroEstruturadoTeste) StatusHTTP() int      { return http.StatusUnprocessableEntity }
func (erroEstruturadoTeste) CodigoErro() string   { return "REG-029" }
func (erroEstruturadoTeste) MensagemErro() string { return "classificacao sem vinculo" }
func (erroEstruturadoTeste) DetalhesErro() []string {
	return []string{"#/itens/0/cClassTrib"}
}

func TestErroEstruturadoJSON(t *testing.T) {
	var saida bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&saida, nil))
	s, _ := novoServidorTeste(t, nil, logger)
	s.Echo().POST("/api/teste", func(echo.Context) error { return erroEstruturadoTeste{} })

	rec := requisitar(s, http.MethodPost, "/api/teste", "cpf 12345678909", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var erro middleware.ErroResposta
	if err := json.Unmarshal(rec.Body.Bytes(), &erro); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if erro.Codigo != "REG-029" || erro.Mensagem != "classificacao sem vinculo" || len(erro.Detalhes) != 1 {
		t.Fatalf("erro inesperado: %+v", erro)
	}
	if strings.Contains(saida.String(), "12345678909") {
		t.Fatalf("log contém PII: %s", saida.String())
	}
	if rec.Header().Get(middleware.HeaderServiceVersion) == "" {
		t.Fatal("headers deveriam estar presentes também em erro estruturado")
	}
}

func TestBodyLimitHTTPJSON(t *testing.T) {
	s, _ := novoServidorTeste(t, nil, nil)
	s.Echo().POST("/eco", func(c echo.Context) error {
		if _, err := io.ReadAll(c.Request().Body); err != nil {
			return err
		}
		return c.String(http.StatusOK, "ok")
	})

	grande := strings.Repeat("x", 100)
	rec := requisitar(s, http.MethodPost, "/eco", grande, nil)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
	var erro middleware.ErroResposta
	if err := json.Unmarshal(rec.Body.Bytes(), &erro); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if erro.Codigo != "HTTP-413" {
		t.Fatalf("codigo=%q", erro.Codigo)
	}

	rec = requisitar(s, http.MethodPost, "/eco", "pequeno", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("corpo permitido status=%d", rec.Code)
	}
}

func TestNovoValidaDependencias(t *testing.T) {
	if _, err := Novo(Dependencias{}); err == nil {
		t.Fatal("esperava erro sem logger")
	}
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	if _, err := Novo(Dependencias{Logger: logger}); err == nil {
		t.Fatal("esperava erro sem serviço")
	}
}

func TestIniciarEncerraComContextoECancelado(t *testing.T) {
	s, _ := novoServidorTeste(t, nil, nil)
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	if err := s.Iniciar(ctx); err != nil {
		t.Fatalf("Iniciar: %v", err)
	}

	cfg := configTeste()
	cfg.Endereco = "256.256.256.256:99999"
	ruim, err := Novo(Dependencias{Config: cfg, Logger: slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))})
	if err != nil {
		t.Fatalf("Novo: %v", err)
	}
	if err := ruim.Iniciar(context.Background()); err == nil {
		t.Fatal("esperava erro de endereço inválido")
	}
}
