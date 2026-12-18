package regular

import (
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

func decZero() tributo.Decimal {
	return tributo.Inteiro(0)
}

func decInteiro(v int64) tributo.Decimal {
	return tributo.Inteiro(v)
}

func decTexto(texto string) (tributo.Decimal, error) {
	return tributo.Parse(strings.TrimSpace(texto))
}

func decTextoOuZero(texto string) tributo.Decimal {
	return tributo.ParseOuZero(texto)
}

func decValor(v *tributo.Decimal) tributo.Decimal {
	return tributo.ValorOuZero(v)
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
	return d.FormatarMoeda()
}

func fmtAliquota(d tributo.Decimal) string {
	return d.FormatarAliquota()
}

func fmtQuantidade(d tributo.Decimal) string {
	return d.FormatarQuantidade()
}

func fmtMoedaBR(d tributo.Decimal) string {
	return d.FormatarMoedaBR()
}

func fmtPercentualBR(d tributo.Decimal) string {
	return d.FormatarPercentualBR()
}
