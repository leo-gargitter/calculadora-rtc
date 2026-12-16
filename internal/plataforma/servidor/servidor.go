// Package servidor monta o servidor HTTP (Echo) com rotas de saúde, versão e métricas.
package servidor

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/config"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/metricas"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/middleware"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/versao"
)

// ResultadoProntidao descreve o estado das dependências verificadas.
type ResultadoProntidao struct {
	Disponivel     bool
	DB             string
	CatalogoVersao string
}

// VerificadorProntidao é implementado pelo catálogo/banco para o /health/ready.
type VerificadorProntidao interface {
	Verificar(ctx context.Context) ResultadoProntidao
}

// ProntidaoPadrao considera o serviço pronto enquanto o catálogo não é embutido.
type ProntidaoPadrao struct {
	CatalogoVersao string
}

// Verificar devolve o serviço pronto com o banco lógico ok.
func (p ProntidaoPadrao) Verificar(context.Context) ResultadoProntidao {
	catalogo := p.CatalogoVersao
	if catalogo == "" {
		catalogo = versao.CatalogoVersao
	}
	return ResultadoProntidao{Disponivel: true, DB: "ok", CatalogoVersao: catalogo}
}

// Dependencias reúne tudo que o composition root injeta no servidor.
type Dependencias struct {
	Config         config.Config
	Logger         *slog.Logger
	Metricas       *metricas.Metricas
	TracerProvider trace.TracerProvider
	Prontidao      VerificadorProntidao
}

// Servidor encapsula o Echo e o http.Server com timeouts.
type Servidor struct {
	echo       *echo.Echo
	cfg        config.Config
	logger     *slog.Logger
	metricas   *metricas.Metricas
	prontidao  VerificadorProntidao
	httpServer *http.Server
}

// Novo valida as dependências, registra middlewares e rotas.
func Novo(deps Dependencias) (*Servidor, error) {
	if deps.Logger == nil {
		return nil, errors.New("logger obrigatório")
	}
	if deps.Config.Servico == "" {
		return nil, errors.New("config.servico obrigatório")
	}
	if deps.Metricas == nil {
		deps.Metricas = metricas.Novas()
	}
	if deps.TracerProvider == nil {
		deps.TracerProvider = noop.NewTracerProvider()
	}
	if deps.Prontidao == nil {
		deps.Prontidao = ProntidaoPadrao{CatalogoVersao: versao.CatalogoVersao}
	}

	s := &Servidor{
		echo:      echo.New(),
		cfg:       deps.Config,
		logger:    deps.Logger,
		metricas:  deps.Metricas,
		prontidao: deps.Prontidao,
	}
	s.echo.HideBanner = true
	s.echo.HidePort = true
	s.echo.HTTPErrorHandler = s.tratarErro

	deps.Metricas.DefinirBuildInfo(versao.Version, versao.Commit, versao.CatalogoVersao)

	s.echo.Use(
		middleware.Recuperar(deps.Logger),
		middleware.RequestID(),
		middleware.Tracing(deps.TracerProvider, deps.Config.Servico),
		middleware.Log(deps.Logger),
		middleware.Metricas(deps.Metricas),
		middleware.Cabecalhos(versao.Version, versao.CatalogoVersao),
		middleware.BodyLimit(deps.Config.BodyLimitBytes),
		middleware.Timeout(deps.Config.RequestTimeout),
	)

	s.echo.GET("/health/live", s.healthLive)
	s.echo.GET("/health/ready", s.healthReady)
	s.echo.GET("/version", s.version)
	s.echo.GET("/metrics", echo.WrapHandler(deps.Metricas.Handler()))

	s.httpServer = &http.Server{
		Addr:         deps.Config.Endereco,
		Handler:      s.echo,
		ReadTimeout:  deps.Config.ReadTimeout,
		WriteTimeout: deps.Config.WriteTimeout,
		IdleTimeout:  deps.Config.IdleTimeout,
	}
	return s, nil
}

// Handler expõe o handler HTTP (útil em httptest e testes de contrato).
func (s *Servidor) Handler() http.Handler {
	return s.echo
}

// Echo expõe a instância Echo configurada.
func (s *Servidor) Echo() *echo.Echo {
	return s.echo
}

// Iniciar sobe o servidor e encerra graciosamente quando o contexto é cancelado.
func (s *Servidor) Iniciar(ctx context.Context) error {
	escuta, err := net.Listen("tcp", s.cfg.Endereco)
	if err != nil {
		return err
	}
	s.logger.Info("servidor_iniciado",
		slog.String("endereco", escuta.Addr().String()),
		slog.String("ambiente", s.cfg.Ambiente),
	)

	erros := make(chan error, 1)
	go func() {
		erros <- s.httpServer.Serve(escuta)
	}()

	select {
	case <-ctx.Done():
		ctxShutdown, cancelar := context.WithTimeout(context.Background(), s.cfg.ShutdownTimeout)
		defer cancelar()
		if err := s.httpServer.Shutdown(ctxShutdown); err != nil {
			return err
		}
		err = <-erros
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		s.logger.Info("servidor_encerrado")
		return nil
	case err := <-erros:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

type erroEstruturado interface {
	error
	StatusHTTP() int
	CodigoErro() string
	MensagemErro() string
	DetalhesErro() []string
}

func (s *Servidor) tratarErro(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	status := http.StatusInternalServerError
	var resposta middleware.ErroResposta
	var estruturado erroEstruturado
	if errors.As(err, &estruturado) {
		status = estruturado.StatusHTTP()
		if status < 400 || status > 599 {
			status = http.StatusInternalServerError
		}
		codigo := estruturado.CodigoErro()
		if codigo == "" {
			codigo = "HTTP-" + strconv.Itoa(status)
		}
		resposta = middleware.ErroResposta{
			Codigo:   codigo,
			Mensagem: estruturado.MensagemErro(),
			Detalhes: estruturado.DetalhesErro(),
		}
	} else {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) && httpErr.Code >= 400 && httpErr.Code <= 599 {
			status = httpErr.Code
		}
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			status = http.StatusRequestEntityTooLarge
		}
		resposta = middleware.ErroResposta{
			Codigo:   "HTTP-" + strconv.Itoa(status),
			Mensagem: mensagemStatus(status),
		}
	}
	codigo := resposta.Codigo

	atributos := []any{
		slog.String("codigo", codigo),
		slog.Int("status", status),
		slog.String("route", middleware.RotaNormalizada(c)),
		slog.String("request_id", middleware.IDRequisicao(c)),
	}
	if status >= 500 {
		s.logger.Error("erro_http", atributos...)
	} else {
		s.logger.Warn("erro_http", atributos...)
	}

	if err := c.JSON(status, resposta); err != nil {
		s.logger.Error("falha_resposta_erro", slog.String("request_id", middleware.IDRequisicao(c)))
	}
}

func mensagemStatus(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "requisicao invalida"
	case http.StatusNotFound:
		return "recurso nao encontrado"
	case http.StatusMethodNotAllowed:
		return "metodo nao permitido"
	case http.StatusRequestEntityTooLarge:
		return "corpo da requisicao excede o limite"
	case http.StatusUnsupportedMediaType:
		return "tipo de midia nao suportado"
	case http.StatusServiceUnavailable:
		return "servico indisponivel"
	case http.StatusInternalServerError:
		return "erro interno"
	default:
		if texto := strings.TrimSpace(http.StatusText(status)); texto != "" {
			return strings.ToLower(texto)
		}
		return "erro"
	}
}

type respostaVivo struct {
	Status string `json:"status"`
}

type respostaProntidao struct {
	Status         string `json:"status"`
	CatalogoVersao string `json:"catalogo_versao"`
	DB             string `json:"db"`
}

func (s *Servidor) healthLive(c echo.Context) error {
	return c.JSON(http.StatusOK, respostaVivo{Status: "ok"})
}

func (s *Servidor) healthReady(c echo.Context) error {
	resultado := s.prontidao.Verificar(c.Request().Context())
	catalogo := resultado.CatalogoVersao
	if catalogo == "" {
		catalogo = versao.CatalogoVersao
	}
	db := resultado.DB
	if db == "" {
		if resultado.Disponivel {
			db = "ok"
		} else {
			db = "indisponivel"
		}
	}

	s.metricas.DefinirDBUp(resultado.Disponivel)
	if !resultado.Disponivel {
		return c.JSON(http.StatusServiceUnavailable, respostaProntidao{
			Status:         "indisponivel",
			CatalogoVersao: catalogo,
			DB:             db,
		})
	}
	return c.JSON(http.StatusOK, respostaProntidao{
		Status:         "ok",
		CatalogoVersao: catalogo,
		DB:             db,
	})
}

func (s *Servidor) version(c echo.Context) error {
	return c.JSON(http.StatusOK, versao.Atual())
}
