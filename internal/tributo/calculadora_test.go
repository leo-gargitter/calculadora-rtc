package tributo

import (
	"errors"
	"math/rand"
	"testing"
	"time"
)

func competenciaOuFalha(t *testing.T, ano, mes int) Competencia {
	t.Helper()
	c, err := NovaCompetencia(ano, mes)
	if err != nil {
		t.Fatalf("NovaCompetencia: %v", err)
	}
	return c
}

func periodoOuFalha(t *testing.T, inicio Competencia, fim *Competencia) Periodo {
	t.Helper()
	p, err := NovoPeriodo(inicio, fim)
	if err != nil {
		t.Fatalf("NovoPeriodo: %v", err)
	}
	return p
}

func aliquotaOuFalha(t *testing.T, tributo Tributo, valor string, escala int, periodo Periodo) AliquotaVigente {
	t.Helper()
	registro, err := NovaAliquota(tributo, deveDecimal(t, valor, escala), periodo)
	if err != nil {
		t.Fatalf("NovaAliquota: %v", err)
	}
	return registro
}

func reducaoOuFalha(t *testing.T, tributo Tributo, classificacao, percentual string, escala int, periodo Periodo) ReducaoVigente {
	t.Helper()
	registro, err := NovaReducao(tributo, classificacao, deveDecimal(t, percentual, escala), periodo)
	if err != nil {
		t.Fatalf("NovaReducao: %v", err)
	}
	return registro
}

func catalogoDeTeste(t *testing.T) *CatalogoEmMemoria {
	t.Helper()
	c2026 := competenciaOuFalha(t, 2026, 1)
	c2027 := competenciaOuFalha(t, 2027, 1)
	c2026Fim := competenciaOuFalha(t, 2026, 12)

	periodo2026Aberto := periodoOuFalha(t, c2026, nil)
	periodo2026 := periodoOuFalha(t, c2026, &c2026Fim)
	periodo2027 := periodoOuFalha(t, c2027, nil)

	aliquotas := []AliquotaVigente{
		aliquotaOuFalha(t, CBS, "8.8123", 4, periodo2026Aberto),
		aliquotaOuFalha(t, IBS, "17.7", 1, periodo2026),
		aliquotaOuFalha(t, IBS, "18.0", 1, periodo2027),
		aliquotaOuFalha(t, IS, "10.0", 1, periodo2026Aberto),
	}
	reducoes := []ReducaoVigente{
		reducaoOuFalha(t, CBS, "010001", "60", 0, periodo2026Aberto),
		reducaoOuFalha(t, IBS, "010001", "30", 0, periodo2026),
		reducaoOuFalha(t, CBS, "010002", "100", 0, periodo2026Aberto),
	}
	return NovoCatalogoEmMemoria(aliquotas, reducoes)
}

func calculadoraDeTeste(t *testing.T, momento time.Time) *Calculadora {
	t.Helper()
	calc, err := NovaCalculadora(catalogoDeTeste(t), RelogioFixo{Momento: momento})
	if err != nil {
		t.Fatalf("NovaCalculadora: %v", err)
	}
	return calc
}

func TestCalculoAliquotaSemReducao(t *testing.T) {
	calc := calculadoraDeTeste(t, time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC))
	resultado, err := calc.Calcular(CBS, deveDecimal(t, "1000.00", 2), "")
	if err != nil {
		t.Fatalf("Calcular: %v", err)
	}
	if resultado.Competencia.String() != "2026-06" {
		t.Errorf("competência = %s, quer 2026-06", resultado.Competencia.String())
	}
	if resultado.Base.String() != "1000.00" {
		t.Errorf("base = %s, quer 1000.00", resultado.Base.String())
	}
	if resultado.Aliquota.String() != "8.8123" || resultado.Aliquota.Escala() != 4 {
		t.Errorf("alíquota = %s (escala %d), quer 8.8123 (escala 4)",
			resultado.Aliquota.String(), resultado.Aliquota.Escala())
	}
	if resultado.PercentualReducao.String() != "0.00" {
		t.Errorf("redução = %s, quer 0.00", resultado.PercentualReducao.String())
	}
	if resultado.AliquotaEfetiva.String() != "8.8123" {
		t.Errorf("alíquota efetiva = %s, quer 8.8123", resultado.AliquotaEfetiva.String())
	}
	if resultado.Valor.String() != "88.12" || resultado.Valor.Escala() != 2 {
		t.Errorf("valor = %s (escala %d), quer 88.12 (escala 2)",
			resultado.Valor.String(), resultado.Valor.Escala())
	}
}

func TestCalculoComReducaoDoCatalogo(t *testing.T) {
	comp := competenciaOuFalha(t, 2026, 6)
	calc := calculadoraDeTeste(t, time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC))

	resultado, err := calc.CalcularEm(CBS, deveDecimal(t, "1000000.00", 2), "010001", comp)
	if err != nil {
		t.Fatalf("CalcularEm: %v", err)
	}
	if resultado.PercentualReducao.String() != "60" {
		t.Errorf("percentual de redução = %s, quer 60", resultado.PercentualReducao.String())
	}
	if resultado.AliquotaEfetiva.String() != "3.5249" {
		t.Errorf("alíquota efetiva = %s, quer 3.5249", resultado.AliquotaEfetiva.String())
	}
	if resultado.Valor.String() != "35249.00" {
		t.Errorf("valor = %s, quer 35249.00", resultado.Valor.String())
	}

	cemPorCento, err := calc.CalcularEm(CBS, deveDecimal(t, "1000.00", 2), "010002", comp)
	if err != nil {
		t.Fatalf("CalcularEm 100%%: %v", err)
	}
	if cemPorCento.AliquotaEfetiva.String() != "0.0000" || cemPorCento.Valor.String() != "0.00" {
		t.Errorf("redução de 100%% = efetiva %s, valor %s; quer 0.0000 e 0.00",
			cemPorCento.AliquotaEfetiva.String(), cemPorCento.Valor.String())
	}

	semRegra, err := calc.CalcularEm(CBS, deveDecimal(t, "1000.00", 2), "999999", comp)
	if err != nil {
		t.Fatalf("CalcularEm sem regra: %v", err)
	}
	if semRegra.PercentualReducao.String() != "0.00" || semRegra.AliquotaEfetiva.String() != "8.8123" {
		t.Errorf("sem regra de redução = %s / %s",
			semRegra.PercentualReducao.String(), semRegra.AliquotaEfetiva.String())
	}
}

func TestVigenciaPorCompetenciaComRelogioInjetado(t *testing.T) {
	calc2026 := calculadoraDeTeste(t, time.Date(2026, 12, 31, 23, 59, 0, 0, time.UTC))
	calc2027 := calculadoraDeTeste(t, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))

	res2026, err := calc2026.Calcular(IBS, deveDecimal(t, "1000.00", 2), "010001")
	if err != nil {
		t.Fatalf("Calcular 2026: %v", err)
	}
	if res2026.Competencia.String() != "2026-12" {
		t.Errorf("competência 2026 = %s", res2026.Competencia.String())
	}
	if res2026.Aliquota.String() != "17.7000" {
		t.Errorf("alíquota IBS 2026 = %s, quer 17.7000", res2026.Aliquota.String())
	}
	if res2026.PercentualReducao.String() != "30" {
		t.Errorf("redução IBS 2026 = %s, quer 30", res2026.PercentualReducao.String())
	}
	if res2026.AliquotaEfetiva.String() != "12.3900" {
		t.Errorf("efetiva IBS 2026 = %s, quer 12.3900", res2026.AliquotaEfetiva.String())
	}
	if res2026.Valor.String() != "123.90" {
		t.Errorf("valor IBS 2026 = %s, quer 123.90", res2026.Valor.String())
	}

	res2027, err := calc2027.Calcular(IBS, deveDecimal(t, "1000.00", 2), "010001")
	if err != nil {
		t.Fatalf("Calcular 2027: %v", err)
	}
	if res2027.Competencia.String() != "2027-01" {
		t.Errorf("competência 2027 = %s", res2027.Competencia.String())
	}
	if res2027.Aliquota.String() != "18.0000" {
		t.Errorf("alíquota IBS 2027 = %s, quer 18.0000", res2027.Aliquota.String())
	}
	if res2027.PercentualReducao.String() != "0.00" {
		t.Errorf("redução IBS 2027 = %s, quer 0.00 (regra vencida)", res2027.PercentualReducao.String())
	}
	if res2027.Valor.String() != "180.00" {
		t.Errorf("valor IBS 2027 = %s, quer 180.00", res2027.Valor.String())
	}
}

func TestErrosECasosDeBorda(t *testing.T) {
	calc := calculadoraDeTeste(t, time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC))
	comp := competenciaOuFalha(t, 2026, 6)

	if _, err := calc.CalcularEm(Tributo("XYZ"), deveDecimal(t, "10.00", 2), "", comp); !errors.Is(err, ErrTributoDesconhecido) {
		t.Errorf("tributo desconhecido = %v, quer %v", err, ErrTributoDesconhecido)
	}
	if _, err := calc.CalcularEm(CBS, deveDecimal(t, "-1.00", 2), "", comp); !errors.Is(err, ErrBaseNegativa) {
		t.Errorf("base negativa = %v, quer %v", err, ErrBaseNegativa)
	}
	antes, _ := NovaCompetencia(2025, 12)
	if _, err := calc.CalcularEm(CBS, deveDecimal(t, "10.00", 2), "", antes); !errors.Is(err, ErrAliquotaNaoEncontrada) {
		t.Errorf("competência sem alíquota = %v, quer %v", err, ErrAliquotaNaoEncontrada)
	}
	if _, err := NovaCalculadora(nil, RelogioFixo{}); !errors.Is(err, ErrCatalogoNaoInformado) {
		t.Errorf("catálogo nil = %v, quer %v", err, ErrCatalogoNaoInformado)
	}
	if _, err := NovaCalculadora(catalogoDeTeste(t), nil); !errors.Is(err, ErrRelogioNaoInformado) {
		t.Errorf("relógio nil = %v, quer %v", err, ErrRelogioNaoInformado)
	}

	periodo := periodoOuFalha(t, competenciaOuFalha(t, 2026, 1), nil)
	duplicado := NovoCatalogoEmMemoria([]AliquotaVigente{
		aliquotaOuFalha(t, CBS, "8.0", 1, periodo),
		aliquotaOuFalha(t, CBS, "9.0", 1, periodo),
	}, nil)
	if _, _, err := duplicado.BuscarAliquota(CBS, competenciaOuFalha(t, 2026, 6)); !errors.Is(err, ErrVigenciaAmbiguada) {
		t.Errorf("vigência ambígua = %v, quer %v", err, ErrVigenciaAmbiguada)
	}

	if _, err := NovaAliquota(Tributo("XYZ"), deveDecimal(t, "1", 0), periodo); !errors.Is(err, ErrTributoDesconhecido) {
		t.Errorf("NovaAliquota tributo inválido = %v", err)
	}
	if _, err := NovaAliquota(CBS, deveDecimal(t, "-1", 0), periodo); !errors.Is(err, ErrAliquotaInvalida) {
		t.Errorf("NovaAliquota negativa = %v, quer %v", err, ErrAliquotaInvalida)
	}
	if _, err := NovaReducao(CBS, "", deveDecimal(t, "10", 0), periodo); !errors.Is(err, ErrReducaoInvalida) {
		t.Errorf("NovaReducao sem classificação = %v, quer %v", err, ErrReducaoInvalida)
	}
	if _, err := NovaReducao(CBS, "010001", deveDecimal(t, "101", 0), periodo); !errors.Is(err, ErrReducaoInvalida) {
		t.Errorf("NovaReducao > 100 = %v, quer %v", err, ErrReducaoInvalida)
	}
	fimAntes := competenciaOuFalha(t, 2025, 12)
	inicio := competenciaOuFalha(t, 2026, 1)
	if _, err := NovoPeriodo(inicio, &fimAntes); !errors.Is(err, ErrVigenciaInvalida) {
		t.Errorf("período invertido = %v, quer %v", err, ErrVigenciaInvalida)
	}
}

func TestPropriedadesCalculoTributo(t *testing.T) {
	rng := rand.New(rand.NewSource(2026))
	comp := competenciaOuFalha(t, 2026, 8)
	periodo := periodoOuFalha(t, competenciaOuFalha(t, 2026, 1), nil)
	um := deveDecimal(t, "1", 0)

	for iteracao := 0; iteracao < 300; iteracao++ {
		aliquotaValor, err := DeInteiro(rng.Int63n(1_000_001), 4)
		if err != nil {
			t.Fatalf("DeInteiro alíquota: %v", err)
		}
		reducaoValor, err := DeInteiro(rng.Int63n(10_001), 2)
		if err != nil {
			t.Fatalf("DeInteiro redução: %v", err)
		}
		baseValor, err := DeInteiro(rng.Int63n(1_000_000_00), 2)
		if err != nil {
			t.Fatalf("DeInteiro base: %v", err)
		}
		catalogo := NovoCatalogoEmMemoria(
			[]AliquotaVigente{aliquotaOuFalha(t, CBS, aliquotaValor.String(), 4, periodo)},
			[]ReducaoVigente{reducaoOuFalha(t, CBS, "CLASSE", reducaoValor.String(), 2, periodo)},
		)
		calc, err := NovaCalculadora(catalogo, RelogioFixo{Momento: comp.Inicio()})
		if err != nil {
			t.Fatalf("NovaCalculadora: %v", err)
		}
		resultado, err := calc.Calcular(CBS, baseValor, "CLASSE")
		if err != nil {
			t.Fatalf("Calcular: %v", err)
		}

		baseEsperada, err := baseValor.ArredondarTC1302()
		if err != nil {
			t.Fatalf("ArredondarTC1302 base: %v", err)
		}
		if !resultado.Base.Igual(baseEsperada) || resultado.Base.Escala() != 2 {
			t.Fatalf("base publicada %s difere da esperada %s", resultado.Base.String(), baseEsperada.String())
		}
		if resultado.Aliquota.Escala() != 4 || resultado.AliquotaEfetiva.Escala() != 4 {
			t.Fatalf("alíquotas devem ter 4 casas: %d e %d",
				resultado.Aliquota.Escala(), resultado.AliquotaEfetiva.Escala())
		}
		if resultado.Valor.Escala() != 2 || resultado.Valor.Sinal() < 0 {
			t.Fatalf("valor publicado inválido: %s (escala %d)",
				resultado.Valor.String(), resultado.Valor.Escala())
		}

		fator := um.Subtrair(reducaoValor.PercentualParaFracao())
		efetivaEsperada := aliquotaValor.Arredondar(4).Multiplicar(fator).Arredondar(4)
		if !resultado.AliquotaEfetiva.Igual(efetivaEsperada) {
			t.Fatalf("alíquota efetiva %s difere da esperada %s",
				resultado.AliquotaEfetiva.String(), efetivaEsperada.String())
		}
		if resultado.AliquotaEfetiva.Cmp(resultado.Aliquota) > 0 {
			t.Fatalf("alíquota efetiva %s excede a alíquota %s",
				resultado.AliquotaEfetiva.String(), resultado.Aliquota.String())
		}
		valorEsperado, err := resultado.Base.
			Multiplicar(resultado.AliquotaEfetiva).
			DivisaoPorCem().
			ArredondarTC1302()
		if err != nil {
			t.Fatalf("ArredondarTC1302 do valor: %v", err)
		}
		if !resultado.Valor.Igual(valorEsperado) {
			t.Fatalf("valor %s difere da fórmula base × efetiva ÷ 100 = %s",
				resultado.Valor.String(), valorEsperado.String())
		}
	}
}
