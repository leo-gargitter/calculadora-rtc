package tributo

import (
	"fmt"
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
		return Competencia{}, ErrCompetenciaInvalida
	}
	return Competencia{ano: ano, mes: mes}, nil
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

// DepoisDe informa se a competência é posterior à outra.
func (c Competencia) DepoisDe(outra Competencia) bool {
	return c.Comparar(outra) > 0
}

// Inicio retorna o primeiro instante da competência em UTC.
func (c Competencia) Inicio() time.Time {
	return time.Date(c.ano, time.Month(c.mes), 1, 0, 0, 0, 0, time.UTC)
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

// CompetenciaAtual obtém a competência atual a partir do relógio injetado.
func CompetenciaAtual(relogio Relogio) (Competencia, error) {
	if relogio == nil {
		return Competencia{}, ErrRelogioNaoInformado
	}
	c := CompetenciaDe(relogio.Agora())
	if err := c.Validar(); err != nil {
		return Competencia{}, err
	}
	return c, nil
}
