package api

import (
	"net/http"
	"testing"
	"time"
)

func TestSLOCoberturaPorEndpoint(t *testing.T) {
	metas := MetasSLO()
	operacoes := map[string]struct{}{}
	for _, r := range rotas() {
		if _, duplicada := operacoes[r.Operacao]; duplicada {
			t.Fatalf("operação duplicada nas rotas: %s", r.Operacao)
		}
		operacoes[r.Operacao] = struct{}{}
		meta, ok := metas[r.Operacao]
		if !ok {
			t.Errorf("endpoint sem SLO: %s %s (%s)", r.Metodo, r.Caminho, r.Operacao)
			continue
		}
		if meta.Metodo != r.Metodo || meta.Caminho != r.Caminho {
			t.Errorf("SLO de %s aponta para %s %s, esperado %s %s", r.Operacao, meta.Metodo, meta.Caminho, r.Metodo, r.Caminho)
		}
		if meta.P95 <= 0 || meta.P95 > time.Second {
			t.Errorf("SLO de %s fora do intervalo aceitável: %s", r.Operacao, meta.P95)
		}
	}
	plataforma := []struct {
		operacao, metodo, caminho string
	}{
		{"healthLive", http.MethodGet, "/health/live"},
		{"healthReady", http.MethodGet, "/health/ready"},
		{"version", http.MethodGet, "/version"},
		{"metrics", http.MethodGet, "/metrics"},
	}
	for _, esperado := range plataforma {
		meta, ok := metas[esperado.operacao]
		if !ok {
			t.Errorf("endpoint de plataforma sem SLO: %s", esperado.operacao)
			continue
		}
		if meta.Metodo != esperado.metodo || meta.Caminho != esperado.caminho {
			t.Errorf("SLO de %s aponta para %s %s", esperado.operacao, meta.Metodo, meta.Caminho)
		}
		if meta.P95 <= 0 || meta.P95 > time.Second {
			t.Errorf("SLO de %s fora do intervalo aceitável: %s", esperado.operacao, meta.P95)
		}
	}
	if len(metas) != len(rotas())+len(plataforma) {
		t.Fatalf("catálogo de SLO tem %d entradas, esperado %d", len(metas), len(rotas())+len(plataforma))
	}
}

func TestSLOCategoriasPorTipoDeOperacao(t *testing.T) {
	metas := MetasSLO()
	if got := metas["gerarXml"].P95; got != SLOXML {
		t.Fatalf("gerarXml SLO=%s", got)
	}
	if got := metas["calcularRegimeGeral"].P95; got != SLOCalculo {
		t.Fatalf("calcularRegimeGeral SLO=%s", got)
	}
	if got := metas["consultarNcm"].P95; got != SLOLeitura {
		t.Fatalf("consultarNcm SLO=%s", got)
	}
	if got := metas["consultarVersao"].P95; got != SLOPadrao {
		t.Fatalf("consultarVersao SLO=%s", got)
	}
	if got := metas["healthLive"].P95; got != SLOSaude {
		t.Fatalf("healthLive SLO=%s", got)
	}
	if got := metas["metrics"].P95; got != SLOMetricas {
		t.Fatalf("metrics SLO=%s", got)
	}
}
