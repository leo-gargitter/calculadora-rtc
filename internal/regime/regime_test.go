package regime

import (
	"context"
	"encoding/json"
	"testing"
)

type regimeFake struct {
	recebida  Requisicao
	resultado Resultado
	err       error
}

func (r *regimeFake) Calcular(_ context.Context, requisicao Requisicao) (Resultado, error) {
	r.recebida = requisicao
	return r.resultado, r.err
}

func TestContratoRegime(t *testing.T) {
	var _ Regime = (*regimeFake)(nil)

	fake := &regimeFake{
		resultado: Resultado{Status: 200, Corpo: json.RawMessage(`{"ok":true}`)},
	}
	var contrato Regime = fake
	resultado, err := contrato.Calcular(context.Background(), Requisicao{
		Operacao:   "calcularRegimeGeral",
		Parametros: map[string]string{"data": "2026-01-01"},
		Corpo:      json.RawMessage(`{"id":"1"}`),
	})
	if err != nil {
		t.Fatalf("Calcular: %v", err)
	}
	if string(resultado.Corpo) != `{"ok":true}` || fake.recebida.Operacao != "calcularRegimeGeral" {
		t.Fatalf("resultado=%+v recebida=%+v", resultado, fake.recebida)
	}
	if fake.recebida.Parametros["data"] != "2026-01-01" {
		t.Fatalf("parâmetros=%v", fake.recebida.Parametros)
	}
}
