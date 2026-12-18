package simples

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

func dec(t *testing.T, texto string) tributo.Decimal {
	t.Helper()
	d, err := tributo.Parse(texto)
	if err != nil {
		t.Fatalf("Parse(%q): %v", texto, err)
	}
	return d
}

func regimeSNPleno() catalogo.RegimeApuracaoSimples {
	return catalogo.RegimeApuracaoSimples{
		Codigo:                  "SN_PLENO",
		CalculaTributos:         true,
		GeraIBS:                 true,
		DestinoDevido:           catalogo.DestinoDevido,
		DestinoPendenteSuspenso: catalogo.DestinoPendenteSuspenso,
	}
}

func tipoReceitaInterna() catalogo.TipoReceitaBrutaSimples {
	return catalogo.TipoReceitaBrutaSimples{
		Codigo:              1,
		Descricao:           "Receita bruta - interna",
		CompoeReceita:       true,
		FatorReceita:        "1.0",
		ExigeAliquota:       true,
		VedadoNaoTributavel: true,
	}
}

func TestCalcularItemBasico(t *testing.T) {
	base := dec(t, "1000.00")
	is := dec(t, "0.00")
	pIBS := dec(t, "0.0129")
	pCBS := dec(t, "1.1612")
	res := calcularItem(insumoCalculo{
		regime:      regimeSNPleno(),
		tipoReceita: tipoReceitaInterna(),
		baseCalculo: &base,
		valorIS:     &is,
		aliquotas:   parAliquotas{pIBS: &pIBS, pCBS: &pCBS},
	})
	if res.estado != "CALCULADO" || res.motivo != nil {
		t.Fatalf("estado/motivo inesperados: %+v", res)
	}
	trib := res.tributos
	if trib.VRBSNitem != "1000.00" || *trib.VBC != "1000.00" {
		t.Fatalf("base inesperada: %+v", trib)
	}
	if *trib.PIBSSN != "0.0129" || *trib.VIBSSN != "0.13" || *trib.VIBSPendSusp != "0.00" {
		t.Fatalf("IBS inesperado: %+v", trib)
	}
	if *trib.PCBSSN != "1.1612" || *trib.VCBSSN != "11.61" || *trib.VCBSPendSusp != "0.00" {
		t.Fatalf("CBS inesperado: %+v", trib)
	}
	if trib.IS == nil || trib.IS.Valor != "0.00" || *trib.TotalItem != "11.74" {
		t.Fatalf("IS/total inesperados: %+v", trib)
	}
	want := "Receita bruta do Simples Nacional de R$ 1.000,00 (Receita bruta - interna). A base de cálculo utilizada é de R$ 1.000,00, com alíquota efetiva de 1,1612%. Valor devido de R$ 11,61 e pendente/suspenso de R$ 0,00."
	if trib.MemoriaCalculo.CBS != want {
		t.Fatalf("memória CBS=%q", trib.MemoriaCalculo.CBS)
	}
	if !strings.Contains(trib.MemoriaCalculo.IBS, "0,0129%") {
		t.Fatalf("memória IBS=%q", trib.MemoriaCalculo.IBS)
	}
}

func TestCalcularItemCRT2SemIBS(t *testing.T) {
	base := dec(t, "1000.00")
	is := dec(t, "0.00")
	pCBS := dec(t, "1.1612")
	regime := regimeSNPleno()
	regime.Codigo = "SN_SUBLIMITE"
	regime.GeraIBS = false
	res := calcularItem(insumoCalculo{
		regime:      regime,
		tipoReceita: tipoReceitaInterna(),
		baseCalculo: &base,
		valorIS:     &is,
		aliquotas:   parAliquotas{pCBS: &pCBS},
	})
	trib := res.tributos
	if trib.PIBSSN != nil || trib.VIBSSN != nil || trib.VIBSPendSusp != nil || trib.MemoriaCalculo.IBS != "" {
		t.Fatalf("CRT=2 não deveria gerar IBS: %+v", trib)
	}
	if *trib.TotalItem != "11.61" || *trib.VCBSSN != "11.61" {
		t.Fatalf("CBS/total inesperados: %+v", trib)
	}
}

func TestCalcularItemRegimePendente(t *testing.T) {
	base := dec(t, "1000.00")
	is := dec(t, "0.00")
	pIBS := dec(t, "0.0129")
	pCBS := dec(t, "1.1612")
	regime := regimeSNPleno()
	regime.Codigo = "PENDENTE"
	regime.DestinoDevido = catalogo.DestinoPendenteSuspenso
	regime.DestinoPendenteSuspenso = catalogo.DestinoZero
	res := calcularItem(insumoCalculo{
		regime:      regime,
		tipoReceita: tipoReceitaInterna(),
		baseCalculo: &base,
		valorIS:     &is,
		aliquotas:   parAliquotas{pIBS: &pIBS, pCBS: &pCBS},
	})
	trib := res.tributos
	if *trib.VIBSSN != "0.00" || *trib.VIBSPendSusp != "0.13" {
		t.Fatalf("IBS pendente inesperado: %+v", trib)
	}
	if *trib.VCBSSN != "0.00" || *trib.VCBSPendSusp != "11.61" {
		t.Fatalf("CBS pendente inesperado: %+v", trib)
	}
	if *trib.TotalItem != "0.00" {
		t.Fatalf("total deveria ser zero no regime pendente: %+v", trib)
	}
}

func TestCalcularItemFatorReceitaMeio(t *testing.T) {
	base := dec(t, "1000.00")
	pIBS := dec(t, "1.0000")
	pCBS := dec(t, "2.0000")
	tipo := tipoReceitaInterna()
	tipo.FatorReceita = "0.5"
	res := calcularItem(insumoCalculo{
		regime:      regimeSNPleno(),
		tipoReceita: tipo,
		baseCalculo: &base,
		aliquotas:   parAliquotas{pIBS: &pIBS, pCBS: &pCBS},
	})
	trib := res.tributos
	if *trib.VBC != "500.00" || *trib.VIBSSN != "5.00" || *trib.VCBSSN != "10.00" {
		t.Fatalf("fator 0,5 inesperado: %+v", trib)
	}
	if *trib.TotalItem != "15.00" {
		t.Fatalf("total=%s", *trib.TotalItem)
	}
}

func TestCalcularItemCompraGovernamental(t *testing.T) {
	base := dec(t, "1000.00")
	pIBS := dec(t, "0.0129")
	pCBS := dec(t, "1.1612")
	tpUniao := 1
	resUniao := calcularItem(insumoCalculo{
		regime:      regimeSNPleno(),
		tipoReceita: tipoReceitaInterna(),
		baseCalculo: &base,
		aliquotas:   parAliquotas{pIBS: &pIBS, pCBS: &pCBS},
		tpEnteGov:   &tpUniao,
	})
	if *resUniao.tributos.PIBSSN != "0.00" || *resUniao.tributos.PCBSSN != "1.1741" {
		t.Fatalf("União inesperado: %+v", resUniao.tributos)
	}
	if *resUniao.tributos.VCBSSN != "11.74" {
		t.Fatalf("CBS União=%s", *resUniao.tributos.VCBSSN)
	}

	tpEstado := 2
	fator := dec(t, "0.1")
	resEstado := calcularItem(insumoCalculo{
		regime:         regimeSNPleno(),
		tipoReceita:    tipoReceitaInterna(),
		baseCalculo:    &base,
		aliquotas:      parAliquotas{pIBS: &pIBS, pCBS: &pCBS},
		tpEnteGov:      &tpEstado,
		fatorTransicao: &fator,
	})
	if *resEstado.tributos.PIBSSN != "0.129" || *resEstado.tributos.PCBSSN != "1.0451" {
		t.Fatalf("Estado inesperado: %+v", resEstado.tributos)
	}
}

func TestCalcularItemNaoCalculado(t *testing.T) {
	base := dec(t, "500.00")
	res := calcularItem(insumoCalculo{
		regime:      regimeSNPleno(),
		tipoReceita: tipoReceitaInterna(),
		baseCalculo: &base,
		motivoNaoCalculo: &MotivoEstadoOut{
			Codigo:    "CATIVSN_AUSENTE",
			Descricao: "sem atividade",
		},
	})
	if res.estado != "NAO_CALCULADO" || res.motivo == nil || res.motivo.Codigo != "CATIVSN_AUSENTE" {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	if res.tributos.VRBSNitem != "500.00" || res.tributos.VBC != nil || res.tributos.TotalItem != nil {
		t.Fatalf("tribCalc de NAO_CALCULADO inesperado: %+v", res.tributos)
	}
}

func TestTotalizarIgnoraErrosEIncluiNaoCalculadoNaReceita(t *testing.T) {
	v1 := "100.00"
	v2 := "50.00"
	vbc1 := "100.00"
	vi1 := "1.00"
	vp1 := "0.00"
	vc1 := "2.00"
	vcp1 := "0.00"
	is1 := "3.00"
	tot1 := "6.00"
	objetos := []ObjetoOut{
		{NObj: 1, EstadoItem: "CALCULADO", TribCalc: &TributosOut{
			VRBSNitem: v1, VBC: &vbc1, VIBSSN: &vi1, VIBSPendSusp: &vp1,
			VCBSSN: &vc1, VCBSPendSusp: &vcp1, IS: &ImpostoSeletivo{Valor: is1}, TotalItem: &tot1,
		}},
		{NObj: 2, EstadoItem: "NAO_CALCULADO", TribCalc: &TributosOut{VRBSNitem: v2}},
		{NObj: 3, EstadoItem: "INCONSISTENCIA_ENTRADA"},
	}
	total := totalizar(objetos)
	if total == nil {
		t.Fatal("total nil")
	}
	if *total.VRBSNtot != "150.00" || *total.VBC != "100.00" || *total.VIBSSNtot != "1.00" {
		t.Fatalf("totais inesperados: %+v", total)
	}
	if *total.TotalTributos != "6.00" || *total.TotalIs != "3.00" {
		t.Fatalf("total tributos inesperado: %+v", total)
	}
	if totalizar([]ObjetoOut{{NObj: 1, EstadoItem: "INCONSISTENCIA_ENTRADA"}}) != nil {
		t.Fatal("total deveria ser nil sem itens com tribCalc")
	}
}

func TestFormatacaoEMascara(t *testing.T) {
	casos := []struct {
		texto string
		ok    bool
	}{
		{"1000.00", true}, {"0", true}, {"1234567890123.45", true},
		{"-1.00", false}, {"1.234", false}, {"1e3", false}, {"", false},
	}
	for _, caso := range casos {
		if got := formatoValor(caso.texto); got != caso.ok {
			t.Fatalf("formatoValor(%q)=%v, esperado %v", caso.texto, got, caso.ok)
		}
	}
	if _, motivo, ok := validarAliquotaTexto("-1.0"); ok || motivo != "negativo" {
		t.Fatalf("alíquota negativa: ok=%v motivo=%q", ok, motivo)
	}
	if formatoAliquota("1.") || formatoAliquota("1234") || formatoAliquota("1.00000000000000000000000000000000000") {
		t.Fatal("formatos inválidos aceitos")
	}
	if got := formatarMoedaBR(dec(t, "1234567.89")); got != "1.234.567,89" {
		t.Fatalf("moeda BR=%q", got)
	}
	if got := formatarPercentualBR(dec(t, "1.04508")); got != "1,0451" {
		t.Fatalf("percentual BR=%q", got)
	}
}

func TestDecimalZeroEscalas(t *testing.T) {
	if got := decimalZero(2); got.Escala() != 2 || got.String() != "0.00" {
		t.Fatalf("decimalZero(2) = %s (escala %d)", got.String(), got.Escala())
	}
	if got := decimalZero(-1); got.Sinal() != 0 || got.Escala() != 0 {
		t.Fatalf("decimalZero(-1) = %s (escala %d), quer zero", got.String(), got.Escala())
	}
}
