package simples

import (
	"fmt"
	"net/http"
)

// Erro é o erro estruturado devolvido pelo regime Simples Nacional. O código
// usa o catálogo estável SIMPLES-0xx (o mesmo exposto pela API).
type Erro struct {
	Codigo     string
	Mensagem   string
	Detalhes   []string
	StatusCode int
}

func (e *Erro) Error() string {
	if e == nil {
		return ""
	}
	if e.Mensagem == "" {
		return e.Codigo
	}
	return e.Codigo + ": " + e.Mensagem
}

func (e *Erro) StatusHTTP() int {
	if e == nil || e.StatusCode == 0 {
		return http.StatusInternalServerError
	}
	return e.StatusCode
}

func (e *Erro) CodigoErro() string {
	if e == nil {
		return ""
	}
	return e.Codigo
}

func (e *Erro) MensagemErro() string {
	if e == nil {
		return ""
	}
	return e.Mensagem
}

func (e *Erro) DetalhesErro() []string {
	if e == nil {
		return nil
	}
	return append([]string(nil), e.Detalhes...)
}

func codigoErro(numero int) string {
	return fmt.Sprintf("SIMPLES-%03d", numero)
}

// detalheErro é o erro de um item no formato RFC 7807 usado pela resposta.
type detalheErro struct {
	Tipo    string `json:"type,omitempty"`
	Titulo  string `json:"title,omitempty"`
	Codigo  string `json:"code,omitempty"`
	Pointer string `json:"pointer,omitempty"`
	Detalhe string `json:"detail,omitempty"`
}

type ocorrencia struct {
	codigo  int
	titulo  string
	campo   string
	pointer string
	detalhe string
}

func (o ocorrencia) paraDetalhe(baseURL string) detalheErro {
	pointer := o.pointer
	if pointer == "" {
		pointer = "#/" + o.campo
	}
	return detalheErro{
		Tipo:    baseURL + "/calculadora/observabilidade/simples-nacional/erros?codigo=" + codigoErro(o.codigo),
		Titulo:  o.comTitulo().titulo,
		Codigo:  codigoErro(o.codigo),
		Pointer: pointer,
		Detalhe: o.detalhe,
	}
}

type errosGlobais []ocorrencia

func (e errosGlobais) erro() *Erro {
	if len(e) == 0 {
		return nil
	}
	primeiro := e[0]
	detalhes := make([]string, 0, len(e))
	for _, item := range e {
		pointer := item.pointer
		if pointer == "" {
			pointer = "#/" + item.campo
		}
		detalhes = append(detalhes, fmt.Sprintf("%s %s: %s", codigoErro(item.codigo), pointer, item.detalhe))
	}
	return &Erro{
		Codigo:     codigoErro(primeiro.codigo),
		Mensagem:   primeiro.detalhe,
		Detalhes:   detalhes,
		StatusCode: http.StatusUnprocessableEntity,
	}
}

var titulosErros = map[int]string{
	1:   "Base de cálculo do Simples ausente",
	2:   "Base de cálculo do Simples inválida (negativa/fora do formato)",
	3:   "Valor do Imposto Seletivo inválido (negativo/fora do formato)",
	4:   "Alíquota pCBSSN ausente",
	5:   "Alíquota pCBSSN inválida (negativa/fora do formato)",
	6:   "Alíquota pIBSSN ausente",
	7:   "Alíquota pIBSSN inválida (negativa/fora do formato)",
	10:  "Número do item ausente",
	11:  "Lista de itens vazia",
	12:  "Data do fato gerador ausente/inválida",
	13:  "Dado global obrigatório ausente",
	14:  "Tipo de documento fiscal (tpDoc) ausente",
	15:  "Tipo de documento fiscal (tpDoc) não suportado",
	16:  "Código de Regime Tributário (CRT) ausente/inválido",
	17:  "Tipo de regime do IBS/CBS (tpRegimeIBSCBS) inválido",
	18:  "tpRegimeIBSCBS incompatível com o CRT",
	19:  "Operação fora do escopo do cálculo do Simples Nacional",
	20:  "Código de Classificação Tributária (cClassTrib) ausente",
	21:  "cClassTrib desconhecido ou fora de vigência",
	22:  "cClassTrib incompatível com o tpDoc",
	23:  "Código de Atividade do Simples Nacional incompatível com cClassTrib",
	24:  "Tipo de ente governamental (tpEnteGov) inválido",
	25:  "Parametrização de compra governamental indisponível para a data",
	26:  "Parametrização do cálculo do Simples Nacional indisponível para a data",
	27:  "cClassTrib sem tratamento implementado no cálculo do Simples Nacional",
	30:  "Situação perante o Simples Nacional (opSimpNac) ausente ou inválida",
	31:  "Regime de apuração do IBS e da CBS no Simples (regApIBSCBSSN) incoerente ou inválido",
	32:  "Regime de apuração dos tributos no Simples (regApTribSN) incoerente ou inválido",
	33:  "Campo de regime não pertence ao documento",
	34:  "Número de itens não admitido pelo documento",
	35:  "Imposto Seletivo não admitido pelo documento",
	36:  "Tributação do ISSQN (tribISSQN) ausente ou inválida",
	37:  "Retenção do ISSQN (tpRetISSQN) ausente ou inválida",
	38:  "Tipo de benefício municipal (tpBM) inválido",
	39:  "Alíquotas efetivas do contribuinte (aliquotasEfetivas) ausentes",
	40:  "Fator \"r\" (fatorR) ausente",
	41:  "NCM e NBS simultâneos",
	42:  "NCM incompleto",
	43:  "NBS incompleto",
	44:  "Nomenclatura obrigatória",
	45:  "Nomenclatura incompatível com o documento",
	46:  "Nomenclatura não permitida",
	47:  "NCM não aplicável",
	48:  "NBS não aplicável",
	49:  "NCM desconhecido",
	50:  "NBS desconhecido",
	51:  "Formato de nomenclatura inválido",
	999: "Falha técnica no cálculo do item",
}

func (o ocorrencia) comTitulo() ocorrencia {
	if o.titulo == "" {
		o.titulo = titulosErros[o.codigo]
		if o.titulo == "" {
			o.titulo = "Erro de validação"
		}
	}
	return o
}
