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
	ErrTributoDesconhecido   = errors.New("tributo: tributo desconhecido")
	ErrAliquotaNaoEncontrada = errors.New("tributo: alíquota não encontrada para a competência")
	ErrAliquotaInvalida      = errors.New("tributo: alíquota inválida")
	ErrReducaoNaoEncontrada  = errors.New("tributo: percentual de redução não encontrado para a competência")
	ErrReducaoInvalida       = errors.New("tributo: percentual de redução inválido")
	ErrBaseNegativa          = errors.New("tributo: base de cálculo negativa")
	ErrCatalogoNaoInformado  = errors.New("tributo: catálogo não informado")
	ErrParcelasInvalidas     = errors.New("tributo: parcelas inválidas para rateio")
	ErrRelogioNaoInformado   = errors.New("tributo: relógio não informado")
)
