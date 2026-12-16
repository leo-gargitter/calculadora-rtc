package tributo

import (
	"errors"
	"math/big"
	"strings"

	"github.com/shopspring/decimal"
)

// Decimal representa um número decimal exato com escala explícita.
// O valor guardado é sempre equivalente ao número arredondado (HALF_EVEN) à
// escala informada; a escala não é inferida nem descartada nas operações.
type Decimal struct {
	valor  decimal.Decimal
	escala int
}

// Zero cria o decimal zero com a escala informada.
func Zero(escala int) (Decimal, error) {
	if escala < 0 {
		return Decimal{}, ErrEscalaInvalida
	}
	return Decimal{valor: decimal.Zero, escala: escala}, nil
}

// DeInteiro cria um decimal a partir de um inteiro com a escala informada.
func DeInteiro(valor int64, escala int) (Decimal, error) {
	if escala < 0 {
		return Decimal{}, ErrEscalaInvalida
	}
	return Decimal{valor: decimal.New(valor, -int32(escala)), escala: escala}, nil
}

// DeTexto cria um decimal a partir de um texto decimal, arredondando HALF_EVEN
// para a escala informada.
func DeTexto(texto string, escala int) (Decimal, error) {
	if escala < 0 {
		return Decimal{}, ErrEscalaInvalida
	}
	d, err := decimal.NewFromString(strings.TrimSpace(texto))
	if err != nil {
		return Decimal{}, errors.Join(ErrDecimalInvalido, err)
	}
	return Decimal{valor: d, escala: 0}.Arredondar(escala), nil
}

// Parse interpreta um texto decimal preservando a escala escrita.
func Parse(texto string) (Decimal, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return Decimal{}, ErrDecimalInvalido
	}
	if strings.ContainsAny(texto, "eE") {
		return Decimal{}, ErrDecimalInvalido
	}
	corpo := strings.TrimPrefix(strings.TrimPrefix(texto, "-"), "+")
	if corpo == "" {
		return Decimal{}, ErrDecimalInvalido
	}
	parteInteira, parteFracionaria, temPonto := strings.Cut(corpo, ".")
	if temPonto {
		if parteFracionaria == "" || strings.Contains(parteFracionaria, ".") {
			return Decimal{}, ErrDecimalInvalido
		}
		if !somenteDigitos(parteFracionaria) {
			return Decimal{}, ErrDecimalInvalido
		}
	}
	if parteInteira == "" || !somenteDigitos(parteInteira) {
		return Decimal{}, ErrDecimalInvalido
	}
	d, err := decimal.NewFromString(texto)
	if err != nil {
		return Decimal{}, errors.Join(ErrDecimalInvalido, err)
	}
	if d.IsZero() && strings.HasPrefix(texto, "-") {
		d = decimal.Zero
	}
	escala := 0
	if temPonto {
		escala = len(parteFracionaria)
	}
	return Decimal{valor: d, escala: escala}, nil
}

func somenteDigitos(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Escala retorna a quantidade explícita de casas decimais.
func (d Decimal) Escala() int {
	return d.escala
}

// String formata o número com exatamente a escala explícita.
func (d Decimal) String() string {
	return d.valor.StringFixed(int32(d.escala))
}

// Sinal retorna -1, 0 ou 1.
func (d Decimal) Sinal() int {
	return d.valor.Sign()
}

// Cmp compara numericamente dois decimais, independente da escala.
func (d Decimal) Cmp(outro Decimal) int {
	return d.valor.Cmp(outro.valor)
}

// Igual informa se os dois decimais têm o mesmo valor numérico.
func (d Decimal) Igual(outro Decimal) bool {
	return d.Cmp(outro) == 0
}

// Abs retorna o valor absoluto preservando a escala.
func (d Decimal) Abs() Decimal {
	return Decimal{valor: d.valor.Abs(), escala: d.escala}
}

// Neg retorna o simétrico preservando a escala.
func (d Decimal) Neg() Decimal {
	return Decimal{valor: d.valor.Neg(), escala: d.escala}
}

// Arredondar arredonda o valor para a escala informada com HALF_EVEN
// (ABNT NBR 5891), preservando a escala explícita resultante.
func (d Decimal) Arredondar(escala int) Decimal {
	if escala < 0 {
		panic("tributo: escala negativa em Arredondar")
	}
	return arredondarRacional(d.valor.Rat(), escala)
}

func arredondarRacional(r *big.Rat, escala int) Decimal {
	fator := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(escala)), nil)
	numerador := new(big.Int).Mul(r.Num(), fator)
	denominador := new(big.Int).Set(r.Denom())

	negativo := numerador.Sign() < 0
	if negativo {
		numerador.Neg(numerador)
	}

	quociente := new(big.Int)
	resto := new(big.Int)
	quociente.QuoRem(numerador, denominador, resto)

	dobroResto := new(big.Int).Lsh(resto, 1)
	comparacao := dobroResto.Cmp(denominador)
	if comparacao > 0 || (comparacao == 0 && quociente.Bit(0) == 1) {
		quociente.Add(quociente, big.NewInt(1))
	}
	if negativo && quociente.Sign() != 0 {
		quociente.Neg(quociente)
	}

	return Decimal{
		valor:  decimal.NewFromBigInt(quociente, -int32(escala)),
		escala: escala,
	}
}

// Truncar descarta as casas além da escala informada, sem arredondar
// (truncamento em direção ao zero), preservando a escala explícita.
func (d Decimal) Truncar(escala int) Decimal {
	if escala < 0 {
		panic("tributo: escala negativa em Truncar")
	}
	fator := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(escala)), nil)
	racional := d.valor.Rat()
	numerador := new(big.Int).Mul(racional.Num(), fator)
	denominador := racional.Denom()
	quociente := new(big.Int).Quo(numerador, denominador)
	return Decimal{
		valor:  decimal.NewFromBigInt(quociente, -int32(escala)),
		escala: escala,
	}
}

// Somar soma dois decimais exatamente; a escala do resultado é a maior das
// escalas dos operandos.
func (d Decimal) Somar(outro Decimal) Decimal {
	escala := d.escala
	if outro.escala > escala {
		escala = outro.escala
	}
	return Decimal{valor: d.valor.Add(outro.valor), escala: escala}
}

// Subtrair subtrai dois decimais exatamente; a escala do resultado é a maior
// das escalas dos operandos.
func (d Decimal) Subtrair(outro Decimal) Decimal {
	escala := d.escala
	if outro.escala > escala {
		escala = outro.escala
	}
	return Decimal{valor: d.valor.Sub(outro.valor), escala: escala}
}

// Multiplicar multiplica dois decimais exatamente; a escala do resultado é a
// soma das escalas dos operandos.
func (d Decimal) Multiplicar(outro Decimal) Decimal {
	return Decimal{
		valor:  d.valor.Mul(outro.valor),
		escala: d.escala + outro.escala,
	}
}

// Dividir divide dois decimais e arredonda o resultado HALF_EVEN para a escala
// informada.
func (d Decimal) Dividir(outro Decimal, escala int) (Decimal, error) {
	if escala < 0 {
		return Decimal{}, ErrEscalaInvalida
	}
	if outro.valor.IsZero() {
		return Decimal{}, ErrDivisaoPorZero
	}
	racional := new(big.Rat).Quo(d.valor.Rat(), outro.valor.Rat())
	return arredondarRacional(racional, escala), nil
}

// DividirContexto divide dois decimais arredondando HALF_EVEN para a
// quantidade de dígitos significativos informada, seguindo a política de
// divisão da calculadora (34 dígitos significativos no cálculo tributário).
func (d Decimal) DividirContexto(outro Decimal, digitos int) (Decimal, error) {
	if digitos < 1 {
		return Decimal{}, ErrEscalaInvalida
	}
	if outro.valor.IsZero() {
		return Decimal{}, ErrDivisaoPorZero
	}
	racional := new(big.Rat).Quo(d.valor.Rat(), outro.valor.Rat())
	if racional.Sign() == 0 {
		return Zero(0)
	}
	absoluto := new(big.Rat).Abs(racional)
	um := big.NewRat(1, 1)
	dez := big.NewRat(10, 1)
	ordem := 0
	for absoluto.Cmp(dez) >= 0 {
		absoluto.Quo(absoluto, dez)
		ordem++
	}
	for absoluto.Cmp(um) < 0 {
		absoluto.Mul(absoluto, dez)
		ordem--
	}
	escala := digitos - 1 - ordem
	if escala < 0 {
		escala = 0
	}
	return arredondarRacional(racional, escala), nil
}

// DivisaoPorCem divide por cem de forma exata, aumentando a escala em duas casas.
func (d Decimal) DivisaoPorCem() Decimal {
	return Decimal{
		valor:  d.valor.Shift(-2),
		escala: d.escala + 2,
	}
}

// PercentualParaFracao converte pontos percentuais em fração (ex.: 8,8123 -> 0,088123).
func (d Decimal) PercentualParaFracao() Decimal {
	return Decimal{
		valor:  d.valor.Shift(-2),
		escala: d.escala + 2,
	}
}

// FracaoParaPercentual converte uma fração em pontos percentuais (ex.: 0,088123 -> 8,8123).
func (d Decimal) FracaoParaPercentual() Decimal {
	escala := d.escala - 2
	if escala < 0 {
		escala = 0
	}
	return Decimal{
		valor:  d.valor.Shift(2),
		escala: escala,
	}
}

func (d Decimal) validarDigitosInteiros(maximo int) error {
	if maximo <= 0 {
		return ErrValorForaDoLimite
	}
	limite := decimal.New(1, int32(maximo))
	if d.valor.Abs().GreaterThanOrEqual(limite) {
		return ErrValorForaDoLimite
	}
	return nil
}
