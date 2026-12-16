package vigia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// ClienteIssue abre issues no repositório configurado pela API do GitHub.
type ClienteIssue struct {
	APIBase     string
	Repositorio string
	Token       string
	Cliente     *http.Client
}

// Abrir verifica se já existe issue aberta pelo vigia; se não houver, cria uma.
// Devolve o número da issue e se ela foi criada nesta chamada.
func (c *ClienteIssue) Abrir(ctx context.Context, titulo, corpo string, rotulos []string) (int, bool, error) {
	if c == nil {
		return 0, false, errors.New("cliente de issue não configurado")
	}
	repositorio := strings.TrimSpace(c.Repositorio)
	partes := strings.Split(repositorio, "/")
	if len(partes) != 2 || partes[0] == "" || partes[1] == "" {
		return 0, false, fmt.Errorf("repositório de issue inválido: %q", repositorio)
	}
	base := strings.TrimRight(strings.TrimSpace(c.APIBase), "/")
	if base == "" {
		base = urlGitHubPadrao
	}
	cliente := clienteHTTP(c.Cliente)

	existentes, err := c.listarAbertas(ctx, cliente, base, repositorio)
	if err != nil {
		return 0, false, err
	}
	for _, issue := range existentes {
		if strings.HasPrefix(strings.TrimSpace(issue.Titulo), PrefixoIssue) {
			return issue.Numero, false, nil
		}
	}

	payload := struct {
		Titulo  string   `json:"title"`
		Corpo   string   `json:"body"`
		Rotulos []string `json:"labels,omitempty"`
	}{Titulo: titulo, Corpo: corpo, Rotulos: rotulos}
	dados, err := json.Marshal(payload)
	if err != nil {
		return 0, false, err
	}
	endereco := fmt.Sprintf("%s/repos/%s/issues", base, repositorio)
	requisicao, err := http.NewRequestWithContext(ctx, http.MethodPost, endereco, bytes.NewReader(dados))
	if err != nil {
		return 0, false, err
	}
	cabecalhosGitHub(requisicao, c.Token)
	requisicao.Header.Set("Content-Type", "application/json")
	resposta, status, err := executar(cliente, requisicao, limiteRespostaAPI)
	if err != nil {
		return 0, false, fmt.Errorf("criar issue: %w", err)
	}
	if status != http.StatusCreated {
		return 0, false, fmt.Errorf("criar issue: HTTP %d", status)
	}
	var criada struct {
		Numero int `json:"number"`
	}
	if err := json.Unmarshal(resposta, &criada); err != nil {
		return 0, false, fmt.Errorf("resposta de issue inválida: %w", err)
	}
	if criada.Numero <= 0 {
		return 0, false, errors.New("issue criada sem número")
	}
	return criada.Numero, true, nil
}

func (c *ClienteIssue) listarAbertas(ctx context.Context, cliente *http.Client, base, repositorio string) ([]struct {
	Numero int
	Titulo string
}, error) {
	endereco := fmt.Sprintf("%s/repos/%s/issues?state=open&per_page=100", base, repositorio)
	requisicao, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco, nil)
	if err != nil {
		return nil, err
	}
	cabecalhosGitHub(requisicao, c.Token)
	resposta, status, err := executar(cliente, requisicao, 8<<20)
	if err != nil {
		return nil, fmt.Errorf("listar issues abertas: %w", err)
	}
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("listar issues abertas: HTTP %d", status)
	}
	var brutas []struct {
		Numero      int       `json:"number"`
		Titulo      string    `json:"title"`
		PullRequest *struct{} `json:"pull_request"`
	}
	if err := json.Unmarshal(resposta, &brutas); err != nil {
		return nil, fmt.Errorf("resposta de issues inválida: %w", err)
	}
	abertas := make([]struct {
		Numero int
		Titulo string
	}, 0, len(brutas))
	for _, issue := range brutas {
		if issue.PullRequest != nil {
			continue
		}
		abertas = append(abertas, struct {
			Numero int
			Titulo string
		}{Numero: issue.Numero, Titulo: issue.Titulo})
	}
	return abertas, nil
}
