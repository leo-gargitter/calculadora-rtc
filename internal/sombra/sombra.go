// Package sombra implementa a execução em sombra Go x Java: chama o motor Go
// e o oráculo Java em paralelo, compara as respostas e incrementa a métrica
// divergencia_go_java_total sem nunca devolver o segundo lado ao chamador.
package sombra

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/diferencial"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/metricas"
)

// EnvSombra liga/desliga a execução em sombra (1/true/on/sim).
const EnvSombra = "RTC_SOMBRA_GO_JAVA"

// Config controla o executor em sombra.
type Config struct {
	Habilitada    bool
	URLPrimaria   string
	URLSecundaria string
	Cliente       diferencial.HTTPCliente
	Metricas      *metricas.Metricas
	Logger        *slog.Logger
}

// Requisicao é a chamada HTTP a ser executada nos dois lados.
type Requisicao struct {
	Metodo       string
	Caminho      string
	Parametros   map[string]string
	Corpo        []byte
	TipoConteudo string
	Regime       string
	Operacao     string
}

// Resposta é a resposta do lado primário (Go).
type Resposta struct {
	Status int
	Corpo  []byte
}

// HabilitadaDoAmbiente interpreta a flag de ambiente da sombra.
func HabilitadaDoAmbiente(obter func(string) string) bool {
	if obter == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(obter(EnvSombra))) {
	case "1", "true", "on", "sim", "yes":
		return true
	default:
		return false
	}
}

// Executor chama Go e Java em paralelo quando a sombra está habilitada.
type Executor struct {
	cfg Config
}

// Novo cria o executor com os defaults seguros (cliente com timeout).
func Novo(cfg Config) *Executor {
	if cfg.Cliente == nil {
		cfg.Cliente = &http.Client{Timeout: 15 * time.Second}
	}
	return &Executor{cfg: cfg}
}

// Executar chama o lado primário e, se a sombra estiver habilitada e houver
// URL secundária, o oráculo Java em paralelo. Sempre devolve o resultado Go;
// divergências só viram métrica e log estruturado sem payload.
func (e *Executor) Executar(ctx context.Context, req Requisicao) (Resposta, error) {
	if e == nil {
		return Resposta{}, fmt.Errorf("executor de sombra nulo")
	}
	if !e.cfg.Habilitada || strings.TrimSpace(e.cfg.URLSecundaria) == "" {
		return e.chamar(ctx, e.cfg.URLPrimaria, req)
	}

	var (
		primaria      Resposta
		secundaria    Resposta
		errPrimaria   error
		errSecundaria error
		wg            sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		primaria, errPrimaria = e.chamar(ctx, e.cfg.URLPrimaria, req)
	}()
	go func() {
		defer wg.Done()
		secundaria, errSecundaria = e.chamar(ctx, e.cfg.URLSecundaria, req)
	}()
	wg.Wait()

	if errPrimaria != nil {
		if errSecundaria == nil {
			e.registrarDivergencia(req, "erro_no_lado_go")
		}
		return Resposta{}, errPrimaria
	}
	if errSecundaria != nil {
		e.registrarDivergencia(req, "erro_no_lado_java")
		return primaria, nil
	}
	if primaria.Status != secundaria.Status {
		e.registrarDivergencia(req, fmt.Sprintf("status_http_%d_x_%d", primaria.Status, secundaria.Status))
		return primaria, nil
	}
	diff, err := diferencial.CompararJSON(primaria.Corpo, secundaria.Corpo, diferencial.OpcoesComparacao{})
	if err != nil {
		e.registrarDivergencia(req, "resposta_nao_json")
		return primaria, nil
	}
	if diff != nil {
		motivo := diff.Caminho + ":" + diff.Motivo
		e.registrarDivergencia(req, motivo)
	}
	return primaria, nil
}

func (e *Executor) chamar(ctx context.Context, base string, req Requisicao) (Resposta, error) {
	destino, err := montarURL(base, req.Caminho, req.Parametros)
	if err != nil {
		return Resposta{}, err
	}
	metodo := strings.ToUpper(strings.TrimSpace(req.Metodo))
	if metodo == "" {
		metodo = http.MethodPost
	}
	var corpo io.Reader
	if len(bytes.TrimSpace(req.Corpo)) > 0 {
		corpo = bytes.NewReader(req.Corpo)
	}
	httpReq, err := http.NewRequestWithContext(ctx, metodo, destino, corpo)
	if err != nil {
		return Resposta{}, err
	}
	tipo := strings.TrimSpace(req.TipoConteudo)
	if tipo == "" && corpo != nil {
		tipo = "application/json"
	}
	if tipo != "" {
		httpReq.Header.Set("Content-Type", tipo)
	}
	httpReq.Header.Set("Accept", "application/json")
	resp, err := e.cfg.Cliente.Do(httpReq)
	if err != nil {
		return Resposta{}, err
	}
	defer resp.Body.Close()
	lidos, err := io.ReadAll(resp.Body)
	if err != nil {
		return Resposta{}, err
	}
	return Resposta{Status: resp.StatusCode, Corpo: lidos}, nil
}

func (e *Executor) registrarDivergencia(req Requisicao, motivo string) {
	if e.cfg.Metricas != nil {
		e.cfg.Metricas.RegistrarDivergenciaGoJava(req.Regime, req.Operacao)
	}
	if e.cfg.Logger != nil {
		e.cfg.Logger.Warn("divergencia_go_java",
			slog.String("regime", req.Regime),
			slog.String("operacao", req.Operacao),
			slog.String("rota", req.Caminho),
			slog.String("motivo", motivo),
		)
	}
}

func montarURL(base, caminho string, parametros map[string]string) (string, error) {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		return "", fmt.Errorf("URL base vazia")
	}
	caminho = strings.TrimSpace(caminho)
	if caminho == "" {
		caminho = "/"
	}
	restantes := make(map[string]string, len(parametros))
	for chave, valor := range parametros {
		restantes[chave] = valor
	}
	for chave, valor := range restantes {
		marcador := "{" + chave + "}"
		if strings.Contains(caminho, marcador) {
			caminho = strings.ReplaceAll(caminho, marcador, url.PathEscape(valor))
			delete(restantes, chave)
		}
	}
	if !strings.HasPrefix(caminho, "/") {
		caminho = "/" + caminho
	}
	if strings.HasSuffix(base, "/api") && strings.HasPrefix(caminho, "/api/") {
		caminho = strings.TrimPrefix(caminho, "/api")
	}
	u, err := url.Parse(base + caminho)
	if err != nil {
		return "", err
	}
	if len(restantes) > 0 {
		valores := url.Values{}
		for chave, valor := range restantes {
			valores.Set(chave, valor)
		}
		u.RawQuery = valores.Encode()
	}
	return u.String(), nil
}
