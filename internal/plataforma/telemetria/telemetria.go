// Package telemetria configura o OpenTelemetry opcional; sem endpoint usa tracer noop.
package telemetria

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

// Config define os parâmetros de telemetria.
type Config struct {
	Servico  string
	Versao   string
	Endpoint string
}

// Provedor expõe o tracer provider ativo e o encerramento limpo do exportador.
type Provedor struct {
	TracerProvider trace.TracerProvider
	Shutdown       func(context.Context) error
}

// Iniciar monta o provedor de traces. Sem endpoint OTLP, devolve um provedor noop.
func Iniciar(ctx context.Context, cfg Config) (*Provedor, error) {
	otel.SetTextMapPropagator(propagation.TraceContext{})
	if cfg.Endpoint == "" {
		noopProvider := noop.NewTracerProvider()
		otel.SetTracerProvider(noopProvider)
		return &Provedor{
			TracerProvider: noopProvider,
			Shutdown:       func(context.Context) error { return nil },
		}, nil
	}

	exportador, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(cfg.Endpoint))
	if err != nil {
		return nil, err
	}

	recursos := resource.NewSchemaless(
		attribute.String("service.name", cfg.Servico),
		attribute.String("service.version", cfg.Versao),
	)
	provedor := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exportador),
		sdktrace.WithResource(recursos),
	)
	otel.SetTracerProvider(provedor)

	return &Provedor{
		TracerProvider: provedor,
		Shutdown:       provedor.Shutdown,
	}, nil
}
