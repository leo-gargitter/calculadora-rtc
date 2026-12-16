package tributo

import (
	"errors"
	"math/rand"
	"testing"
)

func TestArredondamentoTC0302(t *testing.T) {
	casos := []struct {
		entrada string
		saida   string
	}{
		{"12.345", "12.34"},
		{"12.355", "12.36"},
		{"0.005", "0.00"},
		{"0.015", "0.02"},
		{"999.99", "999.99"},
		{"-999.99", "-999.99"},
	}
	for _, caso := range casos {
		resultado, err := deveParse(t, caso.entrada).ArredondarTC0302()
		if err != nil {
			t.Fatalf("ArredondarTC0302(%q): %v", caso.entrada, err)
		}
		if resultado.String() != caso.saida || resultado.Escala() != EscalaTC0302 {
			t.Errorf("ArredondarTC0302(%q) = %s (escala %d), quer %s",
				caso.entrada, resultado.String(), resultado.Escala(), caso.saida)
		}
	}

	for _, entrada := range []string{"1000.00", "-1000.00", "10000000000"} {
		if _, err := deveParse(t, entrada).ArredondarTC0302(); !errors.Is(err, ErrValorForaDoLimite) {
			t.Errorf("ArredondarTC0302(%q) retornou %v, quer %v", entrada, err, ErrValorForaDoLimite)
		}
	}

	texto, err := deveParse(t, "12.345").FormatarTC0302()
	if err != nil || texto != "12.34" {
		t.Errorf("FormatarTC0302 = %q, %v; quer %q", texto, err, "12.34")
	}
}

func TestArredondamentoTC1302(t *testing.T) {
	casos := []struct {
		entrada string
		saida   string
	}{
		{"1.005", "1.00"},
		{"1.015", "1.02"},
		{"88.123", "88.12"},
		{"9999999999999.99", "9999999999999.99"},
		{"-9999999999999.99", "-9999999999999.99"},
	}
	for _, caso := range casos {
		resultado, err := deveParse(t, caso.entrada).ArredondarTC1302()
		if err != nil {
			t.Fatalf("ArredondarTC1302(%q): %v", caso.entrada, err)
		}
		if resultado.String() != caso.saida || resultado.Escala() != EscalaTC1302 {
			t.Errorf("ArredondarTC1302(%q) = %s (escala %d), quer %s",
				caso.entrada, resultado.String(), resultado.Escala(), caso.saida)
		}
	}

	for _, entrada := range []string{"10000000000000.00", "-10000000000000.00"} {
		if _, err := deveParse(t, entrada).ArredondarTC1302(); !errors.Is(err, ErrValorForaDoLimite) {
			t.Errorf("ArredondarTC1302(%q) retornou %v, quer %v", entrada, err, ErrValorForaDoLimite)
		}
	}

	texto, err := deveParse(t, "88.123").FormatarTC1302()
	if err != nil || texto != "88.12" {
		t.Errorf("FormatarTC1302 = %q, %v; quer %q", texto, err, "88.12")
	}
}

func TestFormatarAliquota(t *testing.T) {
	casos := []struct {
		entrada string
		saida   string
	}{
		{"8.8123", "8.8123"},
		{"8.8120", "8.812"},
		{"8.8100", "8.81"},
		{"8.8000", "8.80"},
		{"8.81239", "8.8124"},
		{"60", "60.00"},
		{"0.05", "0.05"},
		{"100", "100.00"},
	}
	for _, caso := range casos {
		saida := deveParse(t, caso.entrada).FormatarAliquota()
		if saida != caso.saida {
			t.Errorf("FormatarAliquota(%q) = %q, quer %q", caso.entrada, saida, caso.saida)
		}
	}
}

func TestFormatarQuantidade(t *testing.T) {
	casos := []struct {
		entrada string
		saida   string
	}{
		{"1000.000", "1000"},
		{"55.55", "55.5500"},
		{"0.0001", "0.0001"},
		{"55.55555", "55.5556"},
		{"55.55545", "55.5554"},
		{"0", "0"},
	}
	for _, caso := range casos {
		if saida := deveParse(t, caso.entrada).FormatarQuantidade(); saida != caso.saida {
			t.Errorf("FormatarQuantidade(%q) = %q, quer %q", caso.entrada, saida, caso.saida)
		}
	}
}

func TestRateioValorFiscal(t *testing.T) {
	parcelas := []Decimal{
		deveParse(t, "0.333"),
		deveParse(t, "0.333"),
		deveParse(t, "0.334"),
	}
	resultado, err := RatearValorFiscal(parcelas)
	if err != nil {
		t.Fatalf("RatearValorFiscal: %v", err)
	}
	esperado := []string{"0.33", "0.33", "0.34"}
	soma := deveDecimal(t, "0.00", 2)
	for i, p := range resultado {
		if p.String() != esperado[i] || p.Escala() != 2 {
			t.Errorf("parcela %d = %s (escala %d), quer %s", i, p.String(), p.Escala(), esperado[i])
		}
		soma = soma.Somar(p)
	}
	if soma.String() != "1.00" {
		t.Errorf("soma das parcelas = %s, quer 1.00", soma.String())
	}

	empatadas := []Decimal{
		deveParse(t, "0.005"),
		deveParse(t, "0.005"),
		deveParse(t, "0.005"),
	}
	rateio, err := RatearValorFiscal(empatadas)
	if err != nil {
		t.Fatalf("RatearValorFiscal empatadas: %v", err)
	}
	esperadoEmpate := []string{"0.01", "0.01", "0.00"}
	for i, p := range rateio {
		if p.String() != esperadoEmpate[i] {
			t.Errorf("empate parcela %d = %s, quer %s", i, p.String(), esperadoEmpate[i])
		}
	}

	if _, err := RatearValorFiscal(nil); !errors.Is(err, ErrParcelasInvalidas) {
		t.Errorf("rateio vazio retornou %v, quer %v", err, ErrParcelasInvalidas)
	}
	if _, err := RatearValorFiscal([]Decimal{deveParse(t, "-0.01")}); !errors.Is(err, ErrParcelasInvalidas) {
		t.Errorf("rateio negativo retornou %v, quer %v", err, ErrParcelasInvalidas)
	}
}

func TestPropriedadesRateio(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	for iteracao := 0; iteracao < 300; iteracao++ {
		quantidade := rng.Intn(8) + 1
		parcelas := make([]Decimal, quantidade)
		totalExato, err := Zero(2)
		if err != nil {
			t.Fatalf("Zero: %v", err)
		}
		for i := range parcelas {
			milesimos := rng.Int63n(100_000)
			parcela, err := DeInteiro(milesimos, 3)
			if err != nil {
				t.Fatalf("DeInteiro: %v", err)
			}
			parcelas[i] = parcela
			totalExato = totalExato.Somar(parcela)
		}
		total, err := totalExato.ArredondarTC1302()
		if err != nil {
			t.Fatalf("ArredondarTC1302: %v", err)
		}
		rateio, err := RatearValorFiscal(parcelas)
		if err != nil {
			t.Fatalf("RatearValorFiscal: %v", err)
		}
		soma := deveDecimal(t, "0.00", 2)
		for i, p := range rateio {
			if p.Escala() != 2 || p.Sinal() < 0 {
				t.Fatalf("parcela %d inválida: %s (escala %d)", i, p.String(), p.Escala())
			}
			soma = soma.Somar(p)
		}
		if !soma.Igual(total) {
			t.Fatalf("soma do rateio %s difere do total %s", soma.String(), total.String())
		}
		for i := range parcelas {
			diferenca := parcelas[i].Subtrair(rateio[i]).Abs()
			centavo := deveDecimal(t, "0.01", 2)
			if diferenca.Cmp(centavo) >= 0 {
				t.Fatalf("parcela %d divergiu mais de um centavo: exata %s, rateada %s",
					i, parcelas[i].String(), rateio[i].String())
			}
		}
	}
}
