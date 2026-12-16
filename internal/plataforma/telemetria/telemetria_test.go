package telemetria

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
)

func TestIniciarSemEndpointUsaNoop(t *testing.T) {
	provedor, err := Iniciar(context.Background(), Config{Servico: "rtc", Versao: "dev"})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if provedor.TracerProvider == nil {
		t.Fatal("tracer provider nulo")
	}

	_, span := otel.Tracer("teste").Start(context.Background(), "operacao")
	if span.SpanContext().IsSampled() || span.SpanContext().IsValid() {
		t.Fatal("sem endpoint o span deveria ser noop")
	}
	span.End()

	if err := provedor.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown inesperado: %v", err)
	}
}
