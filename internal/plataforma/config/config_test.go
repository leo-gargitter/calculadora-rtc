package config

import (
	"log/slog"
	"testing"
	"time"
)

func ambienteFalso(valores map[string]string) func(string) string {
	return func(chave string) string { return valores[chave] }
}

func TestCarregarPadroes(t *testing.T) {
	cfg, err := carregar("rtc", ambienteFalso(nil))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if cfg.Servico != "rtc" || cfg.Ambiente != "desenvolvimento" || cfg.LogLevel != slog.LevelInfo {
		t.Fatalf("cfg inesperado: %+v", cfg)
	}
	if cfg.Endereco != ":8080" {
		t.Fatalf("endereco=%q", cfg.Endereco)
	}
	if cfg.BodyLimitBytes != limiteCorpoPadrao {
		t.Fatalf("body limit=%d", cfg.BodyLimitBytes)
	}
	if cfg.RequestTimeout != 30*time.Second || cfg.ShutdownTimeout != 10*time.Second {
		t.Fatalf("timeouts inesperados: %+v", cfg)
	}
	if cfg.OTLPEndpoint != "" || cfg.OTLPServiceName != "rtc" {
		t.Fatalf("otel inesperado: %+v", cfg)
	}
	if cfg.VersaoURL != versaoURLPadrao {
		t.Fatalf("versao url=%q", cfg.VersaoURL)
	}
}

func TestCarregarSobrescritas(t *testing.T) {
	env := map[string]string{
		"RTC_AMBIENTE":                "producao",
		"LOG_LEVEL":                   "DEBUG",
		"PORT":                        "9090",
		"RTC_BODY_LIMIT_BYTES":        "1024",
		"RTC_REQUEST_TIMEOUT":         "2s",
		"RTC_READ_TIMEOUT":            "3s",
		"RTC_WRITE_TIMEOUT":           "4s",
		"RTC_IDLE_TIMEOUT":            "5s",
		"RTC_SHUTDOWN_TIMEOUT":        "6s",
		"OTEL_EXPORTER_OTLP_ENDPOINT": "http://collector:4318",
		"OTEL_SERVICE_NAME":           "rtc-custom",
		"VERSAO_URL":                  "http://online.exemplo/versao",
	}
	cfg, err := carregar("rtc-regular", ambienteFalso(env))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if cfg.Ambiente != "producao" || cfg.LogLevel != slog.LevelDebug {
		t.Fatalf("cfg inesperado: %+v", cfg)
	}
	if cfg.Endereco != ":9090" || cfg.BodyLimitBytes != 1024 {
		t.Fatalf("cfg inesperado: %+v", cfg)
	}
	if cfg.RequestTimeout != 2*time.Second || cfg.ReadTimeout != 3*time.Second ||
		cfg.WriteTimeout != 4*time.Second || cfg.IdleTimeout != 5*time.Second ||
		cfg.ShutdownTimeout != 6*time.Second {
		t.Fatalf("timeouts inesperados: %+v", cfg)
	}
	if cfg.OTLPEndpoint != "http://collector:4318" || cfg.OTLPServiceName != "rtc-custom" {
		t.Fatalf("otel inesperado: %+v", cfg)
	}
	if cfg.VersaoURL != "http://online.exemplo/versao" {
		t.Fatalf("versao url=%q", cfg.VersaoURL)
	}
}

func TestCarregarEnderecoExplicitoVencePort(t *testing.T) {
	cfg, err := carregar("rtc", ambienteFalso(map[string]string{
		"RTC_HTTP_ADDR": "127.0.0.1:7000",
		"PORT":          "9090",
	}))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if cfg.Endereco != "127.0.0.1:7000" {
		t.Fatalf("endereco=%q", cfg.Endereco)
	}
}

func TestCarregarInvalidos(t *testing.T) {
	casos := []struct {
		nome string
		env  map[string]string
	}{
		{"nivel", map[string]string{"LOG_LEVEL": "verboso"}},
		{"corpo_negativo", map[string]string{"RTC_BODY_LIMIT_BYTES": "-1"}},
		{"corpo_texto", map[string]string{"RTC_BODY_LIMIT_BYTES": "muitos"}},
		{"timeout", map[string]string{"RTC_REQUEST_TIMEOUT": "zero"}},
		{"timeout_zero", map[string]string{"RTC_READ_TIMEOUT": "0s"}},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			if _, err := carregar("rtc", ambienteFalso(caso.env)); err == nil {
				t.Fatal("esperava erro")
			}
		})
	}
	if _, err := carregar("", ambienteFalso(nil)); err == nil {
		t.Fatal("esperava erro para serviço vazio")
	}
}
