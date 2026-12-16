package regime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
)

type regimeTeste struct{}

func (regimeTeste) Calcular(context.Context, Requisicao) (Resultado, error) {
	return ResultadoJSON(http.StatusOK, struct {
		Ok bool `json:"ok"`
	}{Ok: true})
}

func TestContratoRegime(t *testing.T) {
	var r Regime = regimeTeste{}
	resultado, err := r.Calcular(context.Background(), Requisicao{
		Operacao:   "teste",
		Caminho:    "/teste",
		Parametros: url.Values{"a": {"b"}},
		Corpo:      json.RawMessage(`{"id":"1"}`),
	})
	if err != nil {
		t.Fatalf("Calcular: %v", err)
	}
	if resultado.Status != http.StatusOK || resultado.ContentType != "application/json" || string(resultado.Corpo) != `{"ok":true}` {
		t.Fatalf("resultado inesperado: %+v", resultado)
	}
}
