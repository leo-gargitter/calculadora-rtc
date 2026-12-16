// Package regime define o contrato único entre a camada HTTP e os regimes tributários.
package regime

import (
	"context"
	"encoding/json"
)

// Requisicao reúne os dados de uma operação de regime já sem detalhes de transporte.
type Requisicao struct {
	Operacao     string            `json:"operacao"`
	Parametros   map[string]string `json:"parametros,omitempty"`
	Corpo        json.RawMessage   `json:"corpo,omitempty"`
	TipoConteudo string            `json:"tipoConteudo,omitempty"`
	Cabecalhos   map[string]string `json:"cabecalhos,omitempty"`
}

// Resultado é a resposta produzida por um regime para a camada HTTP.
type Resultado struct {
	Status       int               `json:"status"`
	Corpo        json.RawMessage   `json:"corpo,omitempty"`
	TipoConteudo string            `json:"tipoConteudo,omitempty"`
	Cabecalhos   map[string]string `json:"cabecalhos,omitempty"`
}

// Regime é o único contrato conhecido pela camada HTTP.
type Regime interface {
	Calcular(ctx context.Context, requisicao Requisicao) (Resultado, error)
}
