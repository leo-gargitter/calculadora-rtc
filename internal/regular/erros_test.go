package regular

import (
	"net/http"
	"strings"
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/api/erros"
)

func TestStatusPorCodigoAlinhaCatalogo(t *testing.T) {
	for _, descricao := range erros.Listar() {
		if !strings.HasPrefix(descricao.Codigo, "REG-") {
			continue
		}
		if obtido := statusPorCodigo(descricao.Codigo); obtido != descricao.Status {
			t.Fatalf("código %s: status do catálogo %d, obtido %d", descricao.Codigo, descricao.Status, obtido)
		}
	}
	for _, codigo := range []string{
		"CAL-001", "CAL-002", "CAL-003", "CAL-004", "CAL-005", "CAL-006",
		"CAL-007", "CAL-008", "CAL-009", "CAL-010", "CAL-011", "CAL-012",
	} {
		if obtido := statusPorCodigo(codigo); obtido != http.StatusUnprocessableEntity {
			t.Fatalf("código %s: esperado 422, obtido %d", codigo, obtido)
		}
	}
	if obtido := statusPorCodigo("CAL-999"); obtido != http.StatusInternalServerError {
		t.Fatalf("CAL-999: esperado 500, obtido %d", obtido)
	}
}
