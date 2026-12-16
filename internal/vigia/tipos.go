// Package vigia monitora os repositórios Java oficiais e os PDFs das NTs no
// portal da Receita/CGIBS, comparando assinaturas com uma linha de base e
// abrindo uma issue no repositório quando algo muda.
package vigia

import "context"

const (
	// VersaoEstado é o formato do arquivo de linha de base.
	VersaoEstado = 1
	// PrefixoIssue identifica issues abertas pelo vigia.
	PrefixoIssue = "[vigia-upstream]"
	// TituloIssuePadrao é o título usado ao abrir uma issue de mudança.
	TituloIssuePadrao = PrefixoIssue + " Mudanças detectadas no upstream"
)

// Estado é a linha de base persistida entre execuções do vigia.
type Estado struct {
	Versao int               `json:"versao"`
	Fontes map[string]string `json:"fontes"`
}

// EstadoNovo devolve um estado vazio no formato corrente.
func EstadoNovo() Estado {
	return Estado{Versao: VersaoEstado, Fontes: map[string]string{}}
}

// Mudanca descreve uma diferença entre a linha de base e a coleta atual.
type Mudanca struct {
	Chave        string `json:"chave"`
	Tipo         string `json:"tipo"`
	HashAnterior string `json:"hash_anterior,omitempty"`
	HashAtual    string `json:"hash_atual,omitempty"`
}

// Fonte coleta assinaturas estáveis (chave → hash) de um upstream.
type Fonte interface {
	Nome() string
	Coletar(ctx context.Context) (map[string]string, error)
}

// Opcoes controla uma execução do vigia.
type Opcoes struct {
	EstadoPath   string
	Fontes       []Fonte
	ClienteIssue *ClienteIssue
	AbrirIssue   bool
	GravarEstado bool
	TituloIssue  string
}

// Resultado resume o que o vigia observou em uma execução.
type Resultado struct {
	Estado        Estado
	Mudancas      []Mudanca
	Baseline      bool
	EstadoGravado bool
	IssueNumero   int
	IssueCriada   bool
}
