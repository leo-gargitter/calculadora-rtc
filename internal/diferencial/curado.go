package diferencial

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type arquivoCasos []struct {
	Nome       string          `json:"nome"`
	Caminho    string          `json:"caminho"`
	Operacao   string          `json:"operacao"`
	Requisicao json.RawMessage `json:"requisicao"`
	Resposta   json.RawMessage `json:"resposta"`
}

type arquivoAtividades []struct {
	Nome       string            `json:"nome"`
	Caminho    string            `json:"caminho"`
	Operacao   string            `json:"operacao"`
	Codigo     string            `json:"codigo"`
	Parametros map[string]string `json:"parametros"`
	Resposta   json.RawMessage   `json:"resposta"`
}

// CarregarCurados lê os fixtures diferenciais já versionados no repositório.
// baseDir deve ser a raiz do repositório (ou qualquer diretório que contenha
// internal/regular/testdata e internal/simples/testdata).
func CarregarCurados(baseDir string) ([]Caso, error) {
	if baseDir == "" {
		baseDir = "."
	}

	regular, err := carregarCasosArquivo(filepath.Join(baseDir, "internal", "regular", "testdata", "diferencial", "casos.json"))
	if err != nil {
		return nil, err
	}
	if err := adicionarCasos(&regular, "regular", RegimeRegular); err != nil {
		return nil, err
	}

	simples, err := carregarCasosArquivo(filepath.Join(baseDir, "internal", "simples", "testdata", "diferencial", "casos.json"))
	if err != nil {
		return nil, err
	}
	if err := adicionarCasos(&simples, "simples", RegimeSimples); err != nil {
		return nil, err
	}

	atividades, err := carregarAtividadesArquivo(filepath.Join(baseDir, "internal", "simples", "testdata", "diferencial", "atividades.json"))
	if err != nil {
		return nil, err
	}

	total := len(regular) + len(simples) + len(atividades)
	if total == 0 {
		return nil, fmt.Errorf("nenhum caso curado encontrado em %s", baseDir)
	}
	casos := make([]Caso, 0, total)
	casos = append(casos, regular...)
	casos = append(casos, simples...)
	casos = append(casos, atividades...)
	return casos, nil
}

func carregarCasosArquivo(caminho string) ([]Caso, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return nil, fmt.Errorf("ler corpus curado %s: %w", caminho, err)
	}
	var arquivo arquivoCasos
	if err := json.Unmarshal(dados, &arquivo); err != nil {
		return nil, fmt.Errorf("interpretar corpus curado %s: %w", caminho, err)
	}
	casos := make([]Caso, 0, len(arquivo))
	for _, item := range arquivo {
		if item.Nome == "" {
			return nil, fmt.Errorf("caso curado sem nome em %s", caminho)
		}
		casos = append(casos, Caso{
			Nome:       item.Nome,
			Origem:     OrigemCurado,
			Metodo:     "POST",
			Caminho:    item.Caminho,
			Operacao:   item.Operacao,
			Requisicao: item.Requisicao,
			Resposta:   item.Resposta,
		})
	}
	return casos, nil
}

func adicionarCasos(destino *[]Caso, prefixo, regime string) error {
	for i := range *destino {
		c := &(*destino)[i]
		if c.Nome == "" {
			return fmt.Errorf("caso curado sem nome no conjunto %s", prefixo)
		}
		c.Nome = prefixo + "/" + c.Nome
		c.Regime = regime
	}
	return nil
}

func carregarAtividadesArquivo(caminho string) ([]Caso, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return nil, fmt.Errorf("ler corpus curado %s: %w", caminho, err)
	}
	var arquivo arquivoAtividades
	if err := json.Unmarshal(dados, &arquivo); err != nil {
		return nil, fmt.Errorf("interpretar corpus curado %s: %w", caminho, err)
	}
	casos := make([]Caso, 0, len(arquivo))
	for _, item := range arquivo {
		if item.Nome == "" {
			return nil, fmt.Errorf("caso curado sem nome em %s", caminho)
		}
		parametros := make(map[string]string, len(item.Parametros)+1)
		for chave, valor := range item.Parametros {
			parametros[chave] = valor
		}
		if item.Codigo != "" {
			parametros["codigo"] = item.Codigo
		}
		casos = append(casos, Caso{
			Nome:       "simples-atividades/" + item.Nome,
			Origem:     OrigemCurado,
			Regime:     RegimeSimples,
			Metodo:     "GET",
			Caminho:    item.Caminho,
			Operacao:   item.Operacao,
			Parametros: parametros,
			Resposta:   item.Resposta,
		})
	}
	return casos, nil
}
