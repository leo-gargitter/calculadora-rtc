package tributo

import (
	"strings"

	"github.com/shopspring/decimal"
)

// Inteiro cria um decimal de escala zero a partir de um inteiro.
func Inteiro(valor int64) Decimal {
	return Decimal{valor: decimal.NewFromInt(valor), escala: 0}
}

// ValorOuZero devolve o decimal apontado ou zero de escala zero quando o
// ponteiro é nil.
func ValorOuZero(valor *Decimal) Decimal {
	if valor == nil {
		return Decimal{}
	}
	return *valor
}

// ParseOuZero interpreta um texto decimal e devolve zero de escala zero quando
// o texto é inválido.
func ParseOuZero(texto string) Decimal {
	d, err := Parse(texto)
	if err != nil {
		return Decimal{}
	}
	return d
}

// FormatarMoeda apresenta o valor arredondado para o tipo fiscal TC 13/02
// (duas casas, HALF_EVEN) sem separador de milhar.
func (d Decimal) FormatarMoeda() string {
	return d.ArredondarValorFiscal().String()
}

// FormatarMoedaBR apresenta o valor no padrão pt-BR (milhar com ponto e
// decimal com vírgula), arredondado para duas casas HALF_EVEN.
func (d Decimal) FormatarMoedaBR() string {
	texto := d.ArredondarValorFiscal().String()
	partes := strings.SplitN(texto, ".", 2)
	inteiro := partes[0]
	negativo := strings.HasPrefix(inteiro, "-")
	if negativo {
		inteiro = inteiro[1:]
	}
	var grupos []string
	for len(inteiro) > 3 {
		grupos = append([]string{inteiro[len(inteiro)-3:]}, grupos...)
		inteiro = inteiro[:len(inteiro)-3]
	}
	grupos = append([]string{inteiro}, grupos...)
	resultado := strings.Join(grupos, ".")
	if negativo {
		resultado = "-" + resultado
	}
	if len(partes) == 2 {
		resultado += "," + partes[1]
	}
	return resultado
}

// FormatarPercentualBR reproduz o DecimalFormat "#,##0.00##" (pt-BR) usado na
// memória de cálculo: de 2 a 4 casas decimais, HALF_EVEN, sem zeros
// excedentes à direita.
func (d Decimal) FormatarPercentualBR() string {
	texto := d.ArredondarAliquotaPublicada().String()
	partes := strings.SplitN(texto, ".", 2)
	inteiro := partes[0]
	fracao := ""
	if len(partes) == 2 {
		fracao = partes[1]
	}
	for len(fracao) > 2 && strings.HasSuffix(fracao, "0") {
		fracao = fracao[:len(fracao)-1]
	}
	for len(fracao) < 2 {
		fracao += "0"
	}
	return inteiro + "," + fracao
}
