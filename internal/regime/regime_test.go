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

func TestResultadoJSON(t *testing.T) {
	tipo := struct {
		ID     string   `json:"id"`
		Valor  int      `json:"valor"`
		Ativo  bool     `json:"ativo"`
		Avisos []string `json:"avisos,omitempty"`
	}{ID: "op-1", Valor: 42, Ativo: true}

	resultado, err := ResultadoJSON(201, tipo)
	if err != nil {
		t.Fatalf("ResultadoJSON: %v", err)
	}
	if resultado.Status != 201 || resultado.TipoConteudo != "application/json" {
		t.Fatalf("resultado=%+v", resultado)
	}
	var decodificado struct {
		ID    string `json:"id"`
		Valor int    `json:"valor"`
		Ativo bool   `json:"ativo"`
	}
	if err := json.Unmarshal(resultado.Corpo, &decodificado); err != nil {
		t.Fatalf("corpo inválido %q: %v", resultado.Corpo, err)
	}
	if decodificado.ID != "op-1" || decodificado.Valor != 42 || !decodificado.Ativo {
		t.Fatalf("corpo decodificado=%+v", decodificado)
	}

	nulo, err := ResultadoJSON(204, nil)
	if err != nil || string(nulo.Corpo) != "null" || nulo.Status != 204 {
		t.Fatalf("ResultadoJSON(nil) = %+v, err=%v", nulo, err)
	}

	falha, err := ResultadoJSON(200, make(chan int))
	if err == nil {
		t.Fatal("esperava erro de serialização para channel")
	}
	if falha.Status != 0 || falha.Corpo != nil || falha.TipoConteudo != "" {
		t.Fatalf("resultado em falha = %+v", falha)
	}
}

func TestRequisicaoEResultadoJSON(t *testing.T) {
	original := Requisicao{
		Operacao:     "calcularTributosSimplesNacional",
		Parametros:   map[string]string{"data": "2027-03-15"},
		Corpo:        json.RawMessage(`{"id":"1"}`),
		TipoConteudo: "application/json",
		Cabecalhos:   map[string]string{"X-Teste": "1"},
	}
	dados, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal Requisicao: %v", err)
	}
	var reconstruida Requisicao
	if err := json.Unmarshal(dados, &reconstruida); err != nil {
		t.Fatalf("unmarshal Requisicao: %v", err)
	}
	if reconstruida.Operacao != original.Operacao || string(reconstruida.Corpo) != string(original.Corpo) ||
		reconstruida.Parametros["data"] != "2027-03-15" || reconstruida.Cabecalhos["X-Teste"] != "1" {
		t.Fatalf("requisição reconstruída=%+v", reconstruida)
	}

	resultado := Resultado{Status: 422, Corpo: json.RawMessage(`{"erro":true}`), TipoConteudo: "application/json"}
	dadosResultado, err := json.Marshal(resultado)
	if err != nil {
		t.Fatalf("marshal Resultado: %v", err)
	}
	var resultadoReconstruido Resultado
	if err := json.Unmarshal(dadosResultado, &resultadoReconstruido); err != nil {
		t.Fatalf("unmarshal Resultado: %v", err)
	}
	if resultadoReconstruido.Status != 422 || string(resultadoReconstruido.Corpo) != `{"erro":true}` {
		t.Fatalf("resultado reconstruído=%+v", resultadoReconstruido)
	}
}
