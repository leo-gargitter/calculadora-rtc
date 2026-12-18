package servidor

import (
	"net/http"
	"strings"
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/middleware"
)

func TestRotasPlataformaM1(t *testing.T) {
	s, _ := novoServidorTeste(t, nil, nil)

	rotas := []string{"/health/live", "/health/ready", "/version", "/metrics"}
	for _, rota := range rotas {
		rec := requisitar(s, http.MethodGet, rota, "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d", rota, rec.Code)
		}
		if rec.Header().Get(middleware.HeaderRequestID) == "" {
			t.Fatalf("%s sem X-Request-ID", rota)
		}
		if rec.Header().Get(middleware.HeaderServiceVersion) == "" {
			t.Fatalf("%s sem X-Service-Version", rota)
		}
		if rec.Header().Get(middleware.HeaderCatalogoVersao) == "" {
			t.Fatalf("%s sem X-Catalogo-Versao", rota)
		}
	}

	rec := requisitar(s, http.MethodGet, "/metrics", "", nil)
	if !strings.Contains(rec.Body.String(), "build_info") {
		t.Fatalf("/metrics sem build_info")
	}
}
