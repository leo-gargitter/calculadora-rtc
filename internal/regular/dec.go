package regular

import (
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

func decZero() tributo.Decimal {
	d, err := tributo.DeInteiro(0, 0)
	if err != nil {
		panic(err)
	}
	return d
}

func decInteiro(v int64) tributo.Decimal {
	d, err := tributo.DeInteiro(v, 0)
	if err != nil {
		panic(err)
	}
	return d
}

func decTexto(texto string) (tributo.Decimal, error) {
	return tributo.Parse(strings.TrimSpace(texto))
}

func decTextoOuZero(texto string) tributo.Decimal {
	d, err := decTexto(texto)
	if err != nil {
		return decZero()
	}
	return d
}

func ptrDec(d tributo.Decimal) *tributo.Decimal {
	return &d
}

func decValor(v *tributo.Decimal) tributo.Decimal {
	if v == nil {
		return decZero()
	}
	return *v
}

func round2(d tributo.Decimal) tributo.Decimal {
	return d.Arredondar(2)
}

func round4(d tributo.Decimal) tributo.Decimal {
	return d.Arredondar(4)
}

func pctParaFracao(d tributo.Decimal) tributo.Decimal {
	return d.PercentualParaFracao()
}

func fracaoParaPct(d tributo.Decimal) tributo.Decimal {
	return d.FracaoParaPercentual()
}

// publicarAliquota recebe uma fração, leva a pontos percentuais, arredonda
// HALF_EVEN para 4 casas e devolve novamente como fração.
func publicarAliquota(fracao tributo.Decimal) tributo.Decimal {
	return fracao.FracaoParaPercentual().Arredondar(4).PercentualParaFracao()
}

func fmtMoeda(d tributo.Decimal) string {
	return d.Arredondar(2).String()
}

func fmtMoedaPtr(d *tributo.Decimal) string {
	return fmtMoeda(decValor(d))
}

func fmtAliquota(d tributo.Decimal) string {
	return d.FormatarAliquota()
}

func fmtAliquotaPtr(d *tributo.Decimal) string {
	return fmtAliquota(decValor(d))
}

func fmtQuantidade(d tributo.Decimal) string {
	return d.FormatarQuantidade()
}

func fmtMoedaBR(d tributo.Decimal) string {
	texto := d.Arredondar(2).String()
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

func fmtPercentualBR(d tributo.Decimal) string {
	texto := d.Arredondar(4).String()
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
