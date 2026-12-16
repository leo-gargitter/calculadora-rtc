package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	logpkg "github.com/leo-gargitter/calculadora-rtc/internal/plataforma/log"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/metricas"
)

func TestRequestIDPropagaEGera(t *testing.T) {
	e := echo.New()
	e.Use(RequestID())
	e.GET("/id", func(c echo.Context) error { return c.String(http.StatusOK, IDRequisicao(c)) })

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/id", nil)
	req.Header.Set(HeaderRequestID, "abc-123")
	e.ServeHTTP(rec, req)
	if rec.Body.String() != "abc-123" {
		t.Fatalf("body=%q", rec.Body.String())
	}
	if rec.Header().Get(HeaderRequestID) != "abc-123" {
		t.Fatalf("header=%q", rec.Header().Get(HeaderRequestID))
	}

	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/id", nil))
	gerado := rec.Header().Get(HeaderRequestID)
	if len(gerado) != 32 || rec.Body.String() != gerado {
		t.Fatalf("id gerado inválido: header=%q body=%q", gerado, rec.Body.String())
	}

	longo := strings.Repeat("a", 200)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/id", nil)
	req.Header.Set(HeaderRequestID, longo)
	e.ServeHTTP(rec, req)
	if rec.Header().Get(HeaderRequestID) == longo {
		t.Fatal("id longo deveria ser substituído")
	}
}

func TestLogUmaLinhaSemPII(t *testing.T) {
	var saida bytes.Buffer
	logger := logpkg.Novo(logpkg.Campos{Servico: "rtc", Version: "dev", CatalogoVersao: "x"}, slog.LevelInfo, &saida)

	e := echo.New()
	e.Use(RequestID(), Log(logger))
	e.POST("/eco", func(c echo.Context) error {
		corpo, _ := io.ReadAll(c.Request().Body)
		return c.String(http.StatusCreated, string(corpo))
	})

	doc := "12345678909"
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/eco?cpf="+doc, strings.NewReader(doc))
	req.Header.Set(HeaderRequestID, "req-1")
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d", rec.Code)
	}
	linhas := strings.Split(strings.TrimSpace(saida.String()), "\n")
	if len(linhas) != 1 {
		t.Fatalf("esperava 1 linha, veio %d: %q", len(linhas), saida.String())
	}
	if strings.Contains(saida.String(), doc) {
		t.Fatalf("log contém PII: %q", saida.String())
	}
	var linha map[string]any
	if err := json.Unmarshal([]byte(linhas[0]), &linha); err != nil {
		t.Fatalf("log inválido: %v", err)
	}
	if linha["method"] != "POST" || linha["route"] != "/eco" || linha["status"].(float64) != 201 {
		t.Fatalf("campos inesperados: %v", linha)
	}
	if linha["request_id"] != "req-1" {
		t.Fatalf("request_id inesperado: %v", linha)
	}
}

func TestRecuperarRespondeJSONSemExporPanic(t *testing.T) {
	var saida bytes.Buffer
	logger := logpkg.Novo(logpkg.Campos{Servico: "rtc"}, slog.LevelInfo, &saida)

	e := echo.New()
	e.Use(RequestID(), Recuperar(logger))
	e.GET("/boom", func(echo.Context) error { panic("CPF 12345678909") })

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d", rec.Code)
	}
	var resposta ErroResposta
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if resposta.Codigo != "HTTP-500" {
		t.Fatalf("codigo=%q", resposta.Codigo)
	}
	if strings.Contains(saida.String(), "12345678909") {
		t.Fatalf("log expôs panic: %q", saida.String())
	}
	if !strings.Contains(saida.String(), "panic_recuperado") {
		t.Fatalf("panic não registrado: %q", saida.String())
	}
}

func TestBodyLimit(t *testing.T) {
	e := echo.New()
	e.HTTPErrorHandler = func(err error, c echo.Context) {
		if httpErr, ok := err.(*echo.HTTPError); ok {
			_ = c.JSON(httpErr.Code, ErroResposta{Codigo: "HTTP-413", Mensagem: "limite"})
			return
		}
		_ = c.JSON(http.StatusInternalServerError, ErroResposta{Codigo: "HTTP-500", Mensagem: "erro"})
	}
	e.Use(BodyLimit(10))
	e.POST("/dados", func(c echo.Context) error {
		if _, err := io.ReadAll(c.Request().Body); err != nil {
			return err
		}
		return c.String(http.StatusOK, "ok")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/dados", strings.NewReader(strings.Repeat("a", 11)))
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("content-length excedido: status=%d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/dados", strings.NewReader(strings.Repeat("a", 11)))
	req.ContentLength = -1
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("leitura excedida: status=%d body=%q", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/dados", strings.NewReader("1234567890")))
	if rec.Code != http.StatusOK {
		t.Fatalf("corpo no limite: status=%d", rec.Code)
	}
}

func TestTimeout(t *testing.T) {
	e := echo.New()
	e.HTTPErrorHandler = func(err error, c echo.Context) {
		if httpErr, ok := err.(*echo.HTTPError); ok {
			_ = c.JSON(httpErr.Code, ErroResposta{Codigo: "HTTP-503", Mensagem: "timeout"})
			return
		}
		_ = c.JSON(http.StatusInternalServerError, ErroResposta{Codigo: "HTTP-500", Mensagem: "erro"})
	}
	e.Use(Timeout(20 * time.Millisecond))
	e.GET("/lento", func(c echo.Context) error {
		select {
		case <-c.Request().Context().Done():
			return c.Request().Context().Err()
		case <-time.After(time.Second):
			return c.String(http.StatusOK, "tarde demais")
		}
	})

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lento", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}

	rapido := echo.New()
	rapido.Use(Timeout(50 * time.Millisecond))
	rapido.GET("/rapido", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
	rec = httptest.NewRecorder()
	rapido.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/rapido", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestMetricasNormalizaRota(t *testing.T) {
	m := metricas.Novas()
	e := echo.New()
	e.Use(Metricas(m))
	e.GET("/coisas/:id", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/coisas/12345678909", nil))
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/rota-inexistente", nil))

	rec = httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	saida := rec.Body.String()
	if !strings.Contains(saida, `route="/coisas/:id"`) {
		t.Fatalf("rota normalizada ausente: %s", saida)
	}
	if !strings.Contains(saida, `route="nao_encontrado"`) {
		t.Fatalf("rota 404 ausente: %s", saida)
	}
	if strings.Contains(saida, "12345678909") || strings.Contains(saida, "rota-inexistente") {
		t.Fatalf("métrica vazou caminho cru: %s", saida)
	}
}

func TestCabecalhosDeVersao(t *testing.T) {
	e := echo.New()
	e.Use(Cabecalhos("1.2.3", "2026.1"))
	e.GET("/x", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rec.Header().Get(HeaderServiceVersion) != "1.2.3" {
		t.Fatalf("service version=%q", rec.Header().Get(HeaderServiceVersion))
	}
	if rec.Header().Get(HeaderCatalogoVersao) != "2026.1" {
		t.Fatalf("catalogo versao=%q", rec.Header().Get(HeaderCatalogoVersao))
	}
}

type erroComStatus struct{ status int }

func (e erroComStatus) Error() string   { return "REG-029: erro de negocio" }
func (e erroComStatus) StatusHTTP() int { return e.status }

func TestMiddlewaresReconhecemErroEstruturado(t *testing.T) {
	var saida bytes.Buffer
	logger := logpkg.Novo(logpkg.Campos{Servico: "rtc"}, slog.LevelInfo, &saida)
	gravador := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(gravador))
	m := metricas.Novas()

	e := echo.New()
	e.Use(RequestID(), Tracing(tp, "rtc"), Log(logger), Metricas(m))
	e.POST("/erro", func(echo.Context) error { return erroComStatus{status: http.StatusUnprocessableEntity} })

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/erro", nil))

	linhas := strings.Split(strings.TrimSpace(saida.String()), "\n")
	if len(linhas) != 1 {
		t.Fatalf("esperava 1 linha de log, veio %d: %q", len(linhas), saida.String())
	}
	var linha map[string]any
	if err := json.Unmarshal([]byte(linhas[0]), &linha); err != nil {
		t.Fatalf("log inválido: %v", err)
	}
	if linha["status"] != float64(http.StatusUnprocessableEntity) {
		t.Fatalf("log status=%v, esperava 422", linha["status"])
	}

	rec = httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(rec.Body.String(), `http_requests_total{method="POST",route="/erro",status="422"} 1`) {
		t.Fatalf("métrica de status 422 ausente: %s", rec.Body.String())
	}

	spans := gravador.Ended()
	if len(spans) != 1 {
		t.Fatalf("esperava 1 span, veio %d", len(spans))
	}
	statusSpan := int64(0)
	for _, attr := range spans[0].Attributes() {
		if string(attr.Key) == "http.response.status_code" {
			statusSpan = attr.Value.AsInt64()
		}
	}
	if statusSpan != http.StatusUnprocessableEntity {
		t.Fatalf("span status=%d, esperava 422", statusSpan)
	}
}
