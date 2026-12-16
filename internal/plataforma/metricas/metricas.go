// Package metricas registra as métricas Prometheus da plataforma.
package metricas

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metricas agrupa o registro e os coletores Prometheus do serviço.
type Metricas struct {
	registro *prometheus.Registry

	httpRequisicoes    *prometheus.CounterVec
	httpDuracao        *prometheus.HistogramVec
	calcRequisicoes    *prometheus.CounterVec
	calcDuracao        *prometheus.HistogramVec
	catalogoConsultas  *prometheus.CounterVec
	catalogoDuracao    *prometheus.HistogramVec
	cacheOps           *prometheus.CounterVec
	divergenciasGoJava *prometheus.CounterVec
	buildInfo          *prometheus.GaugeVec
	dbUp               prometheus.Gauge
}

// Novas cria um registro isolado com todos os coletores da arquitetura.
func Novas() *Metricas {
	registro := prometheus.NewRegistry()
	m := &Metricas{
		registro: registro,
		httpRequisicoes: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total de requisições HTTP por rota, método e status.",
		}, []string{"route", "method", "status"}),
		httpDuracao: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duração das requisições HTTP em segundos.",
			Buckets: prometheus.DefBuckets,
		}, []string{"route", "method"}),
		calcRequisicoes: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "calc_requests_total",
			Help: "Total de cálculos por regime, operação e resultado.",
		}, []string{"regime", "operacao", "resultado"}),
		calcDuracao: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "calc_duration_seconds",
			Help:    "Duração dos cálculos em segundos.",
			Buckets: prometheus.DefBuckets,
		}, []string{"regime", "operacao"}),
		catalogoConsultas: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "catalogo_consultas_total",
			Help: "Total de consultas ao catálogo por tipo.",
		}, []string{"tipo"}),
		catalogoDuracao: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "catalogo_consulta_duration_seconds",
			Help:    "Duração das consultas ao catálogo em segundos.",
			Buckets: prometheus.DefBuckets,
		}, []string{"tipo"}),
		cacheOps: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "cache_ops_total",
			Help: "Operações de cache por resultado (hit/miss).",
		}, []string{"resultado"}),
		divergenciasGoJava: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "divergencia_go_java_total",
			Help: "Total de divergências observadas na execução em sombra Go x Java.",
		}, []string{"regime", "operacao"}),
		buildInfo: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "build_info",
			Help: "Informações de build do binário (valor fixo 1).",
		}, []string{"version", "commit", "catalogo_versao"}),
		dbUp: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "db_up",
			Help: "Indica se o banco de catálogo está disponível (1 sim, 0 não).",
		}),
	}

	registro.MustRegister(
		m.httpRequisicoes,
		m.httpDuracao,
		m.calcRequisicoes,
		m.calcDuracao,
		m.catalogoConsultas,
		m.catalogoDuracao,
		m.cacheOps,
		m.divergenciasGoJava,
		m.buildInfo,
		m.dbUp,
	)
	return m
}

// Handler devolve o handler HTTP de /metrics.
func (m *Metricas) Handler() http.Handler {
	return promhttp.HandlerFor(m.registro, promhttp.HandlerOpts{})
}

// ObservarHTTP registra uma requisição HTTP concluída.
func (m *Metricas) ObservarHTTP(rota, metodo string, status int, duracao time.Duration) {
	m.httpRequisicoes.WithLabelValues(rota, metodo, strconv.Itoa(status)).Inc()
	m.httpDuracao.WithLabelValues(rota, metodo).Observe(duracao.Seconds())
}

// RegistrarCalculo registra um cálculo executado por um regime.
func (m *Metricas) RegistrarCalculo(regime, operacao, resultado string, duracao time.Duration) {
	m.calcRequisicoes.WithLabelValues(regime, operacao, resultado).Inc()
	m.calcDuracao.WithLabelValues(regime, operacao).Observe(duracao.Seconds())
}

// RegistrarConsultaCatalogo registra uma consulta ao catálogo.
func (m *Metricas) RegistrarConsultaCatalogo(tipo string, duracao time.Duration) {
	m.catalogoConsultas.WithLabelValues(tipo).Inc()
	m.catalogoDuracao.WithLabelValues(tipo).Observe(duracao.Seconds())
}

// RegistrarCache registra uma operação de cache.
func (m *Metricas) RegistrarCache(resultado string) {
	m.cacheOps.WithLabelValues(resultado).Inc()
}

// RegistrarDivergenciaGoJava incrementa o contador de divergências da sombra
// Go x Java para o regime e a operação informados.
func (m *Metricas) RegistrarDivergenciaGoJava(regime, operacao string) {
	if m == nil {
		return
	}
	if regime == "" {
		regime = "desconhecido"
	}
	if operacao == "" {
		operacao = "desconhecida"
	}
	m.divergenciasGoJava.WithLabelValues(regime, operacao).Inc()
}

// DefinirBuildInfo publica a versão corrente na métrica build_info.
func (m *Metricas) DefinirBuildInfo(version, commit, catalogoVersao string) {
	m.buildInfo.WithLabelValues(version, commit, catalogoVersao).Set(1)
}

// DefinirDBUp publica a disponibilidade do banco de catálogo.
func (m *Metricas) DefinirDBUp(disponivel bool) {
	if disponivel {
		m.dbUp.Set(1)
		return
	}
	m.dbUp.Set(0)
}
