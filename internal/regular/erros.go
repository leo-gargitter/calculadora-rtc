package regular

import (
	"net/http"
)

var titulosErro = map[string]string{
	"REG-001": "NCM e NBS informadas simultaneamente",
	"REG-002": "NCM não encontrada",
	"REG-003": "NBS não encontrada",
	"REG-004": "Situação tributária não encontrada",
	"REG-005": "Classificação tributária não encontrada",
	"REG-006": "Classificação tributária não vinculada à situação tributária",
	"REG-007": "Erro de nomenclatura",
	"REG-008": "Tratamento de classificação não encontrado",
	"REG-009": "Grupo de tributação regular não informado",
	"REG-010": "Incompatibilidade com suspensão",
	"REG-011": "NCM não vinculada",
	"REG-012": "NBS não vinculada",
	"REG-013": "Dados do Imposto Seletivo não informados",
	"REG-014": "Dados do Imposto Seletivo informados indevidamente",
	"REG-015": "NCM completo não informado",
	"REG-016": "NBS completo não informado",
	"REG-018": "Município não pertencente à UF",
	"REG-019": "Município não encontrado",
	"REG-020": "UF não encontrada",
	"REG-021": "Data do fato gerador não informada",
	"REG-022": "Grupo de tributação regular informado indevidamente",
	"REG-023": "Erro genérico de validação",
	"REG-024": "Campo inválido",
	"REG-025": "Base de cálculo não informada",
	"REG-026": "Base de cálculo inconsistente",
	"REG-027": "Base de cálculo menor que a base de cálculo do Imposto Seletivo",
	"REG-028": "Tipo de documento fiscal não encontrado",
	"REG-029": "Classificação tributária não vinculada ao tipo de documento",
	"REG-030": "Nomenclatura incompatível com o tipo de documento",
	"REG-031": "Nomenclatura não permitida para o tipo de documento",
	"REG-032": "Imposto Seletivo não admitido pelo tipo de documento",
	"REG-033": "Nomenclatura obrigatória não informada",
	"REG-034": "Base de cálculo inconsistente",
	"REG-035": "Alíquota do Imposto Seletivo não informada",
	"REG-036": "Alíquotas nominais informadas indevidamente",
	"REG-037": "Alíquotas nominais não informadas",
	"REG-038": "Tipo de documento fiscal não tratado",
	"REG-090": "Operação não implementada",
	"REG-099": "Erro interno do sistema",
	"CAL-001": "Alíquota não encontrada",
	"CAL-002": "Alíquota padrão não encontrada",
	"CAL-003": "Alíquota de referência não encontrada",
	"CAL-004": "Alíquota ad rem não encontrada",
	"CAL-005": "Alíquota negativa",
	"CAL-006": "Tipo de alíquota desconhecido",
	"CAL-007": "Classificação tributária em desenvolvimento",
	"CAL-008": "Erro no avaliador de expressão aritmética",
	"CAL-009": "Tratamento tributário não encontrado",
	"CAL-010": "Percentual de redução não encontrado",
	"CAL-011": "Fundamentação não encontrada",
	"CAL-012": "Tributo/situação tributária não encontrado",
	"CAL-999": "Erro interno do sistema",
}

var camposPadrao = map[string]string{
	"REG-001": "",
	"REG-002": "ncm",
	"REG-003": "nbs",
	"REG-004": "cst",
	"REG-005": "cClassTrib",
	"REG-006": "cClassTrib",
	"REG-007": "ncm",
	"REG-008": "cClassTrib",
	"REG-009": "tributacaoRegular",
	"REG-010": "tributacaoRegular/cClassTrib",
	"REG-011": "ncm",
	"REG-012": "nbs",
	"REG-013": "impostoSeletivo",
	"REG-014": "impostoSeletivo",
	"REG-015": "ncm",
	"REG-016": "nbs",
	"REG-018": "",
	"REG-019": "",
	"REG-020": "",
	"REG-021": "",
	"REG-022": "tributacaoRegular",
	"REG-023": "",
	"REG-024": "",
	"REG-025": "baseCalculo",
	"REG-026": "baseCalculo",
	"REG-027": "baseCalculo",
	"REG-028": "tpDoc",
	"REG-029": "cClassTrib",
	"REG-030": "",
	"REG-031": "",
	"REG-032": "impostoSeletivo",
	"REG-033": "",
	"REG-034": "baseCalculo",
	"REG-035": "aliquotasNominais/impostoSeletivo",
	"REG-036": "aliquotasNominais",
	"REG-037": "aliquotasNominais",
	"REG-038": "tpDoc",
	"REG-090": "",
	"REG-099": "",
	"CAL-007": "cClassTrib",
}

func statusPorCodigo(codigo string) int {
	switch codigo {
	case "REG-002", "REG-003", "REG-004", "REG-005", "REG-008", "REG-019", "REG-020",
		"CAL-001", "CAL-002", "CAL-003", "CAL-004", "CAL-009", "CAL-010", "CAL-011", "CAL-012":
		return http.StatusNotFound
	case "REG-021":
		return http.StatusBadRequest
	case "REG-099", "CAL-999":
		return http.StatusInternalServerError
	default:
		return http.StatusUnprocessableEntity
	}
}

// Erro representa uma falha de negócio do regime regular com código estável.
type Erro struct {
	Codigo     string
	Mensagem   string
	Detalhes   []string
	Campo      string
	StatusCode int
	Estado     string
}

func (e *Erro) Error() string {
	if e == nil {
		return ""
	}
	return e.Codigo + ": " + e.Mensagem
}

func (e *Erro) StatusHTTP() int {
	if e == nil {
		return http.StatusInternalServerError
	}
	if e.StatusCode != 0 {
		return e.StatusCode
	}
	return http.StatusUnprocessableEntity
}

func (e *Erro) CodigoErro() string {
	if e == nil {
		return "REG-099"
	}
	return e.Codigo
}

func (e *Erro) MensagemErro() string {
	if e == nil {
		return "Erro interno do sistema"
	}
	return e.Mensagem
}

func (e *Erro) DetalhesErro() []string {
	if e == nil {
		return nil
	}
	return e.Detalhes
}

func novoErro(codigo, campo, detalhe string) *Erro {
	titulo := titulosErro[codigo]
	if titulo == "" {
		titulo = "Erro de validação"
	}
	status := statusPorCodigo(codigo)
	estado := "INCONSISTENCIA_ENTRADA"
	if codigo == "CAL-007" {
		estado = "NAO_IMPLEMENTADO"
	} else if codigo == "CAL-999" || codigo == "REG-099" {
		estado = "FALHA_TECNICA"
	} else if len(codigo) >= 4 && codigo[:4] == "CAL-" {
		estado = "FALHA_TECNICA"
	}
	e := &Erro{
		Codigo:     codigo,
		Mensagem:   titulo,
		Campo:      campo,
		StatusCode: status,
		Estado:     estado,
	}
	if detalhe != "" {
		e.Detalhes = []string{detalhe}
	}
	return e
}

func erroInterno(detalhe string) *Erro {
	e := novoErro("REG-099", "", detalhe)
	e.StatusCode = http.StatusInternalServerError
	e.Estado = "FALHA_TECNICA"
	return e
}
