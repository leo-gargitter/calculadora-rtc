package vigia

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// CarregarEstado lê a linha de base do caminho informado. Quando o arquivo não
// existe devolve um estado vazio e existe=false, sem erro.
func CarregarEstado(caminho string) (Estado, bool, error) {
	caminho = strings.TrimSpace(caminho)
	if caminho == "" {
		return EstadoNovo(), false, errors.New("caminho do estado vazio")
	}
	dados, err := os.ReadFile(caminho)
	if err != nil {
		if os.IsNotExist(err) {
			return EstadoNovo(), false, nil
		}
		return Estado{}, false, fmt.Errorf("ler estado: %w", err)
	}
	var estado Estado
	if err := json.Unmarshal(dados, &estado); err != nil {
		return Estado{}, false, fmt.Errorf("estado inválido: %w", err)
	}
	if estado.Versao != VersaoEstado {
		return Estado{}, false, fmt.Errorf("versão de estado não suportada: %d", estado.Versao)
	}
	if estado.Fontes == nil {
		estado.Fontes = map[string]string{}
	}
	return estado, true, nil
}

// SalvarEstado grava a linha de base de forma atômica (arquivo temporário no
// mesmo diretório + rename), com chaves ordenadas pelo encoding/json.
func SalvarEstado(caminho string, estado Estado) error {
	caminho = strings.TrimSpace(caminho)
	if caminho == "" {
		return errors.New("caminho do estado vazio")
	}
	estado.Versao = VersaoEstado
	if estado.Fontes == nil {
		estado.Fontes = map[string]string{}
	}
	diretorio := filepath.Dir(caminho)
	if err := os.MkdirAll(diretorio, 0o755); err != nil {
		return fmt.Errorf("criar diretório do estado: %w", err)
	}
	dados, err := json.MarshalIndent(estado, "", "  ")
	if err != nil {
		return fmt.Errorf("serializar estado: %w", err)
	}
	dados = append(dados, '\n')

	temporario, err := os.CreateTemp(diretorio, ".estado-*.tmp")
	if err != nil {
		return fmt.Errorf("criar estado temporário: %w", err)
	}
	nomeTemporario := temporario.Name()
	limpar := true
	defer func() {
		if limpar {
			_ = os.Remove(nomeTemporario)
		}
	}()

	if _, err := temporario.Write(dados); err != nil {
		_ = temporario.Close()
		return fmt.Errorf("gravar estado temporário: %w", err)
	}
	if err := temporario.Sync(); err != nil {
		_ = temporario.Close()
		return fmt.Errorf("sincronizar estado temporário: %w", err)
	}
	if err := temporario.Close(); err != nil {
		return fmt.Errorf("fechar estado temporário: %w", err)
	}
	if err := os.Chmod(nomeTemporario, 0o644); err != nil {
		return fmt.Errorf("ajustar permissão do estado: %w", err)
	}
	if err := os.Rename(nomeTemporario, caminho); err != nil {
		return fmt.Errorf("mover estado: %w", err)
	}
	limpar = false
	return nil
}

// Comparar devolve as mudanças entre a linha de base e a coleta atual em ordem
// determinística. Estado anterior vazio significa primeira execução (baseline)
// e não gera mudanças.
func Comparar(anterior, atual map[string]string) []Mudanca {
	if len(anterior) == 0 {
		return nil
	}
	var mudancas []Mudanca
	for chave, hashAtual := range atual {
		hashAnterior, existia := anterior[chave]
		switch {
		case !existia:
			mudancas = append(mudancas, Mudanca{Chave: chave, Tipo: "novo", HashAtual: hashAtual})
		case hashAnterior != hashAtual:
			mudancas = append(mudancas, Mudanca{
				Chave:        chave,
				Tipo:         "alterado",
				HashAnterior: hashAnterior,
				HashAtual:    hashAtual,
			})
		}
	}
	for chave, hashAnterior := range anterior {
		if _, existe := atual[chave]; !existe {
			mudancas = append(mudancas, Mudanca{Chave: chave, Tipo: "removido", HashAnterior: hashAnterior})
		}
	}
	sort.Slice(mudancas, func(i, j int) bool {
		if mudancas[i].Chave != mudancas[j].Chave {
			return mudancas[i].Chave < mudancas[j].Chave
		}
		return mudancas[i].Tipo < mudancas[j].Tipo
	})
	return mudancas
}

// CorpoIssue monta o corpo Markdown determinístico da issue de mudanças.
func CorpoIssue(mudancas []Mudanca) string {
	var b strings.Builder
	b.WriteString("O vigia do upstream detectou mudanças nas fontes monitoradas.\n\n")
	b.WriteString("Revise os repositórios Java e as NTs antes de atualizar o catálogo, o código ou a matriz de paridade.\n\n")
	for _, mudanca := range mudancas {
		fmt.Fprintf(&b, "- **%s** `%s`", mudanca.Tipo, mudanca.Chave)
		if mudanca.HashAnterior != "" {
			fmt.Fprintf(&b, " (antes: `%s`)", hashCurto(mudanca.HashAnterior))
		}
		if mudanca.HashAtual != "" {
			fmt.Fprintf(&b, " (agora: `%s`)", hashCurto(mudanca.HashAtual))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func hashCurto(hash string) string {
	if len(hash) <= 12 {
		return hash
	}
	return hash[:12]
}
