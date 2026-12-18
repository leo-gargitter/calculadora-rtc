package tributo

import "errors"

var (
	ErrEscalaInvalida        = errors.New("tributo: escala decimal inválida")
	ErrDecimalInvalido       = errors.New("tributo: decimal inválido")
	ErrDivisaoPorZero        = errors.New("tributo: divisão por zero")
	ErrValorForaDoLimite     = errors.New("tributo: valor fora do limite do tipo")
	ErrCompetenciaInvalida   = errors.New("tributo: competência inválida")
	ErrVigenciaInvalida      = errors.New("tributo: período de vigência inválido")
	ErrVigenciaAmbiguada     = errors.New("tributo: mais de um registro vigente na competência")
	ErrTributoInvalido       = errors.New("tributo: tributo inválido")
	ErrAliquotaNaoEncontrada = errors.New("tributo: alíquota não encontrada para a competência")
	ErrAliquotaInvalida      = errors.New("tributo: alíquota inválida")
	ErrReducaoNaoEncontrada  = errors.New("tributo: percentual de redução não encontrado para a competência")
	ErrReducaoInvalida       = errors.New("tributo: percentual de redução inválido")
	ErrBaseNegativa          = errors.New("tributo: base de cálculo negativa")
	ErrCatalogoIndisponivel  = errors.New("tributo: catálogo indisponível")
	ErrParcelasInvalidas     = errors.New("tributo: parcelas inválidas para rateio")
	ErrRelogioObrigatorio    = errors.New("tributo: relógio obrigatório")
	ErrDataInvalida          = errors.New("tributo: data inválida")
)
