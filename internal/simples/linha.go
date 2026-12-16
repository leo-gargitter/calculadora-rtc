package simples

import (
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

type valoresPar struct {
	valores  parAliquotas
	textoIBS string
	textoCBS string
	temIBS   bool
	temCBS   bool
}

type anexoLinha struct {
	com *valoresPar
	sem *valoresPar
}

type linhaAliquotas struct {
	fatorR      *bool
	impedimento bool
	anexos      map[string]*anexoLinha
}

func linhaVazia() *linhaAliquotas {
	return &linhaAliquotas{anexos: map[string]*anexoLinha{}}
}

func (l *linhaAliquotas) anexo(nome string) *anexoLinha {
	if l == nil {
		return nil
	}
	return l.anexos[nome]
}

func anexoComISS(nome string) bool {
	return nome == "III" || nome == "IV" || nome == "V"
}

func textoDecimal(d *tributo.Decimal) string {
	if d == nil {
		return ""
	}
	return d.String()
}

func parZero() *valoresPar {
	z := tributo.Decimal{}
	z, _ = tributo.Parse("0")
	zc := z
	return &valoresPar{
		valores:  parAliquotas{pIBS: &z, pCBS: &zc},
		textoIBS: "0",
		textoCBS: "0",
		temIBS:   true,
		temCBS:   true,
	}
}

func novoPar(pCBS, pIBS *tributo.Decimal) *valoresPar {
	if pCBS == nil && pIBS == nil {
		return nil
	}
	return &valoresPar{
		valores:  parAliquotas{pCBS: pCBS, pIBS: pIBS},
		textoCBS: textoDecimal(pCBS),
		textoIBS: textoDecimal(pIBS),
		temCBS:   pCBS != nil,
		temIBS:   pIBS != nil,
	}
}

// validarAliquotaTexto valida o formato 3v34 e devolve o decimal.
func validarAliquotaTexto(valor string) (tributo.Decimal, string, bool) {
	texto := strings.TrimSpace(valor)
	if formatoAliquota(texto) {
		d, err := tributo.Parse(texto)
		if err == nil {
			return d, "", true
		}
	}
	if strings.HasPrefix(texto, "-") && formatoAliquota(texto[1:]) {
		return tributo.Decimal{}, "negativo", false
	}
	return tributo.Decimal{}, "invalido", false
}

func formatoAliquota(texto string) bool {
	if texto == "" {
		return false
	}
	partes := strings.Split(texto, ".")
	if len(partes) > 2 {
		return false
	}
	inteiro := partes[0]
	if len(inteiro) < 1 || len(inteiro) > 3 || !somenteDigitosASCII(inteiro) {
		return false
	}
	if len(partes) == 2 {
		if len(partes[1]) < 1 || len(partes[1]) > 34 || !somenteDigitosASCII(partes[1]) {
			return false
		}
	}
	return true
}

func formatoValor(texto string) bool {
	if texto == "" {
		return false
	}
	partes := strings.Split(texto, ".")
	if len(partes) > 2 {
		return false
	}
	inteiro := partes[0]
	if len(inteiro) < 1 || len(inteiro) > 13 || !somenteDigitosASCII(inteiro) {
		return false
	}
	if len(partes) == 2 {
		if len(partes[1]) < 1 || len(partes[1]) > 2 || !somenteDigitosASCII(partes[1]) {
			return false
		}
	}
	return true
}

func somenteDigitosASCII(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func validarValorMonetario(valor, campo string, codigoAusente, codigoInvalido int, itens *coletorItem) (tributo.Decimal, bool) {
	if strings.TrimSpace(valor) == "" {
		itens.adicionarErro(codigoAusente, campo, "O campo é obrigatório e não foi informado.")
		return tributo.Decimal{}, false
	}
	texto := strings.TrimSpace(valor)
	if formatoValor(texto) {
		d, err := tributo.Parse(texto)
		if err == nil {
			return d, true
		}
	}
	if strings.HasPrefix(texto, "-") && formatoValor(texto[1:]) {
		itens.adicionarErro(codigoInvalido, campo,
			"O valor não pode ser negativo, recebido: '"+valor+"'.")
	} else {
		itens.adicionarErro(codigoInvalido, campo,
			"O valor não é um número decimal válido, recebido: '"+valor+"'. Informe até 13 dígitos inteiros e até 2 casas decimais, sem notação científica (ex.: 1000.00).")
	}
	return tributo.Decimal{}, false
}

const descricaoFormatoAliquota = "até 3 dígitos inteiros e até 34 casas decimais, sem notação científica (ex.: 1.6839)"

func validarAliquotaItem(valor string, exigida bool, campo string, codigoAusente, codigoInvalido int, itens *coletorItem) *tributo.Decimal {
	if strings.TrimSpace(valor) == "" {
		if exigida {
			itens.adicionarErro(codigoAusente, campo,
				"A alíquota é exigida para o cálculo do item e não foi informada.")
		}
		return nil
	}
	d, motivo, ok := validarAliquotaTexto(valor)
	if ok {
		return &d
	}
	if motivo == "negativo" {
		itens.adicionarErro(codigoInvalido, campo,
			"O valor não pode ser negativo, recebido: '"+valor+"'.")
	} else {
		itens.adicionarErro(codigoInvalido, campo,
			"O valor não é um número decimal válido, recebido: '"+valor+"'. Informe "+descricaoFormatoAliquota+".")
	}
	return nil
}

// construirLinha valida e converte aliquotasEfetivas; erros são globais.
func construirLinha(aliquotas *AliquotasEfetivas, erros *errosGlobais) *linhaAliquotas {
	if aliquotas == nil {
		*erros = append(*erros, ocorrencia{
			codigo:  39,
			campo:   "aliquotasEfetivas",
			detalhe: "A linha de alíquotas efetivas do contribuinte (aliquotasEfetivas) é obrigatória no cálculo não assistido quando o regime calcula tributos.",
		})
		return nil
	}
	linha := linhaVazia()
	linha.fatorR = aliquotas.FatorR
	if aliquotas.ImpedimentoSublimite != nil {
		linha.impedimento = *aliquotas.ImpedimentoSublimite
	}
	converterPar := func(pCBSS, pIBSS, caminho string) *valoresPar {
		var pCBS, pIBS *tributo.Decimal
		if strings.TrimSpace(pCBSS) != "" {
			d, motivo, ok := validarAliquotaTexto(pCBSS)
			if !ok {
				detalhe := "O valor não é um número decimal válido, recebido: '" + pCBSS + "'. Informe " + descricaoFormatoAliquota + "."
				if motivo == "negativo" {
					detalhe = "O valor não pode ser negativo, recebido: '" + pCBSS + "'."
				}
				*erros = append(*erros, ocorrencia{codigo: 5, pointer: "#/aliquotasEfetivas/" + caminho + "/pCBSSN", detalhe: detalhe})
			} else {
				pCBS = &d
			}
		}
		if strings.TrimSpace(pIBSS) != "" {
			d, motivo, ok := validarAliquotaTexto(pIBSS)
			if !ok {
				detalhe := "O valor não é um número decimal válido, recebido: '" + pIBSS + "'. Informe " + descricaoFormatoAliquota + "."
				if motivo == "negativo" {
					detalhe = "O valor não pode ser negativo, recebido: '" + pIBSS + "'."
				}
				*erros = append(*erros, ocorrencia{codigo: 7, pointer: "#/aliquotasEfetivas/" + caminho + "/pIBSSN", detalhe: detalhe})
			} else {
				pIBS = &d
			}
		}
		return novoPar(pCBS, pIBS)
	}
	if aliquotas.AnexoI != nil {
		linha.anexos["I"] = &anexoLinha{com: converterPar(aliquotas.AnexoI.PCBSSN, aliquotas.AnexoI.PIBSSN, "anexoI")}
	}
	if aliquotas.AnexoII != nil {
		linha.anexos["II"] = &anexoLinha{com: converterPar(aliquotas.AnexoII.PCBSSN, aliquotas.AnexoII.PIBSSN, "anexoII")}
	}
	converterComISS := func(nome string, a *AnexoComIss) {
		if a == nil {
			return
		}
		al := &anexoLinha{com: converterPar(a.PCBSSN, a.PIBSSN, "anexo"+nome)}
		if a.SemRedistribuicaoISS != nil &&
			(strings.TrimSpace(a.SemRedistribuicaoISS.PCBSSN) != "" || strings.TrimSpace(a.SemRedistribuicaoISS.PIBSSN) != "") {
			al.sem = converterPar(a.SemRedistribuicaoISS.PCBSSN, a.SemRedistribuicaoISS.PIBSSN, "anexo"+nome+"/semRedistribuicaoISS")
		}
		linha.anexos[nome] = al
	}
	converterComISS("III", aliquotas.AnexoIII)
	converterComISS("IV", aliquotas.AnexoIV)
	converterComISS("V", aliquotas.AnexoV)
	return linha
}
