package servidor

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func BenchmarkRotasPlataforma(b *testing.B) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	s, err := Novo(Dependencias{
		Config: configTeste(),
		Logger: logger,
	})
	if err != nil {
		b.Fatalf("Novo: %v", err)
	}
	for _, caminho := range []string{"/health/live", "/health/ready", "/version", "/metrics"} {
		caminho := caminho
		b.Run(caminho, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := httptest.NewRecorder()
				s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, caminho, nil))
				if rec.Code >= http.StatusInternalServerError {
					b.Fatalf("%s -> %d", caminho, rec.Code)
				}
			}
		})
	}
}
