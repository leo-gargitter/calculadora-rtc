// Package diferencial implementa o harness diferencial Go x Java do
// calculadora-rtc: carrega o corpus curado, gera um corpus sintético a partir
// do catálogo oficial, executa os dois lados e produz relatório sem payload.
package diferencial

import (
	"encoding/json"
	"time"
)

const (
	// OrigemCurado identifica um caso gravado a partir do oráculo Java.
	OrigemCurado = "curado"
	// OrigemGerado identifica um caso sintético gerado a partir do catálogo.
	OrigemGerado = "gerado"

	RegimeRegular = "regular"
	RegimeSimples = "simples"

	FonteFixture = "fixture"
	FonteOraculo = "oraculo"
	FonteNenhuma = "nenhuma"
)

// Dimensoes registra os eixos combinados pelo corpus gerado:
// NCM x NBS x cClassTrib x ente x competência x regime.
type Dimensoes struct {
	NCM         string `json:"ncm,omitempty"`
	NBS         string `json:"nbs,omitempty"`
	CClassTrib  string `json:"cClassTrib,omitempty"`
	Ente        string `json:"ente,omitempty"`
	Competencia string `json:"competencia,omitempty"`
	Regime      string `json:"regime,omitempty"`
}

// Caso é uma unidade do corpus diferencial. Requisicao e Resposta são JSON
// literais; Resposta só vem preenchida no corpus curado.
type Caso struct {
	Nome       string            `json:"nome"`
	Origem     string            `json:"origem,omitempty"`
	Regime     string            `json:"regime,omitempty"`
	Metodo     string            `json:"metodo,omitempty"`
	Caminho    string            `json:"caminho,omitempty"`
	Operacao   string            `json:"operacao,omitempty"`
	Parametros map[string]string `json:"parametros,omitempty"`
	Requisicao json.RawMessage   `json:"requisicao,omitempty"`
	Resposta   json.RawMessage   `json:"resposta,omitempty"`
	Dimensoes  *Dimensoes        `json:"dimensoes,omitempty"`
}

// Resposta é o resultado de uma chamada HTTP de cálculo.
type Resposta struct {
	Status int
	Corpo  []byte
}

// Diferenca descreve a primeira divergência encontrada na comparação. O
// relatório não carrega corpos nem valores sensíveis.
type Diferenca struct {
	Caminho string `json:"caminho"`
	Motivo  string `json:"motivo"`
}

// ResultadoCaso registra o desfecho de um caso executado.
type ResultadoCaso struct {
	Nome           string     `json:"nome"`
	Origem         string     `json:"origem"`
	Regime         string     `json:"regime"`
	Operacao       string     `json:"operacao,omitempty"`
	Fonte          string     `json:"fonte"`
	StatusGo       int        `json:"statusGo,omitempty"`
	StatusEsperado int        `json:"statusEsperado,omitempty"`
	Igual          bool       `json:"igual"`
	Ignorado       bool       `json:"ignorado,omitempty"`
	MotivoIgnorado string     `json:"motivoIgnorado,omitempty"`
	Diferenca      *Diferenca `json:"diferenca,omitempty"`
	HashGo         string     `json:"hashGo,omitempty"`
	HashEsperado   string     `json:"hashEsperado,omitempty"`
}

// ResumoAgrupado agrupa contagens por regime ou fonte.
type ResumoAgrupado struct {
	Chave       string `json:"chave"`
	Total       int    `json:"total"`
	Iguais      int    `json:"iguais"`
	Divergentes int    `json:"divergentes"`
	Ignorados   int    `json:"ignorados"`
}

// Relatorio é o resultado consolidado de uma execução do harness.
type Relatorio struct {
	GeradoEm       string           `json:"geradoEm"`
	CatalogoVersao string           `json:"catalogoVersao,omitempty"`
	Total          int              `json:"total"`
	Iguais         int              `json:"iguais"`
	Divergentes    int              `json:"divergentes"`
	Ignorados      int              `json:"ignorados"`
	Truncado       bool             `json:"truncado,omitempty"`
	PorRegime      []ResumoAgrupado `json:"porRegime"`
	PorFonte       []ResumoAgrupado `json:"porFonte"`
	Divergencias   []ResultadoCaso  `json:"divergencias"`
}

// OpcoesGeracao controla o tamanho e os eixos do corpus gerado.
type OpcoesGeracao struct {
	MaxCasos          int
	LimitePorDimensao int
	Competencias      []string
}

// OpcoesRunner controla a execução contra fixture e/ou oráculo Java.
type OpcoesRunner struct {
	URLRegular      string
	URLSimples      string
	Cliente         HTTPCliente
	Agora           func() time.Time
	MaxDivergencias int
}
