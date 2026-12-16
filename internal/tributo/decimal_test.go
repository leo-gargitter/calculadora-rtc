package tributo

import (
	"math/rand"
	"testing"
)

func deveDecimal(t *testing.T, valor string, escala int) Decimal {
	t.Helper()
	d, err := DeTexto(valor, escala)
	if err != nil {
		t.Fatalf("DeTexto(%q, %d): %v", valor, escala, err)
	}
	return d
}

func deveParse(t *testing.T, valor string) Decimal {
	t.Helper()
	d, err := Parse(valor)
	if err != nil {
		t.Fatalf("Parse(%q): %v", valor, err)
	}
	return d
}

func TestParsePreservaEscala(t *testing.T) {
	casos := []struct {
		texto  string
		escala int
		saida  string
	}{
		{"0.00", 2, "0.00"},
		{"8.8123", 4, "8.8123"},
		{"1.2300", 4, "1.2300"},
		{"-0.005", 3, "-0.005"},
		{"42", 0, "42"},
		{"-0.00", 2, "0.00"},
	}
	for _, caso := range casos {
		d, err := Parse(caso.texto)
		if err != nil {
			t.Fatalf("Parse(%q): %v", caso.texto, err)
		}
		if d.Escala() != caso.escala {
			t.Errorf("Parse(%q).Escala() = %d, quer %d", caso.texto, d.Escala(), caso.escala)
		}
		if d.String() != caso.saida {
			t.Errorf("Parse(%q).String() = %q, quer %q", caso.texto, d.String(), caso.saida)
		}
	}

	invalidos := []string{"", "1e3", "1.", ".5", "1.2.3", "abc", "+", "--1", "1,23"}
	for _, texto := range invalidos {
		if _, err := Parse(texto); err == nil {
			t.Errorf("Parse(%q) deveria falhar", texto)
		}
	}
}

func TestArredondamentoHalfEven(t *testing.T) {
	casos := []struct {
		entrada string
		escala  int
		saida   string
	}{
		{"0.005", 2, "0.00"},
		{"0.015", 2, "0.02"},
		{"0.025", 2, "0.02"},
		{"0.035", 2, "0.04"},
		{"-0.005", 2, "0.00"},
		{"-0.015", 2, "-0.02"},
		{"2.5", 0, "2"},
		{"3.5", 0, "4"},
		{"-2.5", 0, "-2"},
	}
	for _, caso := range casos {
		entrada := deveParse(t, caso.entrada)
		saida := entrada.Arredondar(caso.escala)
		if saida.String() != caso.saida {
			t.Errorf("%s arredondado para %d = %s, quer %s", caso.entrada, caso.escala, saida.String(), caso.saida)
		}
		if saida.Escala() != caso.escala {
			t.Errorf("%s arredondado para %d tem escala %d", caso.entrada, caso.escala, saida.Escala())
		}
	}
}

func TestOperacoesExatasEEscala(t *testing.T) {
	a := deveDecimal(t, "10.10", 2)
	b := deveDecimal(t, "0.025", 3)

	soma := a.Somar(b)
	if soma.String() != "10.125" || soma.Escala() != 3 {
		t.Errorf("soma = %s (escala %d), quer 10.125 (escala 3)", soma.String(), soma.Escala())
	}
	sub := soma.Subtrair(b)
	if !sub.Igual(a) {
		t.Errorf("(a+b)-b = %s, quer %s", sub.String(), a.String())
	}

	produto := a.Multiplicar(b)
	if produto.Escala() != 5 || produto.String() != "0.25250" {
		t.Errorf("produto = %s (escala %d), quer 0.25250 (escala 5)", produto.String(), produto.Escala())
	}

	fracao := a.PercentualParaFracao()
	if fracao.String() != "0.1010" || fracao.Escala() != 4 {
		t.Errorf("percentual para fração = %s (escala %d)", fracao.String(), fracao.Escala())
	}
	volta := fracao.FracaoParaPercentual()
	if !volta.Igual(a) {
		t.Errorf("fração de volta para percentual = %s, quer %s", volta.String(), a.String())
	}

	divididoPorCem := a.DivisaoPorCem()
	if divididoPorCem.String() != "0.1010" || divididoPorCem.Escala() != 4 {
		t.Errorf("divisão por cem = %s (escala %d), quer 0.1010 (escala 4)",
			divididoPorCem.String(), divididoPorCem.Escala())
	}

	if arredondado := deveDecimal(t, "1.005", 2); arredondado.String() != "1.00" {
		t.Errorf("DeTexto(1.005, 2) = %s, quer 1.00", arredondado.String())
	}
	if arredondado := deveDecimal(t, " 1.015 ", 2); arredondado.String() != "1.02" {
		t.Errorf("DeTexto(1.015, 2) = %s, quer 1.02", arredondado.String())
	}

	um := deveDecimal(t, "1", 0)
	tres := deveDecimal(t, "3", 0)
	div, err := um.Dividir(tres, 4)
	if err != nil {
		t.Fatalf("divisão: %v", err)
	}
	if div.String() != "0.3333" {
		t.Errorf("1/3 com 4 casas = %s, quer 0.3333", div.String())
	}
	dois := deveDecimal(t, "2", 0)
	div2, err := dois.Dividir(tres, 4)
	if err != nil {
		t.Fatalf("divisão: %v", err)
	}
	if div2.String() != "0.6667" {
		t.Errorf("2/3 com 4 casas = %s, quer 0.6667", div2.String())
	}

	zero := deveDecimal(t, "0", 2)
	if _, err := um.Dividir(zero, 2); err != ErrDivisaoPorZero {
		t.Errorf("divisão por zero retornou %v, quer %v", err, ErrDivisaoPorZero)
	}
	if _, err := DeInteiro(1, -1); err != ErrEscalaInvalida {
		t.Errorf("escala negativa retornou %v, quer %v", err, ErrEscalaInvalida)
	}
}

func TestTruncar(t *testing.T) {
	casos := []struct {
		entrada string
		escala  int
		saida   string
	}{
		{"1.999", 2, "1.99"},
		{"1.999", 0, "1"},
		{"-1.999", 2, "-1.99"},
		{"1.00", 4, "1.0000"},
	}
	for _, caso := range casos {
		resultado := deveParse(t, caso.entrada).Truncar(caso.escala)
		if resultado.String() != caso.saida {
			t.Errorf("Truncar(%s, %d) = %s, quer %s", caso.entrada, caso.escala, resultado.String(), caso.saida)
		}
	}
}

func TestPropriedadesDecimal(t *testing.T) {
	rng := rand.New(rand.NewSource(20261216))
	for iteracao := 0; iteracao < 500; iteracao++ {
		aCents := rng.Int63n(200_000_000) - 100_000_000
		bCents := rng.Int63n(200_000_000) - 100_000_000
		a, err := DeInteiro(aCents, 2)
		if err != nil {
			t.Fatalf("DeInteiro: %v", err)
		}
		b, err := DeInteiro(bCents, 2)
		if err != nil {
			t.Fatalf("DeInteiro: %v", err)
		}

		if volta, err := Parse(a.String()); err != nil || !volta.Igual(a) || volta.Escala() != a.Escala() {
			t.Fatalf("round-trip de %s falhou: %v (%v)", a.String(), volta, err)
		}
		if r := a.Arredondar(a.Escala()); !r.Igual(a) || r.Escala() != a.Escala() {
			t.Fatalf("arredondamento idempotente falhou para %s", a.String())
		}
		if a.Somar(b).String() != b.Somar(a).String() {
			t.Fatalf("soma não comutativa para %s e %s", a.String(), b.String())
		}
		if !a.Somar(b).Subtrair(b).Igual(a) {
			t.Fatalf("(a+b)-b != a para %s e %s", a.String(), b.String())
		}

		produto := a.Multiplicar(b)
		if produto.Escala() != a.Escala()+b.Escala() {
			t.Fatalf("escala do produto = %d, quer %d", produto.Escala(), a.Escala()+b.Escala())
		}
		if !produto.PercentualParaFracao().FracaoParaPercentual().Igual(produto) {
			t.Fatalf("conversão percentual/fração não preservou valor de %s", produto.String())
		}

		truncado := a.Truncar(2)
		resto := a.Subtrair(truncado).Abs()
		centavo := deveDecimal(t, "0.01", 2)
		if resto.Cmp(centavo) >= 0 {
			t.Fatalf("resto do truncamento = %s, deve ser menor que 0.01", resto.String())
		}
	}
}

func TestPropriedadesArredondamento(t *testing.T) {
	rng := rand.New(rand.NewSource(301))
	for iteracao := 0; iteracao < 500; iteracao++ {
		casas := rng.Intn(8) + 1
		digitos := rng.Int63n(1_000_000)
		texto := formatarInteiroComCasas(digitos, casas)
		if rng.Intn(2) == 0 {
			texto = "-" + texto
		}
		d, err := Parse(texto)
		if err != nil {
			t.Fatalf("Parse(%q): %v", texto, err)
		}
		for escala := 0; escala <= 4; escala++ {
			r := d.Arredondar(escala)
			if r.Escala() != escala {
				t.Fatalf("escala de %s arredondado para %d = %d", texto, escala, r.Escala())
			}
			if rr := r.Arredondar(escala); !rr.Igual(r) {
				t.Fatalf("arredondamento não idempotente para %s em %d", texto, escala)
			}
			metade, err := DeInteiro(5, escala+1)
			if err != nil {
				t.Fatalf("DeInteiro: %v", err)
			}
			diferenca := d.Subtrair(r).Abs()
			if diferenca.Cmp(metade) > 0 {
				t.Fatalf("diferença %s excede metade da unidade para %s em %d", diferenca.String(), texto, escala)
			}
		}
	}
}

func formatarInteiroComCasas(valor int64, casas int) string {
	fator := int64(1)
	for i := 0; i < casas; i++ {
		fator *= 10
	}
	inteiro := valor / fator
	fracionario := valor % fator
	texto := ""
	if inteiro == 0 {
		texto = "0"
	} else {
		for v := inteiro; v > 0; v /= 10 {
			texto = string(rune('0'+v%10)) + texto
		}
	}
	texto += "."
	for i := casas - 1; i >= 0; i-- {
		divisor := int64(1)
		for j := 0; j < i; j++ {
			divisor *= 10
		}
		texto += string(rune('0' + (fracionario/divisor)%10))
	}
	return texto
}
