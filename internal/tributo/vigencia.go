package tributo

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Competencia identifica um mês de competência (ano + mês), sem horário ou fuso.
type Competencia struct {
	ano int
	mes int
}

// NovaCompetencia valida e cria uma competência.
func NovaCompetencia(ano, mes int) (Competencia, error) {
	if ano < 1 || ano > 9999 || mes < 1 || mes > 12 {
		return Competencia{}, fmt.Errorf("%w: %04d-%02d", ErrCompetenciaInvalida, ano, mes)
	}
	return Competencia{ano: ano, mes: mes}, nil
}

// ParseCompetencia interpreta uma competência no formato AAAA-MM, exigindo
// exatamente 4 dígitos de ano e 2 dígitos de mês.
func ParseCompetencia(texto string) (Competencia, error) {
	if len(texto) != 7 || texto[4] != '-' ||
		!somenteDigitos(texto[:4]) || !somenteDigitos(texto[5:]) {
		return Competencia{}, fmt.Errorf("%w: %q", ErrCompetenciaInvalida, texto)
	}
	ano, err := strconv.Atoi(texto[:4])
	if err != nil {
		return Competencia{}, fmt.Errorf("%w: %q", ErrCompetenciaInvalida, texto)
	}
	mes, err := strconv.Atoi(texto[5:])
	if err != nil {
		return Competencia{}, fmt.Errorf("%w: %q", ErrCompetenciaInvalida, texto)
	}
	return NovaCompetencia(ano, mes)
}

// CompetenciaDe extrai a competência (ano e mês) de um instante.
func CompetenciaDe(t time.Time) Competencia {
	return Competencia{ano: t.Year(), mes: int(t.Month())}
}

// Ano retorna o ano da competência.
func (c Competencia) Ano() int {
	return c.ano
}

// Mes retorna o mês da competência (1 a 12).
func (c Competencia) Mes() int {
	return c.mes
}

// String formata a competência como AAAA-MM.
func (c Competencia) String() string {
	if err := c.Validar(); err != nil {
		return ""
	}
	return fmt.Sprintf("%04d-%02d", c.ano, c.mes)
}

// Validar confirma que a competência foi construída com ano e mês válidos.
func (c Competencia) Validar() error {
	if c.ano < 1 || c.ano > 9999 || c.mes < 1 || c.mes > 12 {
		return ErrCompetenciaInvalida
	}
	return nil
}

// Comparar compara duas competências cronologicamente.
func (c Competencia) Comparar(outra Competencia) int {
	if c.ano != outra.ano {
		if c.ano < outra.ano {
			return -1
		}
		return 1
	}
	if c.mes != outra.mes {
		if c.mes < outra.mes {
			return -1
		}
		return 1
	}
	return 0
}

// AntesDe informa se a competência é anterior à outra.
func (c Competencia) AntesDe(outra Competencia) bool {
	return c.Comparar(outra) < 0
}

// Antes é um alias de AntesDe.
func (c Competencia) Antes(outra Competencia) bool {
	return c.AntesDe(outra)
}

// DepoisDe informa se a competência é posterior à outra.
func (c Competencia) DepoisDe(outra Competencia) bool {
	return c.Comparar(outra) > 0
}

// Igual informa se duas competências representam o mesmo mês.
func (c Competencia) Igual(outra Competencia) bool {
	return c.Comparar(outra) == 0
}

// Inicio retorna o primeiro instante da competência em UTC.
func (c Competencia) Inicio() time.Time {
	return time.Date(c.ano, time.Month(c.mes), 1, 0, 0, 0, 0, time.UTC)
}

// ProximoInicio retorna o primeiro instante da competência seguinte em UTC.
func (c Competencia) ProximoInicio() time.Time {
	return c.Inicio().AddDate(0, 1, 0)
}

// Fim retorna o último instante da competência em UTC (23:59:59.999999999 do
// último dia).
func (c Competencia) Fim() time.Time {
	return c.ProximoInicio().Add(-time.Nanosecond)
}

// DataReferencia retorna a data inicial da competência no formato AAAA-MM-DD,
// usada nas consultas de vigência do catálogo.
func (c Competencia) DataReferencia() string {
	return fmt.Sprintf("%04d-%02d-01", c.ano, c.mes)
}

// Contem informa se o instante pertence ao mês da competência.
func (c Competencia) Contem(t time.Time) bool {
	return c.ano == t.Year() && c.mes == int(t.Month())
}

// Periodo representa um intervalo inclusivo de competências, com fim aberto
// quando fim é nil.
type Periodo struct {
	inicio Competencia
	fim    *Competencia
}

// NovoPeriodo cria um período de vigência inclusivo. O fim pode ser nil para
// indicar vigência sem data final.
func NovoPeriodo(inicio Competencia, fim *Competencia) (Periodo, error) {
	if err := inicio.Validar(); err != nil {
		return Periodo{}, ErrVigenciaInvalida
	}
	if fim != nil {
		if err := fim.Validar(); err != nil {
			return Periodo{}, ErrVigenciaInvalida
		}
		if fim.AntesDe(inicio) {
			return Periodo{}, ErrVigenciaInvalida
		}
		copia := *fim
		fim = &copia
	}
	return Periodo{inicio: inicio, fim: fim}, nil
}

// Inicio retorna a competência inicial do período.
func (p Periodo) Inicio() Competencia {
	return p.inicio
}

// Fim retorna a competência final do período, se houver.
func (p Periodo) Fim() (Competencia, bool) {
	if p.fim == nil {
		return Competencia{}, false
	}
	return *p.fim, true
}

// VigenteEm informa se a competência está dentro do período, com início e fim
// inclusivos.
func (p Periodo) VigenteEm(c Competencia) bool {
	if err := p.inicio.Validar(); err != nil {
		return false
	}
	if err := c.Validar(); err != nil {
		return false
	}
	if c.AntesDe(p.inicio) {
		return false
	}
	if p.fim != nil && c.DepoisDe(*p.fim) {
		return false
	}
	return true
}

// Intervalo representa um intervalo inclusivo de datas, com fim aberto quando
// Fim é zero.
type Intervalo struct {
	Inicio time.Time
	Fim    time.Time
}

// NovoIntervalo valida e cria um intervalo de datas.
func NovoIntervalo(inicio, fim time.Time) (Intervalo, error) {
	if inicio.IsZero() {
		return Intervalo{}, fmt.Errorf("%w: início da vigência é obrigatório", ErrVigenciaInvalida)
	}
	if !fim.IsZero() && fim.Before(inicio) {
		return Intervalo{}, fmt.Errorf("%w: fim da vigência anterior ao início", ErrVigenciaInvalida)
	}
	return Intervalo{Inicio: inicio, Fim: fim}, nil
}

// ParseIntervalo interpreta um intervalo de datas ISO (AAAA-MM-DD).
func ParseIntervalo(inicio, fim string) (Intervalo, error) {
	ini, err := parseData(inicio)
	if err != nil {
		return Intervalo{}, err
	}
	var f time.Time
	if strings.TrimSpace(fim) != "" {
		f, err = parseData(fim)
		if err != nil {
			return Intervalo{}, err
		}
	}
	return NovoIntervalo(ini, f)
}

func parseData(texto string) (time.Time, error) {
	texto = strings.TrimSpace(texto)
	if len(texto) != 10 {
		return time.Time{}, fmt.Errorf("%w: data %q deve estar no formato AAAA-MM-DD", ErrVigenciaInvalida, texto)
	}
	t, err := time.Parse("2006-01-02", texto)
	if err != nil || t.Format("2006-01-02") != texto {
		return time.Time{}, fmt.Errorf("%w: data %q inválida", ErrVigenciaInvalida, texto)
	}
	return t, nil
}

// Contem informa se a data (sem horário) está dentro do intervalo.
func (i Intervalo) Contem(t time.Time) bool {
	if i.Inicio.IsZero() {
		return false
	}
	data := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	inicio := time.Date(i.Inicio.Year(), i.Inicio.Month(), i.Inicio.Day(), 0, 0, 0, 0, time.UTC)
	if data.Before(inicio) {
		return false
	}
	if !i.Fim.IsZero() {
		fim := time.Date(i.Fim.Year(), i.Fim.Month(), i.Fim.Day(), 0, 0, 0, 0, time.UTC)
		if data.After(fim) {
			return false
		}
	}
	return true
}

// Aberto informa se o intervalo não tem data final.
func (i Intervalo) Aberto() bool {
	return i.Fim.IsZero()
}

// Relogio fornece o instante atual ou de referência para regras de vigência.
type Relogio interface {
	Agora() time.Time
}

// RelogioSistema é o relógio de produção; é o único ponto que usa time.Now.
type RelogioSistema struct{}

// Agora retorna o instante atual.
func (RelogioSistema) Agora() time.Time {
	return time.Now()
}

// RelogioFixo é um relógio determinístico para testes e simulações.
type RelogioFixo struct {
	Momento time.Time
}

// Agora retorna o instante fixado.
func (r RelogioFixo) Agora() time.Time {
	return r.Momento
}

// RelogioFunc adapta uma função para a interface Relogio.
type RelogioFunc func() time.Time

// Agora executa a função de relógio.
func (f RelogioFunc) Agora() time.Time {
	return f()
}

// CompetenciaAtual obtém a competência atual a partir do relógio injetado.
func CompetenciaAtual(relogio Relogio) (Competencia, error) {
	if relogio == nil {
		return Competencia{},
			ErrRelogioObrigatorio
	}
	agora := relogio.Agora()
	if agora.IsZero() {
		return Competencia{}, fmt.Errorf("%w: relógio sem instante", ErrCompetenciaInvalida)
	}
	c := CompetenciaDe(agora)
	if err := c.Validar(); err != nil {
		return Competencia{}, err
	}
	return c, nil
}

// Resolvedor combina o relógio injetado com uma competência opcional explícita.
type Resolvedor struct {
	Relogio Relogio
}

// CompetenciaAtual retorna a competência do relógio.
func (r Resolvedor) CompetenciaAtual() (Competencia, error) {
	if r.Relogio == nil {
		return Competencia{}, ErrRelogioObrigatorio
	}
	return CompetenciaAtual(r.Relogio)
}

// CompetenciaOuAtual usa a competência explícita quando informada, senão usa o
// relógio injetado.
func (r Resolvedor) CompetenciaOuAtual(c *Competencia) (Competencia, error) {
	if c == nil {
		return r.CompetenciaAtual()
	}
	if err := c.Validar(); err != nil {
		return Competencia{}, err
	}
	return *c, nil
}

// DataReferencia devolve a data inicial (AAAA-MM-DD) da competência resolvida.
func (r Resolvedor) DataReferencia(c *Competencia) (string, error) {
	comp, err := r.CompetenciaOuAtual(c)
	if err != nil {
		return "", err
	}
	return comp.DataReferencia(), nil
}

// CompetenciaDoRelogio é atalho para CompetenciaAtual.
func CompetenciaDoRelogio(relogio Relogio) (Competencia, error) {
	return CompetenciaAtual(relogio)
}
