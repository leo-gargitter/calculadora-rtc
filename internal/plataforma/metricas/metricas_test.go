package metricas

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func coletar(t *testing.T, m *Metricas) string {
	t.Helper()
	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	if rec.Code != 200 {
		t.Fatalf("status /metrics=%d", rec.Code)
	}
	return rec.Body.String()
}

func TestMetricasExpostas(t *testing.T) {
	m := Novas()
	m.ObservarHTTP("/health/live", "GET", 200, 10*time.Millisecond)
	m.RegistrarCalculo("regular", "calcular", "ok", 5*time.Millisecond)
	m.RegistrarConsultaCatalogo("ncm", time.Millisecond)
	m.RegistrarCache("hit")
	m.RegistrarDivergenciaGoJava("regular", "calcularRegimeGeral")
	m.DefinirBuildInfo("1.0.0", "abc", "2026.1")
	m.DefinirDBUp(true)

	saida := coletar(t, m)
	esperados := []string{
		`http_requests_total{method="GET",route="/health/live",status="200"} 1`,
		`http_request_duration_seconds_count{method="GET",route="/health/live"} 1`,
		`calc_requests_total{operacao="calcular",regime="regular",resultado="ok"} 1`,
		`calc_duration_seconds_count{operacao="calcular",regime="regular"} 1`,
		`catalogo_consultas_total{tipo="ncm"} 1`,
		`catalogo_consulta_duration_seconds_count{tipo="ncm"} 1`,
		`cache_ops_total{resultado="hit"} 1`,
		`divergencia_go_java_total{operacao="calcularRegimeGeral",regime="regular"} 1`,
		`build_info{catalogo_versao="2026.1",commit="abc",version="1.0.0"} 1`,
		`db_up 1`,
	}
	for _, esperado := range esperados {
		if !strings.Contains(saida, esperado) {
			t.Errorf("métrica ausente: %q", esperado)
		}
	}

	m.DefinirDBUp(false)
	if !strings.Contains(coletar(t, m), "db_up 0") {
		t.Error("db_up deveria refletir indisponibilidade")
	}
}

func TestRegistrosIsolados(t *testing.T) {
	a := Novas()
	b := Novas()
	a.DefinirDBUp(true)

	if !strings.Contains(coletar(t, a), "db_up 1") {
		t.Fatal("registro A deveria conter db_up 1")
	}
	if strings.Contains(coletar(t, b), "db_up 1") {
		t.Fatal("registro B não deveria ser afetado pelo A")
	}
}
