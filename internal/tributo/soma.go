package tributo

// Soma acumula valores decimais usados na totalização de respostas.
type Soma struct {
	total Decimal
	tem   bool
}

// Adicionar soma o texto decimal quando presente e válido; ausentes ou
// inválidos são ignorados e não marcam ocorrência.
func (s *Soma) Adicionar(texto *string) {
	if texto == nil {
		return
	}
	d, err := Parse(*texto)
	if err != nil {
		return
	}
	s.total = s.total.Somar(d)
	s.tem = true
}

// AdicionarOuZero marca a ocorrência e soma o texto decimal, tratando ausente
// ou inválido como zero.
func (s *Soma) AdicionarOuZero(texto *string) {
	s.tem = true
	if texto == nil {
		return
	}
	d, err := Parse(*texto)
	if err != nil {
		return
	}
	s.total = s.total.Somar(d)
}

// AdicionarDecimal soma um decimal já interpretado e marca a ocorrência.
func (s *Soma) AdicionarDecimal(d Decimal) {
	s.total = s.total.Somar(d)
	s.tem = true
}

// Decimal retorna o total acumulado.
func (s *Soma) Decimal() Decimal {
	return s.total
}

// Texto devolve o total formatado em TC 13/02, ou nil quando não houve
// ocorrência registrada.
func (s *Soma) Texto() *string {
	if !s.tem {
		return nil
	}
	texto := s.total.FormatarMoeda()
	return &texto
}

// TextoOuZero devolve o total formatado em TC 13/02, mesmo sem ocorrências.
func (s *Soma) TextoOuZero() string {
	return s.total.FormatarMoeda()
}

// TotalizarCampo soma o campo textual devolvido por valor para cada item,
// ignorando valores ausentes ou inválidos. Devolve nil quando nenhum valor
// válido foi encontrado.
func TotalizarCampo[T any](itens []T, valor func(T) *string) *string {
	var soma Soma
	for _, item := range itens {
		soma.Adicionar(valor(item))
	}
	return soma.Texto()
}
