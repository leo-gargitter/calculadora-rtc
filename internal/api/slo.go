package api

import (
	"net/http"
	"strings"
	"time"
)

const (
	// SLOSaude é a meta de p95 para endpoints de saúde e versão.
	SLOSaude = 25 * time.Millisecond
	// SLOMetricas é a meta de p95 para a exposição Prometheus.
	SLOMetricas = 50 * time.Millisecond
	// SLOLeitura é a meta de p95 para consultas e listagens do catálogo.
	SLOLeitura = 100 * time.Millisecond
	// SLOPadrao é a meta de p95 para operações intermediárias do contrato.
	SLOPadrao = 150 * time.Millisecond
	// SLOCalculo é a meta de p95 para cálculos completos de regime/base.
	SLOCalculo = 250 * time.Millisecond
	// SLOXML é a meta de p95 para geração e validação de XML fiscal.
	SLOXML = 500 * time.Millisecond
)

// MetaSLO descreve o alvo de latência p95 de um endpoint/operação.
type MetaSLO struct {
	Operacao string
	Metodo   string
	Caminho  string
	P95      time.Duration
}

// MetasSLO devolve o catálogo de SLO por endpoint: todas as rotas publicadas
// pela API mais os endpoints de plataforma (saúde, versão e métricas).
func MetasSLO() map[string]MetaSLO {
	metas := make(map[string]MetaSLO, len(rotas())+4)
	for _, r := range rotas() {
		metas[r.Operacao] = MetaSLO{
			Operacao: r.Operacao,
			Metodo:   r.Metodo,
			Caminho:  r.Caminho,
			P95:      p95DaRota(r),
		}
	}
	plataforma := []MetaSLO{
		{Operacao: "healthLive", Metodo: http.MethodGet, Caminho: "/health/live", P95: SLOSaude},
		{Operacao: "healthReady", Metodo: http.MethodGet, Caminho: "/health/ready", P95: SLOSaude},
		{Operacao: "version", Metodo: http.MethodGet, Caminho: "/version", P95: SLOSaude},
		{Operacao: "metrics", Metodo: http.MethodGet, Caminho: "/metrics", P95: SLOMetricas},
	}
	for _, meta := range plataforma {
		metas[meta.Operacao] = meta
	}
	return metas
}

func p95DaRota(r rota) time.Duration {
	switch {
	case strings.Contains(r.Operacao, "Xml"):
		return SLOXML
	case r.Operacao == "calcularRegimeGeral",
		r.Operacao == "calcularObservabilidadeRegimeGeral",
		r.Operacao == "calcularObservabilidadeSimplesNacional",
		r.Operacao == "calcularObservabilidadeSimplesNacionalNaoAssistido",
		r.Operacao == "calcularBaseUnificada",
		r.Operacao == "calcularBaseUnificadaNfse",
		r.Operacao == "calcularIsMercadorias",
		r.Operacao == "calcularCbsIbsMercadorias",
		r.Operacao == "calcularBaseCalculoNfse",
		r.Operacao == "calcularPedagio":
		return SLOCalculo
	case strings.HasPrefix(r.Operacao, "consultar"),
		strings.HasPrefix(r.Operacao, "listar"),
		strings.HasPrefix(r.Operacao, "buscar"),
		strings.HasPrefix(r.Operacao, "validar"):
		if strings.Contains(r.Operacao, "Classificacoes") ||
			strings.Contains(r.Operacao, "Nbs") ||
			strings.Contains(r.Operacao, "Ncm") {
			return SLOLeitura
		}
		return SLOPadrao
	default:
		return SLOPadrao
	}
}
