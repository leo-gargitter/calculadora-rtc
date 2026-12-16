// Package aplicacao centraliza o bootstrap comum aos três binários.
package aplicacao

import (
	"context"
	"log/slog"
	"os"

	"github.com/labstack/echo/v4"

	"github.com/leo-gargitter/calculadora-rtc/internal/api"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/config"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/log"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/metricas"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/servidor"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/telemetria"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/versao"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

// Opcoes descreve o serviço a subir e o registro de rotas específicas.
type Opcoes struct {
	Servico           string
	Regular           regime.Regime
	Simples           regime.Regime
	CatalogoVersao    string
	CatalogoDescricao string
	CatalogoData      string
	ConfigurarRotas   func(*echo.Echo)
}

// Executar carrega config, monta logger/métricas/telemetria/servidor e roda até o contexto encerrar.
func Executar(ctx context.Context, opcoes Opcoes) error {
	cfg, err := config.Carregar(opcoes.Servico)
	if err != nil {
		return err
	}

	logger := log.Novo(log.Campos{
		Servico:        cfg.Servico,
		Version:        versao.Version,
		CatalogoVersao: versao.CatalogoVersao,
	}, cfg.LogLevel, os.Stdout)

	provedor, err := telemetria.Iniciar(ctx, telemetria.Config{
		Servico:  cfg.OTLPServiceName,
		Versao:   versao.Version,
		Endpoint: cfg.OTLPEndpoint,
	})
	if err != nil {
		return err
	}
	defer func() {
		ctxFim, cancelar := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancelar()
		if err := provedor.Shutdown(ctxFim); err != nil {
			logger.Warn("falha_telemetria_shutdown", slog.String("erro", err.Error()))
		}
	}()

	met := metricas.Novas()
	srv, err := servidor.Novo(servidor.Dependencias{
		Config:         cfg,
		Logger:         logger,
		Metricas:       met,
		TracerProvider: provedor.TracerProvider,
	})
	if err != nil {
		return err
	}
	consultaRemota := versao.NovaConsultaHTTP(cfg.VersaoURL)
	api.Registrar(srv.Echo(), api.Opcoes{
		Servico:              cfg.Servico,
		Regular:              opcoes.Regular,
		Simples:              opcoes.Simples,
		CatalogoVersao:       opcoes.CatalogoVersao,
		CatalogoDescricao:    opcoes.CatalogoDescricao,
		CatalogoData:         opcoes.CatalogoData,
		ConsultaVersaoRemota: consultaRemota.Consultar,
		Logger:               logger,
	})
	if opcoes.ConfigurarRotas != nil {
		opcoes.ConfigurarRotas(srv.Echo())
	}
	return srv.Iniciar(ctx)
}
