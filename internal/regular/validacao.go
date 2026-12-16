package regular

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

type violacaoValidacao struct {
	codigo     string
	titulo     string
	campo      string
	detalhe    string
	indiceItem *int
}

var titulosValidacao = map[string]string{
	"VAL-000": "Erro de validação não categorizado",
	"VAL-001": "Campo obrigatório não informado",
	"VAL-002": "Campo obrigatório em branco",
	"VAL-003": "Lista ou campo não pode estar vazio",
	"VAL-004": "Tamanho fora do intervalo permitido",
	"VAL-005": "Valor abaixo do mínimo permitido",
	"VAL-006": "Valor acima do máximo permitido",
	"VAL-007": "Valor decimal abaixo do mínimo permitido",
	"VAL-008": "Valor decimal acima do máximo permitido",
	"VAL-009": "Formato inválido",
	"VAL-010": "Quantidade de dígitos inválida",
	"VAL-011": "E-mail inválido",
	"VAL-012": "Valor deve ser positivo",
	"VAL-013": "Valor deve ser positivo ou zero",
	"VAL-014": "Condição não atendida",
	"VAL-015": "Condição atendida indevidamente",
}

func novaViolacao(codigo, campo, detalhe string) violacaoValidacao {
	return violacaoValidacao{codigo: codigo, titulo: titulosValidacao[codigo], campo: campo, detalhe: detalhe}
}

func pontoSimples(campo string) string {
	return "#/" + strings.ReplaceAll(campo, ".", "/")
}

func detalheCampo(campo, mensagem string, recebido *string) string {
	if recebido != nil {
		return fmt.Sprintf("Campo '%s' %s, recebido: '%s'", campo, mensagem, *recebido)
	}
	return fmt.Sprintf("Campo '%s' %s", campo, mensagem)
}

func textoRecebido(v string) *string { return &v }

func validarObrigatorio(v string, presente bool, campo string, out *[]violacaoValidacao) {
	if !presente {
		*out = append(*out, novaViolacao("VAL-001", campo, detalheCampo(campo, "must not be null", nil)))
		return
	}
	if strings.TrimSpace(v) == "" {
		*out = append(*out, novaViolacao("VAL-002", campo, detalheCampo(campo, "must not be blank", textoRecebido(v))))
	}
}

func validarTextoNumerico(v, campo string, tam int, out *[]violacaoValidacao) {
	if v == "" {
		*out = append(*out, novaViolacao("VAL-001", campo, detalheCampo(campo, "must not be null", nil)))
		return
	}
	if len(v) != tam {
		msg := fmt.Sprintf("size must be between %d and %d", tam, tam)
		*out = append(*out, novaViolacao("VAL-004", campo, detalheCampo(campo, msg, textoRecebido(v))))
	}
	if !somenteDigitosTexto(v) {
		*out = append(*out, novaViolacao("VAL-009", campo, detalheCampo(campo, "must match \"\\d+\"", textoRecebido(v))))
	}
}

func somenteDigitosTexto(v string) bool {
	if v == "" {
		return false
	}
	for i := 0; i < len(v); i++ {
		if v[i] < '0' || v[i] > '9' {
			return false
		}
	}
	return true
}

func contarDigitosDecimal(texto string) (int, int, bool) {
	t := strings.TrimSpace(texto)
	if t == "" {
		return 0, 0, false
	}
	if strings.HasPrefix(t, "-") || strings.HasPrefix(t, "+") {
		t = t[1:]
	}
	if strings.ContainsAny(t, "eE") {
		return 0, 0, false
	}
	partes := strings.Split(t, ".")
	if len(partes) > 2 {
		return 0, 0, false
	}
	inteiro := partes[0]
	fracao := ""
	if len(partes) == 2 {
		fracao = partes[1]
	}
	if !somenteDigitosTexto(inteiro) || (len(partes) == 2 && fracao != "" && !somenteDigitosTexto(fracao)) || (len(partes) == 2 && fracao == "") {
		return 0, 0, false
	}
	return len(inteiro), len(fracao), true
}

func validarDecimalOpcional(t *TextoDecimal, campo string, digitosInt, digitosFrac int, positivoOuZero bool, max *string, out *[]violacaoValidacao) {
	if t == nil {
		return
	}
	texto := strings.TrimSpace(string(*t))
	if texto == "" {
		*out = append(*out, novaViolacao("VAL-000", campo, detalheCampo(campo, "valor decimal inválido", textoRecebido(texto))))
		return
	}
	di, df, ok := contarDigitosDecimal(texto)
	if !ok {
		*out = append(*out, novaViolacao("VAL-010", campo, detalheCampo(campo, fmt.Sprintf("numeric value out of bounds (<%d digits>.<%d digits> expected)", digitosInt, digitosFrac), textoRecebido(texto))))
		return
	}
	d, err := tributo.Parse(texto)
	if err != nil {
		*out = append(*out, novaViolacao("VAL-000", campo, detalheCampo(campo, "valor decimal inválido", textoRecebido(texto))))
		return
	}
	if positivoOuZero && d.Sinal() < 0 {
		*out = append(*out, novaViolacao("VAL-013", campo, detalheCampo(campo, "must be greater than or equal to 0", textoRecebido(texto))))
	}
	if di > digitosInt || df > digitosFrac {
		msg := fmt.Sprintf("numeric value out of bounds (<%d digits>.<%d digits> expected)", digitosInt, digitosFrac)
		*out = append(*out, novaViolacao("VAL-010", campo, detalheCampo(campo, msg, textoRecebido(texto))))
	}
	if max != nil {
		limite, errL := tributo.Parse(*max)
		if errL == nil && d.Cmp(limite) > 0 {
			*out = append(*out, novaViolacao("VAL-008", campo, detalheCampo(campo, "must be less than or equal to "+*max, textoRecebido(texto))))
		}
	}
}

func validarItemBean(item *ItemEntrada, out *[]violacaoValidacao) {
	if item.Numero == nil {
		*out = append(*out, novaViolacao("VAL-001", "numero", detalheCampo("numero", "must not be null", nil)))
	} else {
		if *item.Numero < 1 {
			*out = append(*out, novaViolacao("VAL-005", "numero", detalheCampo("numero", "must be greater than or equal to 1", textoRecebido(fmt.Sprintf("%d", *item.Numero)))))
		}
		if *item.Numero > 9999999 {
			*out = append(*out, novaViolacao("VAL-006", "numero", detalheCampo("numero", "must be less than or equal to 9999999", textoRecebido(fmt.Sprintf("%d", *item.Numero)))))
		}
	}
	validarTextoNumerico(strings.TrimSpace(item.CST), "cst", 3, out)
	validarTextoNumerico(strings.TrimSpace(item.CClassTrib), "cClassTrib", 6, out)
	validarDecimalOpcional(item.BaseCalculo, "baseCalculo", 13, 2, true, nil, out)
	validarDecimalOpcional(item.Quantidade, "quantidade", 11, 4, false, nil, out)
	if item.ImpostoSeletivo != nil {
		is := item.ImpostoSeletivo
		validarTextoNumerico(strings.TrimSpace(is.CST), "impostoSeletivo.cst", 3, out)
		validarTextoNumerico(strings.TrimSpace(is.CClassTrib), "impostoSeletivo.cClassTrib", 6, out)
		if is.BaseCalculo == nil {
			*out = append(*out, novaViolacao("VAL-001", "impostoSeletivo.baseCalculo", detalheCampo("impostoSeletivo.baseCalculo", "must not be null", nil)))
		} else {
			validarDecimalOpcional(is.BaseCalculo, "impostoSeletivo.baseCalculo", 13, 2, true, nil, out)
		}
		validarDecimalOpcional(is.Quantidade, "impostoSeletivo.quantidade", 11, 4, true, nil, out)
		validarDecimalOpcional(is.ImpostoInformado, "impostoSeletivo.impostoInformado", 13, 2, true, nil, out)
	}
	if item.TributacaoRegular != nil {
		tr := item.TributacaoRegular
		validarTextoNumerico(strings.TrimSpace(tr.CST), "tributacaoRegular.cst", 3, out)
		validarTextoNumerico(strings.TrimSpace(tr.CClassTrib), "tributacaoRegular.cClassTrib", 6, out)
	}
	if item.AliquotasNominais != nil {
		a := item.AliquotasNominais
		cem := "100.00"
		if a.CBS != nil {
			validarDecimalOpcional(a.CBS, "aliquotasNominais.cbs", 3, 4, true, &cem, out)
		}
		if a.IBSEstadual != nil {
			validarDecimalOpcional(a.IBSEstadual, "aliquotasNominais.ibsEstadual", 3, 4, true, &cem, out)
		}
		if a.IBSMunicipal != nil {
			validarDecimalOpcional(a.IBSMunicipal, "aliquotasNominais.ibsMunicipal", 3, 4, true, &cem, out)
		}
		if a.ImpostoSeletivo != nil {
			if a.ImpostoSeletivo.AdValorem != nil {
				validarDecimalOpcional(a.ImpostoSeletivo.AdValorem, "aliquotasNominais.impostoSeletivo.adValorem", 3, 4, true, &cem, out)
			}
			if a.ImpostoSeletivo.AdRem != nil {
				validarDecimalOpcional(a.ImpostoSeletivo.AdRem, "aliquotasNominais.impostoSeletivo.adRem", 13, 4, true, nil, out)
			}
		}
	}
}

func validarBeanOperacao(op *OperacaoEntrada, validarItens bool) []violacaoValidacao {
	var out []violacaoValidacao
	validarObrigatorio(op.ID, op.ID != "" || op.idPresente, "id", &out)
	validarObrigatorio(op.Versao, op.Versao != "" || op.versaoPresente, "versao", &out)
	if op.Municipio == nil {
		out = append(out, novaViolacao("VAL-001", "municipio", detalheCampo("municipio", "must not be null", nil)))
	} else {
		v := fmt.Sprintf("%d", *op.Municipio)
		if *op.Municipio < 0 {
			out = append(out, novaViolacao("VAL-005", "municipio", detalheCampo("municipio", "must be greater than or equal to 0", textoRecebido(v))))
		}
		if *op.Municipio > 9999999 {
			out = append(out, novaViolacao("VAL-006", "municipio", detalheCampo("municipio", "must be less than or equal to 9999999", textoRecebido(v))))
		}
	}
	if op.UF != "" && len(op.UF) != 2 {
		out = append(out, novaViolacao("VAL-004", "uf", detalheCampo("uf", "size must be between 2 and 2", textoRecebido(op.UF))))
	}
	if op.TpDoc != nil {
		v := fmt.Sprintf("%d", *op.TpDoc)
		if *op.TpDoc < 1 {
			out = append(out, novaViolacao("VAL-005", "tpDoc", detalheCampo("tpDoc", "must be greater than or equal to 1", textoRecebido(v))))
		}
		if *op.TpDoc > 999 {
			out = append(out, novaViolacao("VAL-006", "tpDoc", detalheCampo("tpDoc", "must be less than or equal to 999", textoRecebido(v))))
		}
	}
	if len(op.Itens) == 0 {
		out = append(out, novaViolacao("VAL-003", "itens", detalheCampo("itens", "must not be empty", nil)))
	}
	if op.GCompraGov != nil && op.GCompraGov.TpEnteGov == nil {
		out = append(out, novaViolacao("VAL-001", "gCompraGov.tpEnteGov", detalheCampo("gCompraGov.tpEnteGov", "must not be null", nil)))
	}
	if validarItens {
		for i := range op.Itens {
			inicio := len(out)
			validarItemBean(&op.Itens[i], &out)
			for j := inicio; j < len(out); j++ {
				indice := i
				out[j].indiceItem = &indice
			}
		}
	}
	return out
}

func (v violacaoValidacao) campoRegime() string {
	if v.indiceItem != nil {
		return fmt.Sprintf("itens[%d].%s", *v.indiceItem, v.campo)
	}
	return v.campo
}

func detalheValidacaoRegime(vs []violacaoValidacao) string {
	var b strings.Builder
	b.WriteString("Um ou mais campos são inválidos - ")
	for _, v := range vs {
		msg := v.detalhe
		prefixo := fmt.Sprintf("Campo '%s' ", v.campo)
		msg = strings.TrimPrefix(msg, prefixo)
		b.WriteString(fmt.Sprintf("[%s: %s] ", v.campoRegime(), msg))
	}
	return b.String()
}

func erroValidacaoRegime(vs []violacaoValidacao) *Erro {
	status := statusPorCodigo("REG-024")
	return &Erro{
		Codigo:     "REG-024",
		Mensagem:   "Campos inválidos.",
		Detalhes:   []string{detalheValidacaoRegime(vs)},
		StatusCode: status,
		Estado:     "INCONSISTENCIA_ENTRADA",
	}
}

type problemDetailErros struct {
	Type      string             `json:"type"`
	Title     string             `json:"title"`
	Status    int                `json:"status"`
	Detail    string             `json:"detail"`
	Instance  string             `json:"instance"`
	Timestamp string             `json:"timestamp"`
	Errors    []ErroDetalheSaida `json:"errors"`
}

func statusErrosObservabilidade(erros []ErroDetalheSaida) int {
	status := http.StatusUnprocessableEntity
	for _, e := range erros {
		switch statusPorCodigo(e.Code) {
		case http.StatusInternalServerError:
			return http.StatusInternalServerError
		case http.StatusNotImplemented:
			status = http.StatusNotImplemented
		}
	}
	return status
}

func respostaErrosGlobaisObservabilidade(baseURL string, erros []ErroDetalheSaida) (regime.Resultado, error) {
	status := statusErrosObservabilidade(erros)
	p := problemDetailErros{
		Type:      "about:blank",
		Title:     "Erros no processamento do cálculo",
		Status:    status,
		Detail:    fmt.Sprintf("O cálculo contém %d erro(s).", len(erros)),
		Instance:  "/api/calculadora/observabilidade/regime-geral",
		Timestamp: time.Now().UTC().Format("2006-01-02T15:04:05.999999999Z07:00"),
		Errors:    erros,
	}
	return resultadoJSON(status, p)
}

func detalhesValidacaoGlobais(baseURL string, vs []violacaoValidacao) []ErroDetalheSaida {
	out := make([]ErroDetalheSaida, 0, len(vs))
	for _, v := range vs {
		out = append(out, ErroDetalheSaida{
			Type:    fmt.Sprintf("%s/api/calculadora/observabilidade/erros?codigo=%s", strings.TrimRight(baseURL, "/"), v.codigo),
			Title:   v.titulo,
			Code:    v.codigo,
			Pointer: pontoSimples(v.campo),
			Detail:  v.detalhe,
		})
	}
	return out
}

func detalheErroGlobal(baseURL string, e *Erro) ErroDetalheSaida {
	campo, definido := camposPadrao[e.Codigo]
	if !definido {
		campo = e.Campo
	}
	pointer := "#/itens/-1"
	if campo != "" {
		pointer += "/" + campo
	}
	detalhe := strings.Join(e.Detalhes, "; ")
	if detalhe == "" {
		detalhe = e.Mensagem
	}
	titulo := e.Mensagem
	if titulo == "" {
		titulo = titulosErro[e.Codigo]
	}
	return ErroDetalheSaida{
		Type:    fmt.Sprintf("%s/api/calculadora/observabilidade/erros?codigo=%s", strings.TrimRight(baseURL, "/"), e.Codigo),
		Title:   titulo,
		Code:    e.Codigo,
		Pointer: pointer,
		Detail:  detalhe,
	}
}
