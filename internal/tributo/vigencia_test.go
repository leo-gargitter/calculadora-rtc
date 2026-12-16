package tributo

import (
	"errors"
	"math/rand"
	"testing"
	"time"
)

func deveCompetencia(t *testing.T, ano, mes int) Competencia {
	t.Helper()
	c, err := NovaCompetencia(ano, mes)
	if err != nil {
		t.Fatalf("NovaCompetencia(%d, %d): %v", ano, mes, err)
	}
	return c
}

func devePeriodo(t *testing.T, inicio, fim *Competencia) Periodo {
	t.Helper()
	p, err := NovoPeriodo(*inicio, fim)
	if err != nil {
		t.Fatalf("NovoPeriodo: %v", err)
	}
	return p
}

func TestCompetencia(t *testing.T) {
	c := deveCompetencia(t, 2026, 12)
	if c.String() != "2026-12" || c.Ano() != 2026 || c.Mes() != 12 {
		t.Errorf("competência inesperada: %s", c.String())
	}
	if inicio := c.Inicio(); inicio != time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC) {
		t.Errorf("Inicio() = %v", inicio)
	}
	for _, invalido := range [][2]int{{0, 1}, {2026, 0}, {2026, 13}, {10000, 1}} {
		if _, err := NovaCompetencia(invalido[0], invalido[1]); !errors.Is(err, ErrCompetenciaInvalida) {
			t.Errorf("NovaCompetencia(%d, %d) = %v, quer %v",
				invalido[0], invalido[1], err, ErrCompetenciaInvalida)
		}
	}
	if !deveCompetencia(t, 2026, 1).AntesDe(deveCompetencia(t, 2026, 2)) {
		t.Error("2026-01 deveria ser anterior a 2026-02")
	}
	if !deveCompetencia(t, 2027, 1).DepoisDe(deveCompetencia(t, 2026, 12)) {
		t.Error("2027-01 deveria ser posterior a 2026-12")
	}
	if CompetenciaDe(time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)).String() != "2026-06" {
		t.Error("CompetenciaDe não extraiu ano/mês")
	}
}

func TestPeriodoInclusivo(t *testing.T) {
	fim := deveCompetencia(t, 2026, 3)
	p, err := NovoPeriodo(deveCompetencia(t, 2026, 1), &fim)
	if err != nil {
		t.Fatalf("NovoPeriodo: %v", err)
	}
	casos := []struct {
		ano, mes int
		vigente  bool
	}{
		{2025, 12, false},
		{2026, 1, true},
		{2026, 2, true},
		{2026, 3, true},
		{2026, 4, false},
	}
	for _, caso := range casos {
		c := deveCompetencia(t, caso.ano, caso.mes)
		if p.VigenteEm(c) != caso.vigente {
			t.Errorf("VigenteEm(%s) = %v, quer %v", c.String(), p.VigenteEm(c), caso.vigente)
		}
	}
	if inicio, ok := p.Fim(); !ok || inicio.String() != "2026-03" {
		t.Errorf("Fim() = %s, %v", inicio.String(), ok)
	}

	aberto, err := NovoPeriodo(deveCompetencia(t, 2026, 1), nil)
	if err != nil {
		t.Fatalf("NovoPeriodo aberto: %v", err)
	}
	if !aberto.VigenteEm(deveCompetencia(t, 2099, 12)) {
		t.Error("período aberto deveria ser vigente em 2099-12")
	}
	if _, ok := aberto.Fim(); ok {
		t.Error("período aberto não deveria ter fim")
	}

	fimAnterior := deveCompetencia(t, 2025, 12)
	if _, err := NovoPeriodo(deveCompetencia(t, 2026, 1), &fimAnterior); !errors.Is(err, ErrVigenciaInvalida) {
		t.Errorf("fim anterior ao início retornou %v, quer %v", err, ErrVigenciaInvalida)
	}
	var zero Periodo
	if zero.VigenteEm(deveCompetencia(t, 2026, 1)) {
		t.Error("período zero não deveria ser vigente")
	}
}

func TestRelogioInjetavel(t *testing.T) {
	relogio := RelogioFixo{Momento: time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)}
	atual, err := CompetenciaAtual(relogio)
	if err != nil {
		t.Fatalf("CompetenciaAtual: %v", err)
	}
	if atual.String() != "2026-12" {
		t.Errorf("competência do relógio fixo = %s, quer 2026-12", atual.String())
	}

	relogio.Momento = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	atual, err = CompetenciaAtual(relogio)
	if err != nil {
		t.Fatalf("CompetenciaAtual: %v", err)
	}
	if atual.String() != "2027-01" {
		t.Errorf("competência do relógio fixo = %s, quer 2027-01", atual.String())
	}

	if _, err := CompetenciaAtual(nil); !errors.Is(err, ErrRelogioNaoInformado) {
		t.Errorf("relógio nil retornou %v, quer %v", err, ErrRelogioNaoInformado)
	}
}

func TestPropriedadesVigencia(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for iteracao := 0; iteracao < 500; iteracao++ {
		anoInicio := 2020 + rng.Intn(10)
		mesInicio := rng.Intn(12) + 1
		inicio := deveCompetencia(t, anoInicio, mesInicio)
		var fimPtr *Competencia
		if rng.Intn(2) == 0 {
			meses := rng.Intn(36)
			anoFim := anoInicio + (mesInicio-1+meses)/12
			mesFim := (mesInicio-1+meses)%12 + 1
			fim := deveCompetencia(t, anoFim, mesFim)
			fimPtr = &fim
		}
		periodo, err := NovoPeriodo(inicio, fimPtr)
		if err != nil {
			t.Fatalf("NovoPeriodo: %v", err)
		}
		anoTeste := 2019 + rng.Intn(15)
		mesTeste := rng.Intn(12) + 1
		competencia := deveCompetencia(t, anoTeste, mesTeste)

		esperado := !competencia.AntesDe(inicio)
		if fimPtr != nil && competencia.DepoisDe(*fimPtr) {
			esperado = false
		}
		if periodo.VigenteEm(competencia) != esperado {
			t.Fatalf("VigenteEm(%s) no período %s..%v = %v, quer %v",
				competencia.String(), inicio.String(), fimPtr, periodo.VigenteEm(competencia), esperado)
		}
	}
}
