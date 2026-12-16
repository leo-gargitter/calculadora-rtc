package tributo

import (
	"sort"
	"strings"
)

const (
	// EscalaTC0302 é a escala do tipo decimal TC 03/02 (3 inteiros, 2 decimais).
	EscalaTC0302 = 2
	// EscalaTC1302 é a escala do tipo decimal TC 13/02 (13 inteiros, 2 decimais).
	EscalaTC1302 = 2
	// MaxInteirosTC0302 é o máximo de dígitos inteiros do tipo TC 03/02.
	MaxInteirosTC0302 = 3
	// MaxInteirosTC1302 é o máximo de dígitos inteiros do tipo TC 13/02.
	MaxInteirosTC1302 = 13
	// EscalaAliquotaPublicada é o máximo de casas decimais de alíquotas publicadas.
	EscalaAliquotaPublicada = 4
	// EscalaAliquotaMinima é o mínimo de casas decimais na apresentação de alíquotas.
	EscalaAliquotaMinima = 2
	// EscalaQuantidade é a escala de quantidades comerciais.
	EscalaQuantidade = 4
)

// ArredondarTC0302 arredonda para 2 casas com HALF_EVEN e valida o limite de
// 3 dígitos inteiros do tipo TC 03/02.
func (d Decimal) ArredondarTC0302() (Decimal, error) {
	resultado := d.Arredondar(EscalaTC0302)
	if err := resultado.validarDigitosInteiros(MaxInteirosTC0302); err != nil {
		return Decimal{}, err
	}
	return resultado, nil
}

// ArredondarTC1302 arredonda para 2 casas com HALF_EVEN e valida o limite de
// 13 dígitos inteiros do tipo TC 13/02 (valor fiscal).
func (d Decimal) ArredondarTC1302() (Decimal, error) {
	resultado := d.Arredondar(EscalaTC1302)
	if err := resultado.validarDigitosInteiros(MaxInteirosTC1302); err != nil {
		return Decimal{}, err
	}
	return resultado, nil
}

// ArredondarValorFiscal arredonda o valor para 2 casas HALF_EVEN sem validar
// os limites do tipo publicado (útil em etapas intermediárias).
func (d Decimal) ArredondarValorFiscal() Decimal {
	return d.Arredondar(EscalaTC1302)
}

// ArredondarAliquotaPublicada arredonda a alíquota em pontos percentuais uma
// vez para 4 casas com HALF_EVEN.
func (d Decimal) ArredondarAliquotaPublicada() Decimal {
	return d.Arredondar(EscalaAliquotaPublicada)
}

// FormatarTC0302 devolve o texto com exatamente 2 casas do tipo TC 03/02.
func (d Decimal) FormatarTC0302() (string, error) {
	resultado, err := d.ArredondarTC0302()
	if err != nil {
		return "", err
	}
	return resultado.String(), nil
}

// FormatarTC1302 devolve o texto com exatamente 2 casas do tipo TC 13/02.
func (d Decimal) FormatarTC1302() (string, error) {
	resultado, err := d.ArredondarTC1302()
	if err != nil {
		return "", err
	}
	return resultado.String(), nil
}

// FormatarAliquota arredonda para 4 casas e remove zeros à direita,
// preservando no mínimo 2 e no máximo 4 casas decimais.
func (d Decimal) FormatarAliquota() string {
	arredondada := d.Arredondar(EscalaAliquotaPublicada)
	texto := arredondada.String()
	inteiro, fracao, temPonto := strings.Cut(texto, ".")
	if !temPonto {
		return texto + "." + strings.Repeat("0", EscalaAliquotaMinima)
	}
	for len(fracao) > EscalaAliquotaMinima && strings.HasSuffix(fracao, "0") {
		fracao = fracao[:len(fracao)-1]
	}
	for len(fracao) < EscalaAliquotaMinima {
		fracao += "0"
	}
	return inteiro + "." + fracao
}

// FormatarQuantidade apresenta quantidades inteiras sem casas e fracionárias
// com até 4 casas.
func (d Decimal) FormatarQuantidade() string {
	if d.Igual(mustDecimal(DeInteiro(0, 0))) {
		return "0"
	}
	arredondada := d.Arredondar(EscalaQuantidade)
	if arredondada.Igual(arredondada.Truncar(0)) {
		return arredondada.Truncar(0).String()
	}
	return arredondada.String()
}

// RatearValorFiscal reparte valores exatos em parcelas de 2 casas que somam o
// total arredondado uma vez (TC 13/02). Cada parcela é truncada no centavo e os
// centavos restantes vão para as parcelas de maior resto, com empate pela menor
// posição de entrada.
func RatearValorFiscal(parcelasExatas []Decimal) ([]Decimal, error) {
	if len(parcelasExatas) == 0 {
		return nil, ErrParcelasInvalidas
	}
	totalExato, err := Zero(0)
	if err != nil {
		return nil, err
	}
	for _, parcela := range parcelasExatas {
		if parcela.Sinal() < 0 {
			return nil, ErrParcelasInvalidas
		}
		totalExato = totalExato.Somar(parcela)
	}
	total, err := totalExato.ArredondarTC1302()
	if err != nil {
		return nil, err
	}

	parcelas := make([]Decimal, len(parcelasExatas))
	restos := make([]Decimal, len(parcelasExatas))
	ordem := make([]int, len(parcelasExatas))
	distribuido, err := Zero(total.Escala())
	if err != nil {
		return nil, err
	}
	for i, exata := range parcelasExatas {
		truncada := exata.Truncar(EscalaTC1302)
		parcelas[i] = truncada
		restos[i] = exata.Subtrair(truncada)
		ordem[i] = i
		distribuido = distribuido.Somar(truncada)
	}
	sort.SliceStable(ordem, func(i, j int) bool {
		return restos[ordem[i]].Cmp(restos[ordem[j]]) > 0
	})

	cem, err := DeInteiro(100, 0)
	if err != nil {
		return nil, err
	}
	faltantesExato := total.Subtrair(distribuido).Multiplicar(cem)
	centavosFaltantes := faltantesExato.valor.IntPart()
	if centavosFaltantes < 0 {
		return nil, ErrParcelasInvalidas
	}
	centavo, err := DeTexto("0.01", 2)
	if err != nil {
		return nil, err
	}
	for k := int64(0); k < centavosFaltantes; k++ {
		posicao := ordem[int(k)%len(ordem)]
		parcelas[posicao] = parcelas[posicao].Somar(centavo).Arredondar(EscalaTC1302)
	}
	return parcelas, nil
}

func mustDecimal(d Decimal, err error) Decimal {
	if err != nil {
		panic(err)
	}
	return d
}
