package diferencial

import "testing"

func TestCompararJSONToleranciaDecimalECodigos(t *testing.T) {
	casos := []struct {
		nome     string
		obtido   string
		esperado string
		igual    bool
	}{
		{"decimal_casas", `{"v":"1.0","t":"010"}`, `{"v":"1.00","t":"010"}`, true},
		{"numero_texto", `{"v":1000}`, `{"v":"1000.00"}`, true},
		{"decimal_diferente", `{"v":"1.01"}`, `{"v":"1.00"}`, false},
		{"ignora_timestamp_instance", `{"timestamp":"2026-01-01T00:00:00Z","instance":"/a","x":1}`, `{"x":1}`, true},
		{"codigo_simples", `{"codigo":"SIMPLES-001","uri":"?codigo=SIMPLES-001"}`, `{"codigo":"VSN-001","uri":"?codigo=VSN-001"}`, true},
		{"codigo_zeros_a_esquerda", `{"cClassTrib":"000001"}`, `{"cClassTrib":"1"}`, false},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			diff, err := CompararJSON([]byte(caso.obtido), []byte(caso.esperado), OpcoesComparacao{})
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if caso.igual && diff != nil {
				t.Fatalf("esperava igual, divergência: %+v", diff)
			}
			if !caso.igual && diff == nil {
				t.Fatal("esperava divergência")
			}
		})
	}
}

func TestCompararJSONCaminhoDeterministico(t *testing.T) {
	diff, err := CompararJSON([]byte(`{"b":"2","a":"1"}`), []byte(`{"b":"3","a":"0"}`), OpcoesComparacao{})
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || diff.Caminho != "$.a" {
		t.Fatalf("diferença inesperada: %+v", diff)
	}
}
