// Package middleware reúne os middlewares HTTP da plataforma.
package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"

	metricaspkg "github.com/leo-gargitter/calculadora-rtc/internal/plataforma/metricas"
)

const (
	// HeaderRequestID é o header de correlação da requisição.
	HeaderRequestID = "X-Request-ID"
	// HeaderServiceVersion informa a versão do binário em toda resposta.
	HeaderServiceVersion = "X-Service-Version"
	// HeaderCatalogoVersao informa a versão do catálogo em toda resposta.
	HeaderCatalogoVersao = "X-Catalogo-Versao"

	chaveRequestID = "rtc_request_id"
)

var contadorFallback atomic.Uint64

// ErroResposta é o JSON estável de erro da API.
type ErroResposta struct {
	Codigo   string   `json:"codigo"`
	Mensagem string   `json:"mensagem"`
	Detalhes []string `json:"detalhes,omitempty"`
}

// IDRequisicao devolve o request-id atribuído à requisição.
func IDRequisicao(c echo.Context) string {
	id, _ := c.Get(chaveRequestID).(string)
	return id
}

// RequestID propaga o X-Request-ID recebido ou gera um novo.
func RequestID() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			id := strings.TrimSpace(c.Request().Header.Get(HeaderRequestID))
			if !idValido(id) {
				id = gerarID()
			}
			c.Set(chaveRequestID, id)
			c.Response().Header().Set(HeaderRequestID, id)
			return next(c)
		}
	}
}

func idValido(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}
	for _, r := range id {
		if r < 0x21 || r > 0x7e {
			return false
		}
	}
	return true
}

func gerarID() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err == nil {
		return hex.EncodeToString(bytes[:])
	}
	return fmt.Sprintf("req-%d-%d", time.Now().UnixNano(), contadorFallback.Add(1))
}

// Cabecalhos adiciona os headers de versão do serviço e do catálogo em toda resposta.
func Cabecalhos(versaoServico, versaoCatalogo string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set(HeaderServiceVersion, versaoServico)
			c.Response().Header().Set(HeaderCatalogoVersao, versaoCatalogo)
			return next(c)
		}
	}
}

// statusDaResposta extrai o status final considerando erros estruturados e do Echo.
func statusDaResposta(c echo.Context, err error) int {
	status := c.Response().Status
	if status == 0 {
		status = http.StatusOK
	}
	if err == nil {
		return status
	}
	var estruturado interface{ StatusHTTP() int }
	if errors.As(err, &estruturado) {
		codigo := estruturado.StatusHTTP()
		if codigo >= 400 && codigo <= 599 {
			return codigo
		}
		return http.StatusInternalServerError
	}
	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) && httpErr.Code >= 400 && httpErr.Code <= 599 {
		return httpErr.Code
	}
	if status < 400 {
		return http.StatusInternalServerError
	}
	return status
}

// Log registra uma única linha estruturada por requisição, sem corpo nem query string.
func Log(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			inicio := time.Now()
			err := next(c)
			status := statusDaResposta(c, err)
			duracao := time.Since(inicio)
			logger.Info("requisicao",
				slog.String("method", c.Request().Method),
				slog.String("route", RotaNormalizada(c)),
				slog.Int("status", status),
				slog.Float64("duration_ms", float64(duracao.Microseconds())/1000),
				slog.String("request_id", IDRequisicao(c)),
			)
			return err
		}
	}
}

// Metricas registra contadores e histogramas HTTP por rota normalizada.
func Metricas(m *metricaspkg.Metricas) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			inicio := time.Now()
			err := next(c)
			status := statusDaResposta(c, err)
			if m != nil {
				m.ObservarHTTP(RotaNormalizada(c), c.Request().Method, status, time.Since(inicio))
			}
			return err
		}
	}
}

// RotaNormalizada devolve o padrão da rota, nunca o caminho cru com identificadores.
func RotaNormalizada(c echo.Context) string {
	rota := c.Path()
	if rota == "" {
		return "nao_encontrado"
	}
	return rota
}

// Recuperar captura panics, registra sem dados sensíveis e responde erro JSON 500.
func Recuperar(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) (err error) {
			defer func() {
				if recuperado := recover(); recuperado != nil {
					logger.Error("panic_recuperado",
						slog.String("method", c.Request().Method),
						slog.String("route", RotaNormalizada(c)),
						slog.String("request_id", IDRequisicao(c)),
						slog.String("panic_type", fmt.Sprintf("%T", recuperado)),
					)
					if !c.Response().Committed {
						err = c.JSON(http.StatusInternalServerError, ErroResposta{
							Codigo:   "HTTP-500",
							Mensagem: "erro interno",
						})
					}
				}
			}()
			return next(c)
		}
	}
}

// Timeout aplica prazo ao contexto da requisição e converte estouro em 503.
func Timeout(duracao time.Duration) echo.MiddlewareFunc {
	if duracao <= 0 {
		return func(next echo.HandlerFunc) echo.HandlerFunc { return next }
	}
	return echomw.ContextTimeout(duracao)
}

// BodyLimit limita o tamanho do corpo da requisição e responde 413 quando excedido.
func BodyLimit(limiteBytes int64) echo.MiddlewareFunc {
	if limiteBytes <= 0 {
		return func(next echo.HandlerFunc) echo.HandlerFunc { return next }
	}
	return echomw.BodyLimit(strconv.FormatInt(limiteBytes, 10) + "B")
}

// Tracing cria um span de servidor por requisição e propaga o traceparent W3C.
func Tracing(tp trace.TracerProvider, servico string) echo.MiddlewareFunc {
	if tp == nil {
		tp = noop.NewTracerProvider()
	}
	tracer := tp.Tracer("github.com/leo-gargitter/calculadora-rtc/internal/plataforma/middleware")
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := otel.GetTextMapPropagator().Extract(c.Request().Context(), propagation.HeaderCarrier(c.Request().Header))
			ctx, span := tracer.Start(ctx, "http.server",
				trace.WithSpanKind(trace.SpanKindServer),
				trace.WithAttributes(
					attribute.String("http.request.method", c.Request().Method),
					attribute.String("http.route", RotaNormalizada(c)),
					attribute.String("service", servico),
				),
			)
			defer span.End()

			c.SetRequest(c.Request().WithContext(ctx))
			err := next(c)

			status := statusDaResposta(c, err)
			span.SetAttributes(
				attribute.Int("http.response.status_code", status),
				attribute.String("request_id", IDRequisicao(c)),
			)
			if err != nil {
				span.SetAttributes(attribute.String("resultado", "erro"))
			} else {
				span.SetAttributes(attribute.String("resultado", "ok"))
			}
			return err
		}
	}
}
