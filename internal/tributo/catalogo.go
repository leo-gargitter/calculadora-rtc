package tributo

// Tributo identifica o tributo do consumo calculado pelo núcleo comum.
type Tributo string

const (
	CBS Tributo = "CBS"
	IBS Tributo = "IBS"
	IS  Tributo = "IS"
)

// Valido informa se o tributo é um dos tributos suportados.
func (t Tributo) Valido() bool {
	switch t {
	case CBS, IBS, IS:
		return true
	default:
		return false
	}
}

// AliquotaVigente é um registro de alíquota do catálogo em pontos percentuais
// com o período de vigência por competência.
type AliquotaVigente struct {
	Tributo Tributo
	Valor   Decimal
	Periodo Periodo
}

// NovaAliquota valida e cria um registro de alíquota vigente.
func NovaAliquota(t Tributo, valor Decimal, periodo Periodo) (AliquotaVigente, error) {
	if !t.Valido() {
		return AliquotaVigente{}, ErrTributoDesconhecido
	}
	if valor.Sinal() < 0 {
		return AliquotaVigente{}, ErrAliquotaInvalida
	}
	if err := valor.validarDigitosInteiros(MaxInteirosTC0302); err != nil {
		return AliquotaVigente{}, ErrAliquotaInvalida
	}
	if err := periodo.inicio.Validar(); err != nil {
		return AliquotaVigente{}, ErrVigenciaInvalida
	}
	return AliquotaVigente{Tributo: t, Valor: valor, Periodo: periodo}, nil
}

// ReducaoVigente é um registro de percentual de redução do catálogo em pontos
// percentuais, associado a tributo e classificação tributária, com vigência por
// competência.
type ReducaoVigente struct {
	Tributo       Tributo
	Classificacao string
	Percentual    Decimal
	Periodo       Periodo
}

// NovaReducao valida e cria um registro de redução vigente.
func NovaReducao(t Tributo, classificacao string, percentual Decimal, periodo Periodo) (ReducaoVigente, error) {
	if !t.Valido() {
		return ReducaoVigente{}, ErrTributoDesconhecido
	}
	if classificacao == "" {
		return ReducaoVigente{}, ErrReducaoInvalida
	}
	cem, err := DeInteiro(100, 0)
	if err != nil {
		return ReducaoVigente{}, err
	}
	if percentual.Sinal() < 0 || percentual.Cmp(cem) > 0 {
		return ReducaoVigente{}, ErrReducaoInvalida
	}
	if err := periodo.inicio.Validar(); err != nil {
		return ReducaoVigente{}, ErrVigenciaInvalida
	}
	return ReducaoVigente{
		Tributo:       t,
		Classificacao: classificacao,
		Percentual:    percentual,
		Periodo:       periodo,
	}, nil
}

// Repositorio é a porta de leitura das regras do catálogo para o núcleo
// tributário. A implementação concreta virá de internal/catalogo (SQLite).
type Repositorio interface {
	BuscarAliquota(t Tributo, competencia Competencia) (AliquotaVigente, bool, error)
	BuscarReducao(t Tributo, classificacao string, competencia Competencia) (ReducaoVigente, bool, error)
}

// CatalogoEmMemoria é uma implementação determinística do repositório para
// testes e composição inicial, sem acesso a banco.
type CatalogoEmMemoria struct {
	aliquotas []AliquotaVigente
	reducoes  []ReducaoVigente
}

// NovoCatalogoEmMemoria cria um catálogo imutável a partir dos registros
// informados, copiando as fatias de entrada.
func NovoCatalogoEmMemoria(aliquotas []AliquotaVigente, reducoes []ReducaoVigente) *CatalogoEmMemoria {
	copiaAliquotas := make([]AliquotaVigente, len(aliquotas))
	copy(copiaAliquotas, aliquotas)
	copiaReducoes := make([]ReducaoVigente, len(reducoes))
	copy(copiaReducoes, reducoes)
	return &CatalogoEmMemoria{aliquotas: copiaAliquotas, reducoes: copiaReducoes}
}

// BuscarAliquota retorna a alíquota vigente do tributo na competência.
func (c *CatalogoEmMemoria) BuscarAliquota(t Tributo, competencia Competencia) (AliquotaVigente, bool, error) {
	if c == nil {
		return AliquotaVigente{}, false, ErrCatalogoNaoInformado
	}
	if !t.Valido() {
		return AliquotaVigente{}, false, ErrTributoDesconhecido
	}
	if err := competencia.Validar(); err != nil {
		return AliquotaVigente{}, false, err
	}
	var encontrado *AliquotaVigente
	for i := range c.aliquotas {
		registro := c.aliquotas[i]
		if registro.Tributo != t || !registro.Periodo.VigenteEm(competencia) {
			continue
		}
		if encontrado != nil {
			return AliquotaVigente{}, false, ErrVigenciaAmbiguada
		}
		copia := registro
		encontrado = &copia
	}
	if encontrado == nil {
		return AliquotaVigente{}, false, nil
	}
	return *encontrado, true, nil
}

// BuscarReducao retorna a regra de redução vigente para tributo e
// classificação tributária na competência.
func (c *CatalogoEmMemoria) BuscarReducao(t Tributo, classificacao string, competencia Competencia) (ReducaoVigente, bool, error) {
	if c == nil {
		return ReducaoVigente{}, false, ErrCatalogoNaoInformado
	}
	if !t.Valido() {
		return ReducaoVigente{}, false, ErrTributoDesconhecido
	}
	if err := competencia.Validar(); err != nil {
		return ReducaoVigente{}, false, err
	}
	var encontrado *ReducaoVigente
	for i := range c.reducoes {
		registro := c.reducoes[i]
		if registro.Tributo != t ||
			registro.Classificacao != classificacao ||
			!registro.Periodo.VigenteEm(competencia) {
			continue
		}
		if encontrado != nil {
			return ReducaoVigente{}, false, ErrVigenciaAmbiguada
		}
		copia := registro
		encontrado = &copia
	}
	if encontrado == nil {
		return ReducaoVigente{}, false, nil
	}
	return *encontrado, true, nil
}
