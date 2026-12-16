package tributo

// ResultadoTributo reúne os números publicados do cálculo de um tributo.
// Todos os campos já estão arredondados nas respectivas casas do leiaute.
type ResultadoTributo struct {
	Tributo           Tributo
	Competencia       Competencia
	Classificacao     string
	Base              Decimal
	Aliquota          Decimal
	PercentualReducao Decimal
	AliquotaEfetiva   Decimal
	Valor             Decimal
}

// Calculadora aplica as alíquotas e regras de redução do catálogo usando o
// relógio injetado para resolver a competência vigente.
type Calculadora struct {
	repo    Repositorio
	relogio Relogio
}

// NovaCalculadora cria a calculadora com repositório e relógio injetados.
func NovaCalculadora(repo Repositorio, relogio Relogio) (*Calculadora, error) {
	if repo == nil {
		return nil, ErrCatalogoNaoInformado
	}
	if relogio == nil {
		return nil, ErrRelogioNaoInformado
	}
	return &Calculadora{repo: repo, relogio: relogio}, nil
}

// CompetenciaAtual retorna a competência segundo o relógio injetado.
func (c *Calculadora) CompetenciaAtual() (Competencia, error) {
	if c == nil || c.relogio == nil {
		return Competencia{}, ErrRelogioNaoInformado
	}
	return CompetenciaAtual(c.relogio)
}

// AliquotaEm retorna a alíquota publicada (4 casas) do tributo na competência.
func (c *Calculadora) AliquotaEm(t Tributo, competencia Competencia) (Decimal, error) {
	if !t.Valido() {
		return Decimal{}, ErrTributoDesconhecido
	}
	registro, ok, err := c.repo.BuscarAliquota(t, competencia)
	if err != nil {
		return Decimal{}, err
	}
	if !ok {
		return Decimal{}, ErrAliquotaNaoEncontrada
	}
	if registro.Valor.Sinal() < 0 {
		return Decimal{}, ErrAliquotaInvalida
	}
	if err := registro.Valor.validarDigitosInteiros(MaxInteirosTC0302); err != nil {
		return Decimal{}, ErrAliquotaInvalida
	}
	return registro.Valor.ArredondarAliquotaPublicada(), nil
}

// ReducaoEm retorna o percentual de redução vigente para a classificação, se
// houver. A ausência de regra não é erro e retorna zero.
func (c *Calculadora) ReducaoEm(t Tributo, classificacao string, competencia Competencia) (Decimal, error) {
	zero, err := Zero(2)
	if err != nil {
		return Decimal{}, err
	}
	if !t.Valido() {
		return Decimal{}, ErrTributoDesconhecido
	}
	if classificacao == "" {
		return zero, nil
	}
	registro, ok, err := c.repo.BuscarReducao(t, classificacao, competencia)
	if err != nil {
		return Decimal{}, err
	}
	if !ok {
		return zero, nil
	}
	cem, err := DeInteiro(100, 0)
	if err != nil {
		return Decimal{}, err
	}
	if registro.Percentual.Sinal() < 0 || registro.Percentual.Cmp(cem) > 0 {
		return Decimal{}, ErrReducaoInvalida
	}
	return registro.Percentual, nil
}

// Calcular calcula o tributo na competência atual do relógio injetado.
func (c *Calculadora) Calcular(t Tributo, base Decimal, classificacao string) (ResultadoTributo, error) {
	competencia, err := c.CompetenciaAtual()
	if err != nil {
		return ResultadoTributo{}, err
	}
	return c.CalcularEm(t, base, classificacao, competencia)
}

// CalcularEm calcula o tributo em uma competência explícita.
func (c *Calculadora) CalcularEm(
	t Tributo,
	base Decimal,
	classificacao string,
	competencia Competencia,
) (ResultadoTributo, error) {
	if c == nil || c.repo == nil {
		return ResultadoTributo{}, ErrCatalogoNaoInformado
	}
	if !t.Valido() {
		return ResultadoTributo{}, ErrTributoDesconhecido
	}
	if err := competencia.Validar(); err != nil {
		return ResultadoTributo{}, err
	}
	if base.Sinal() < 0 {
		return ResultadoTributo{}, ErrBaseNegativa
	}

	basePublicada, err := base.ArredondarTC1302()
	if err != nil {
		return ResultadoTributo{}, err
	}
	aliquota, err := c.AliquotaEm(t, competencia)
	if err != nil {
		return ResultadoTributo{}, err
	}
	percentualReducao, err := c.ReducaoEm(t, classificacao, competencia)
	if err != nil {
		return ResultadoTributo{}, err
	}

	um, err := DeInteiro(1, 0)
	if err != nil {
		return ResultadoTributo{}, err
	}
	fracaoReducao := percentualReducao.PercentualParaFracao()
	fator := um.Subtrair(fracaoReducao)
	aliquotaEfetiva := aliquota.Multiplicar(fator).Arredondar(EscalaAliquotaPublicada)
	if aliquotaEfetiva.Sinal() < 0 {
		return ResultadoTributo{}, ErrReducaoInvalida
	}

	valor, err := basePublicada.
		Multiplicar(aliquotaEfetiva).
		DivisaoPorCem().
		ArredondarTC1302()
	if err != nil {
		return ResultadoTributo{}, err
	}

	return ResultadoTributo{
		Tributo:           t,
		Competencia:       competencia,
		Classificacao:     classificacao,
		Base:              basePublicada,
		Aliquota:          aliquota,
		PercentualReducao: percentualReducao,
		AliquotaEfetiva:   aliquotaEfetiva,
		Valor:             valor,
	}, nil
}
