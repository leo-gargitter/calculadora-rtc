// Package config carrega a configuração da plataforma por variáveis de ambiente.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	limiteCorpoPadrao = 5 * 1024 * 1024
	ambientePadrao    = "desenvolvimento"
	versaoURLPadrao   = "https://piloto-cbs.tributos.gov.br/servico/calculadora-consumo/api/calculadora/dados-abertos/versao"
)

// Config reúne os parâmetros de execução de um serviço RTC.
type Config struct {
	Servico         string
	Ambiente        string
	LogLevel        slog.Level
	Endereco        string
	BodyLimitBytes  int64
	RequestTimeout  time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	OTLPEndpoint    string
	OTLPServiceName string
	VersaoURL       string
}

// Carregar lê a configuração a partir das variáveis de ambiente do processo.
func Carregar(servico string) (Config, error) {
	return carregar(servico, os.Getenv)
}

func carregar(servico string, obter func(string) string) (Config, error) {
	if strings.TrimSpace(servico) == "" {
		return Config{}, errors.New("serviço vazio")
	}

	cfg := Config{
		Servico:         servico,
		Ambiente:        textoOu(obter, "RTC_AMBIENTE", ambientePadrao),
		BodyLimitBytes:  limiteCorpoPadrao,
		RequestTimeout:  30 * time.Second,
		ReadTimeout:     15 * time.Second,
		WriteTimeout:    30 * time.Second,
		IdleTimeout:     60 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}

	endereco := strings.TrimSpace(obter("RTC_HTTP_ADDR"))
	if endereco == "" {
		if porta := strings.TrimSpace(obter("PORT")); porta != "" {
			endereco = ":" + porta
		} else {
			endereco = ":8080"
		}
	}
	cfg.Endereco = endereco

	nivel := textoOu(obter, "LOG_LEVEL", "info")
	level, err := interpretarNivel(nivel)
	if err != nil {
		return Config{}, err
	}
	cfg.LogLevel = level

	if valor := strings.TrimSpace(obter("RTC_BODY_LIMIT_BYTES")); valor != "" {
		limite, err := strconv.ParseInt(valor, 10, 64)
		if err != nil || limite < 0 {
			return Config{}, fmt.Errorf("RTC_BODY_LIMIT_BYTES inválido: %q", valor)
		}
		cfg.BodyLimitBytes = limite
	}

	if cfg.RequestTimeout, err = duracaoOu(obter, "RTC_REQUEST_TIMEOUT", cfg.RequestTimeout); err != nil {
		return Config{}, err
	}
	if cfg.ReadTimeout, err = duracaoOu(obter, "RTC_READ_TIMEOUT", cfg.ReadTimeout); err != nil {
		return Config{}, err
	}
	if cfg.WriteTimeout, err = duracaoOu(obter, "RTC_WRITE_TIMEOUT", cfg.WriteTimeout); err != nil {
		return Config{}, err
	}
	if cfg.IdleTimeout, err = duracaoOu(obter, "RTC_IDLE_TIMEOUT", cfg.IdleTimeout); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = duracaoOu(obter, "RTC_SHUTDOWN_TIMEOUT", cfg.ShutdownTimeout); err != nil {
		return Config{}, err
	}

	cfg.OTLPEndpoint = strings.TrimSpace(obter("OTEL_EXPORTER_OTLP_ENDPOINT"))
	cfg.OTLPServiceName = textoOu(obter, "OTEL_SERVICE_NAME", servico)
	cfg.VersaoURL = textoOu(obter, "VERSAO_URL", versaoURLPadrao)
	return cfg, nil
}

func textoOu(obter func(string) string, chave, padrao string) string {
	if valor := strings.TrimSpace(obter(chave)); valor != "" {
		return valor
	}
	return padrao
}

func duracaoOu(obter func(string) string, chave string, padrao time.Duration) (time.Duration, error) {
	valor := strings.TrimSpace(obter(chave))
	if valor == "" {
		return padrao, nil
	}
	duracao, err := time.ParseDuration(valor)
	if err != nil || duracao <= 0 {
		return 0, fmt.Errorf("%s inválido: %q", chave, valor)
	}
	return duracao, nil
}

func interpretarNivel(valor string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(valor)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("LOG_LEVEL inválido: %q", valor)
	}
}
