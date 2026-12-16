package sombra

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/metricas"
)

func servidorResposta(t *testing.T, status int, corpo string, chamadas *atomic.Int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if chamadas != nil {
			chamadas.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(corpo))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func coletarMetricas(t *testing.T, m *metricas.Metricas) string {
	t.Helper()
	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	return rec.Body.String()
}

func TestSombraSemDivergenciaEmDecimal(t *testing.T) {
	primario := servidorResposta(t, 200, `{"valor":"1.0"}`, nil)
	secundario := servidorResposta(t, 200, `{"valor":"1.00"}`, nil)
	m := metricas.Novas()
	exec := Novo(Config{Habilitada: true, URLPrimaria: primario.URL, URLSecundaria: secundario.URL, Metricas: m})

	resp, err := exec.Executar(context.Background(), Requisicao{
		Caminho: "/api/calculadora/regime-geral", Corpo: []byte(`{"id":"1"}`), Regime: "regular", Operacao: "calcularRegimeGeral",
	})
	if err != nil {
		t.Fatalf("executar: %v", err)
	}
	if string(resp.Corpo) != `{"valor":"1.0"}` {
		t.Fatalf("resposta primária inesperada: %s", resp.Corpo)
	}
	if saida := coletarMetricas(t, m); strings.Contains(saida, "divergencia_go_java_total{") {
		t.Fatalf("não deveria registrar divergência: %s", saida)
	}
}

func TestSombraDivergenciaIncrementaMetricaSemPayloadNoLog(t *testing.T) {
	primario := servidorResposta(t, 200, `{"valor":"1.00","doc":"12345678909"}`, nil)
	secundario := servidorResposta(t, 200, `{"valor":"2.00"}`, nil)
	m := metricas.Novas()
	var logBuf strings.Builder
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	exec := Novo(Config{Habilitada: true, URLPrimaria: primario.URL, URLSecundaria: secundario.URL, Metricas: m, Logger: logger})

	resp, err := exec.Executar(context.Background(), Requisicao{
		Caminho: "/api/calculadora/regime-geral", Corpo: []byte(`{"id":"1"}`), Regime: "regular", Operacao: "calcularRegimeGeral",
	})
	if err != nil {
		t.Fatalf("executar: %v", err)
	}
	if !strings.Contains(string(resp.Corpo), "12345678909") {
		t.Fatalf("lado primário deve ser preservado: %s", resp.Corpo)
	}
	saida := coletarMetricas(t, m)
	esperado := `divergencia_go_java_total{operacao="calcularRegimeGeral",regime="regular"} 1`
	if !strings.Contains(saida, esperado) {
		t.Fatalf("métrica ausente %q em:\n%s", esperado, saida)
	}
	if strings.Contains(logBuf.String(), "12345678909") {
		t.Fatalf("log expôs payload: %s", logBuf.String())
	}
	if !strings.Contains(logBuf.String(), "divergencia_go_java") {
		t.Fatalf("log divergência ausente: %s", logBuf.String())
	}
}

func TestSombraDesabilitadaSoChamaPrimario(t *testing.T) {
	primario := servidorResposta(t, 200, `{"ok":true}`, nil)
	var chamadasSecundarias atomic.Int32
	secundario := servidorResposta(t, 500, `{}`, &chamadasSecundarias)
	exec := Novo(Config{Habilitada: false, URLPrimaria: primario.URL, URLSecundaria: secundario.URL})

	resp, err := exec.Executar(context.Background(), Requisicao{Caminho: "/api/versao", Metodo: "GET"})
	if err != nil || resp.Status != 200 {
		t.Fatalf("resposta inesperada: %+v err=%v", resp, err)
	}
	if chamadasSecundarias.Load() != 0 {
		t.Fatalf("secundário chamado com sombra desligada: %d", chamadasSecundarias.Load())
	}
}

func TestSombraErroJavaMantemRespostaGoERegistraDivergencia(t *testing.T) {
	primario := servidorResposta(t, 200, `{"ok":true}`, nil)
	secundario := servidorResposta(t, 500, `{}`, nil)
	m := metricas.Novas()
	exec := Novo(Config{Habilitada: true, URLPrimaria: primario.URL, URLSecundaria: secundario.URL, Metricas: m})

	resp, err := exec.Executar(context.Background(), Requisicao{Caminho: "/api/versao", Metodo: "GET", Regime: "regular", Operacao: "versao"})
	if err != nil || resp.Status != 200 || string(resp.Corpo) != `{"ok":true}` {
		t.Fatalf("resposta inesperada: %+v err=%v", resp, err)
	}
	if !strings.Contains(coletarMetricas(t, m), `divergencia_go_java_total{operacao="versao",regime="regular"} 1`) {
		t.Fatal("divergência de status não registrada")
	}
}

func TestHabilitadaDoAmbiente(t *testing.T) {
	verdadeiros := []string{"1", "true", "TRUE", "on", "sim", "yes"}
	for _, v := range verdadeiros {
		if !HabilitadaDoAmbiente(func(string) string { return v }) {
			t.Errorf("%q deveria habilitar", v)
		}
	}
	for _, v := range []string{"", "0", "false", "off", "nao"} {
		if HabilitadaDoAmbiente(func(string) string { return v }) {
			t.Errorf("%q não deveria habilitar", v)
		}
	}
}

func TestSombraExecutaEmParalelo(t *testing.T) {
	chegadas := make(chan struct{}, 2)
	liberar := make(chan struct{})
	servidor := func(corpo string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			chegadas <- struct{}{}
			select {
			case <-liberar:
			case <-time.After(2 * time.Second):
			}
			_, _ = w.Write([]byte(corpo))
		}))
	}
	primario := servidor(`{"valor":"1.00"}`)
	t.Cleanup(primario.Close)
	secundario := servidor(`{"valor":"1.00"}`)
	t.Cleanup(secundario.Close)

	exec := Novo(Config{Habilitada: true, URLPrimaria: primario.URL, URLSecundaria: secundario.URL})
	fim := make(chan error, 1)
	go func() {
		_, err := exec.Executar(context.Background(), Requisicao{Caminho: "/api/versao", Metodo: "GET"})
		fim <- err
	}()
	for i := 0; i < 2; i++ {
		select {
		case <-chegadas:
		case <-time.After(time.Second):
			close(liberar)
			t.Fatal("chamadas não ocorreram em paralelo")
		}
	}
	close(liberar)
	if err := <-fim; err != nil {
		t.Fatalf("executar: %v", err)
	}
}
