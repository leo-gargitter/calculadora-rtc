package regime

import (
	"context"
	"encoding/json"
	"net/url"
)

type Requisicao struct {
	Operacao    string
	Caminho     string
	Parametros  url.Values
	Corpo       json.RawMessage
	ContentType string
}

type Resultado struct {
	Status      int
	ContentType string
	Corpo       []byte
	Cabecalhos  map[string]string
}

type Regime interface {
	Calcular(ctx context.Context, req Requisicao) (Resultado, error)
}

func ResultadoJSON(status int, conteudo any) (Resultado, error) {
	corpo, err := json.Marshal(conteudo)
	if err != nil {
		return Resultado{}, err
	}
	return Resultado{Status: status, ContentType: "application/json", Corpo: corpo}, nil
}
