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

func TestCompetencia(t *testing.T) {
	c := deveCompetencia(t, 2026, 12)
	if c.String() != "2026-12" || c.Ano() != 2026 || c.Mes() != 12 {
		t.Errorf("competência inesperada: %s", c.String())
	}
	if inicio := c.Inicio(); inicio != time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC) {
		t.Errorf("Inicio() = %v", inicio)
	}
	if c.DataReferencia() != "2026-12-01" {
		t.Errorf("DataReferencia() = %q", c.DataReferencia())
	}
	if c.Fim().Format("2006-01-02") != "2026-12-31" {
		t.Errorf("Fim() = %s", c.Fim().Format("2006-01-02"))
	}
	if esperado := time.Date(2026, 12, 31, 23, 59, 59, 999999999, time.UTC); !c.Fim().Equal(esperado) {
		t.Errorf("Fim() = %s, quer %s", c.Fim().Format(time.RFC3339Nano), esperado.Format(time.RFC3339Nano))
	}
	if c.ProximoInicio().Format("2006-01-02") != "2027-01-01" {
		t.Errorf("ProximoInicio() = %s", c.ProximoInicio().Format("2006-01-02"))
	}
	if !c.Contem(time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)) {
		t.Error("competência deveria conter o último dia")
	}
	if !c.Contem(c.Fim()) || c.Fim().Equal(c.ProximoInicio()) {
		t.Error("Fim() deveria ser o último instante contido na competência")
	}
	if !c.Fim().Before(c.ProximoInicio()) || c.ProximoInicio().Sub(c.Fim()) != time.Nanosecond {
		t.Error("Fim() deveria ser exatamente 1ns antes de ProximoInicio()")
	}
	if c.Contem(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error("competência não deveria conter o mês seguinte")
	}
	for _, invalido := range [][2]int{{0, 1}, {2026, 0}, {2026, 13}, {10000, 1}} {
		if _, err := NovaCompetencia(invalido[0], invalido[1]); !errors.Is(err, ErrCompetenciaInvalida) {
			t.Errorf("NovaCompetencia(%d, %d) = %v, quer %v",
				invalido[0], invalido[1], err, ErrCompetenciaInvalida)
		}
	}
	for _, invalida := range []string{
		"2026-13", "2026-00", "26-01", "2026/01", "abcd-01", "", "2026-1",
		"2026-+1", "2026--1", "+026-01", "2026- 1", "2026-01 ",
	} {
		if _, err := ParseCompetencia(invalida); !errors.Is(err, ErrCompetenciaInvalida) {
			t.Errorf("ParseCompetencia(%q) = %v, quer %v", invalida, err, ErrCompetenciaInvalida)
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

func TestIntervaloDeDatas(t *testing.T) {
	intervalo, err := ParseIntervalo("2026-01-01", "2026-12-31")
	if err != nil {
		t.Fatalf("ParseIntervalo: %v", err)
	}
	if intervalo.Aberto() {
		t.Fatal("intervalo fechado marcado como aberto")
	}
	primeiro := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ultimo := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)
	depois := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	if !intervalo.Contem(primeiro) || !intervalo.Contem(ultimo) {
		t.Fatal("intervalo deveria ser inclusivo nas bordas")
	}
	if intervalo.Contem(depois) {
		t.Fatal("intervalo não deveria conter data posterior")
	}
	aberto, err := ParseIntervalo("2027-01-01", "")
	if err != nil {
		t.Fatalf("ParseIntervalo aberto: %v", err)
	}
	if !aberto.Aberto() || !aberto.Contem(time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("intervalo aberto deveria conter datas futuras")
	}
	if _, err := ParseIntervalo("2026-12-31", "2026-01-01"); err == nil {
		t.Fatal("intervalo invertido deveria falhar")
	}
	if _, err := ParseIntervalo("2026-02-30", ""); err == nil {
		t.Fatal("data inválida deveria falhar")
	}
}

func TestRelogioInjetavel(t *testing.T) {
	instante := time.Date(2027, 3, 15, 10, 30, 0, 0, time.FixedZone("BRT", -3*3600))
	relogio := RelogioFixo{Momento: instante}
	atual, err := CompetenciaAtual(relogio)
	if err != nil {
		t.Fatalf("CompetenciaAtual: %v", err)
	}
	if atual.String() != "2027-03" {
		t.Errorf("competência do relógio fixo = %s, quer 2027-03", atual.String())
	}

	resolvedor := Resolvedor{Relogio: relogio}
	data, err := resolvedor.DataReferencia(nil)
	if err != nil || data != "2027-03-01" {
		t.Fatalf("DataReferencia(nil) = %q, err=%v", data, err)
	}
	explicita := deveCompetencia(t, 2026, 6)
	data, err = resolvedor.DataReferencia(&explicita)
	if err != nil || data != "2026-06-01" {
		t.Fatalf("DataReferencia(explícita) = %q, err=%v", data, err)
	}

	funcional := RelogioFunc(func() time.Time { return time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC) })
	resolvedor = Resolvedor{Relogio: funcional}
	comp, err := resolvedor.CompetenciaAtual()
	if err != nil || comp.String() != "2026-12" {
		t.Fatalf("competência via função = %q, err=%v", comp.String(), err)
	}

	if _, err := CompetenciaAtual(nil); !errors.Is(err, ErrRelogioObrigatorio) {
		t.Errorf("relógio nil retornou %v, quer %v", err, ErrRelogioObrigatorio)
	}
	if _, err := CompetenciaAtual(RelogioFixo{}); !errors.Is(err, ErrCompetenciaInvalida) {
		t.Errorf("relógio sem instante retornou %v, quer %v", err, ErrCompetenciaInvalida)
	}
	if _, err := (Resolvedor{}).DataReferencia(nil); !errors.Is(err, ErrRelogioObrigatorio) {
		t.Errorf("resolvedor sem relógio retornou %v, quer %v", err, ErrRelogioObrigatorio)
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

func TestPropriedadesCompetencia(t *testing.T) {
	rng := rand.New(rand.NewSource(20261117))
	for i := 0; i < 500; i++ {
		ano := 2020 + rng.Intn(30)
		mes := 1 + rng.Intn(12)
		c, err := NovaCompetencia(ano, mes)
		if err != nil {
			t.Fatalf("NovaCompetencia: %v", err)
		}
		reparsed, err := ParseCompetencia(c.String())
		if err != nil || !reparsed.Igual(c) {
			t.Fatalf("round-trip de competência falhou: %s -> %v (err=%v)", c.String(), reparsed, err)
		}
		dia := time.Date(ano, time.Month(mes), 1+rng.Intn(28), rng.Intn(24), 0, 0, 0, time.UTC)
		if !c.Contem(dia) {
			t.Fatalf("competência %s não contém %s", c.String(), dia.Format("2006-01-02"))
		}
		if !c.Inicio().Before(c.ProximoInicio()) || !c.Fim().Before(c.ProximoInicio()) || c.Fim().Before(c.Inicio()) {
			t.Fatalf("limites inválidos para %s", c.String())
		}
	}
}
