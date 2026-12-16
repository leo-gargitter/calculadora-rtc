package simples

import (
	"fmt"
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

func decimalZero(escala int) tributo.Decimal {
	d, err := tributo.Zero(escala)
	if err != nil {
		panic(err)
	}
	return d
}

func decimalDeTexto(texto string) (tributo.Decimal, error) {
	return tributo.Parse(strings.TrimSpace(texto))
}

func formatarMoeda(d tributo.Decimal) string {
	return d.ArredondarValorFiscal().String()
}

func formatarMoedaBR(d tributo.Decimal) string {
	texto := d.ArredondarValorFiscal().String()
	partes := strings.SplitN(texto, ".", 2)
	inteiro := partes[0]
	negativo := strings.HasPrefix(inteiro, "-")
	if negativo {
		inteiro = inteiro[1:]
	}
	var grupos []string
	for len(inteiro) > 3 {
		grupos = append([]string{inteiro[len(inteiro)-3:]}, grupos...)
		inteiro = inteiro[:len(inteiro)-3]
	}
	grupos = append([]string{inteiro}, grupos...)
	resultado := strings.Join(grupos, ".")
	if negativo {
		resultado = "-" + resultado
	}
	if len(partes) == 2 {
		resultado += "," + partes[1]
	}
	return resultado
}

// formatarPercentualBR reproduz o DecimalFormat "#,##0.00##" (pt-BR) usado na
// memória de cálculo: 2 a 4 casas decimais, HALF_EVEN.
func formatarPercentualBR(d tributo.Decimal) string {
	arredondado := d.Arredondar(4)
	texto := arredondado.String()
	partes := strings.SplitN(texto, ".", 2)
	inteiro := partes[0]
	fracao := ""
	if len(partes) == 2 {
		fracao = partes[1]
	}
	for len(fracao) > 2 && strings.HasSuffix(fracao, "0") {
		fracao = fracao[:len(fracao)-1]
	}
	for len(fracao) < 2 {
		fracao += "0"
	}
	return inteiro + "," + fracao
}

func formatarAliquota(d tributo.Decimal) string {
	return d.FormatarAliquota()
}

type parAliquotas struct {
	pIBS *tributo.Decimal
	pCBS *tributo.Decimal
}

type resultadoCalculo struct {
	estado   string
	motivo   *MotivoEstadoOut
	tributos *TributosOut
}

type insumoCalculo struct {
	regime           catalogo.RegimeApuracaoSimples
	tipoReceita      catalogo.TipoReceitaBrutaSimples
	motivoNaoCalculo *MotivoEstadoOut
	baseCalculo      *tributo.Decimal
	valorIS          *tributo.Decimal
	aliquotas        parAliquotas
	tpEnteGov        *int
	fatorTransicao   *tributo.Decimal
	casasAliquota    *int
}

type valorTributo struct {
	devido       tributo.Decimal
	pendenteSusp tributo.Decimal
}

func defaultZero(v *tributo.Decimal) tributo.Decimal {
	if v == nil {
		return decimalZero(0)
	}
	return *v
}

func aplicarDeslocamentoCbsIbs(a parAliquotas, tpEnteGov *int, fator *tributo.Decimal) parAliquotas {
	if tpEnteGov == nil || (a.pIBS == nil && a.pCBS == nil) {
		return a
	}
	pIbs := defaultZero(a.pIBS)
	pCbs := defaultZero(a.pCBS)
	if *tpEnteGov == 1 {
		zero := decimalZero(0)
		return parAliquotas{pIBS: &zero, pCBS: ptrDecimal(pCbs.Somar(pIbs))}
	}
	if fator == nil {
		return a
	}
	um := decimalDeInteiro(1)
	pIbsTransformada := pIbs.Somar(fator.Multiplicar(pCbs))
	pCbsTransformada := um.Subtrair(*fator).Multiplicar(pCbs)
	return parAliquotas{pIBS: &pIbsTransformada, pCBS: &pCbsTransformada}
}

func decimalDeInteiro(v int64) tributo.Decimal {
	d, err := tributo.DeInteiro(v, 0)
	if err != nil {
		panic(err)
	}
	return d
}

func ptrDecimal(d tributo.Decimal) *tributo.Decimal {
	return &d
}

func arredondarAliquotasLeiaute(a parAliquotas, casas *int) parAliquotas {
	if casas == nil {
		return a
	}
	var pIbs, pCbs *tributo.Decimal
	if a.pIBS != nil {
		v := a.pIBS.Arredondar(*casas)
		pIbs = &v
	}
	if a.pCBS != nil {
		v := a.pCBS.Arredondar(*casas)
		pCbs = &v
	}
	return parAliquotas{pIBS: pIbs, pCBS: pCbs}
}

func multiplicarTributo(vRBSN, fatorReceita tributo.Decimal, aliquota *tributo.Decimal) tributo.Decimal {
	if aliquota == nil || fatorReceita.Sinal() == 0 {
		return decimalZero(0)
	}
	return vRBSN.Multiplicar(fatorReceita).Multiplicar(aliquota.PercentualParaFracao())
}

func repartir(regime catalogo.RegimeApuracaoSimples, valor tributo.Decimal, pendenteSuspenso bool) valorTributo {
	destino := regime.DestinoDevido
	if pendenteSuspenso {
		destino = regime.DestinoPendenteSuspenso
	}
	zero := decimalZero(valor.Escala())
	switch destino {
	case catalogo.DestinoDevido:
		return valorTributo{devido: valor, pendenteSusp: zero}
	case catalogo.DestinoPendenteSuspenso:
		return valorTributo{devido: zero, pendenteSusp: valor}
	default:
		return valorTributo{devido: zero, pendenteSusp: zero}
	}
}

func memoriaCalculo(tipoReceita catalogo.TipoReceitaBrutaSimples, vRBSN, vBC tributo.Decimal, aliquota *tributo.Decimal, valor valorTributo) string {
	aliq := decimalZero(0)
	if aliquota != nil {
		aliq = *aliquota
	}
	return fmt.Sprintf("Receita bruta do Simples Nacional de R$ %s (%s). A base de cálculo utilizada é de R$ %s, com alíquota efetiva de %s%%. Valor devido de R$ %s e pendente/suspenso de R$ %s.",
		formatarMoedaBR(vRBSN), tipoReceita.Descricao, formatarMoedaBR(vBC),
		formatarPercentualBR(aliq), formatarMoedaBR(valor.devido), formatarMoedaBR(valor.pendenteSusp))
}

func calcularItem(insumo insumoCalculo) resultadoCalculo {
	tipoReceita := insumo.tipoReceita
	vRBSN := decimalZero(2)
	if tipoReceita.CompoeReceita {
		base := defaultZero(insumo.baseCalculo)
		if tipoReceita.ISCompoeReceita && insumo.valorIS != nil {
			base = base.Somar(*insumo.valorIS)
		}
		vRBSN = base.ArredondarValorFiscal()
	}

	motivo := insumo.motivoNaoCalculo
	if !insumo.regime.CalculaTributos {
		motivo = motivoRegimeSomenteReceita()
	}
	if motivo != nil {
		return resultadoCalculo{
			estado: "NAO_CALCULADO",
			motivo: motivo,
			tributos: &TributosOut{
				VRBSNitem:       formatarMoeda(vRBSN),
				TpRBSN:          tipoReceita.Codigo,
				TpRBSNDescricao: tipoReceita.Descricao,
			},
		}
	}

	fatorReceita, err := decimalDeTexto(tipoReceita.FatorReceita)
	if err != nil {
		fatorReceita = decimalZero(0)
	}
	aliquotas := arredondarAliquotasLeiaute(
		aplicarDeslocamentoCbsIbs(insumo.aliquotas, insumo.tpEnteGov, insumo.fatorTransicao),
		insumo.casasAliquota)

	vBC := vRBSN.Multiplicar(fatorReceita).ArredondarValorFiscal()
	valorIbs := multiplicarTributo(vRBSN, fatorReceita, aliquotas.pIBS).ArredondarValorFiscal()
	valorCbs := multiplicarTributo(vRBSN, fatorReceita, aliquotas.pCBS).ArredondarValorFiscal()

	geraIbs := insumo.regime.GeraIBS
	var ibs valorTributo
	if geraIbs {
		ibs = repartir(insumo.regime, valorIbs, tipoReceita.PendenteSuspenso)
	}
	cbs := repartir(insumo.regime, valorCbs, tipoReceita.PendenteSuspenso)

	total := decimalZero(2)
	if geraIbs {
		total = total.Somar(ibs.devido)
	}
	total = total.Somar(cbs.devido)
	var isOut *ImpostoSeletivo
	if insumo.valorIS != nil {
		isOut = &ImpostoSeletivo{Valor: formatarMoeda(*insumo.valorIS)}
		total = total.Somar(*insumo.valorIS)
	}

	trib := &TributosOut{
		VRBSNitem:       formatarMoeda(vRBSN),
		TpRBSN:          tipoReceita.Codigo,
		TpRBSNDescricao: tipoReceita.Descricao,
		VBC:             ptrString(formatarMoeda(vBC)),
		IS:              isOut,
		TotalItem:       ptrString(formatarMoeda(total)),
	}
	if geraIbs {
		trib.PIBSSN = ptrString(formatarAliquota(decimalZeroSeNil(aliquotas.pIBS)))
		trib.VIBSSN = ptrString(formatarMoeda(ibs.devido))
		trib.VIBSPendSusp = ptrString(formatarMoeda(ibs.pendenteSusp))
	}
	trib.PCBSSN = ptrString(formatarAliquota(decimalZeroSeNil(aliquotas.pCBS)))
	trib.VCBSSN = ptrString(formatarMoeda(cbs.devido))
	trib.VCBSPendSusp = ptrString(formatarMoeda(cbs.pendenteSusp))

	memoria := &MemoriaOut{CBS: memoriaCalculo(tipoReceita, vRBSN, vBC, aliquotas.pCBS, cbs)}
	if geraIbs {
		memoria.IBS = memoriaCalculo(tipoReceita, vRBSN, vBC, aliquotas.pIBS, ibs)
	}
	trib.MemoriaCalculo = memoria

	return resultadoCalculo{estado: "CALCULADO", tributos: trib}
}

func decimalZeroSeNil(v *tributo.Decimal) tributo.Decimal {
	if v == nil {
		return decimalZero(0)
	}
	return *v
}

func ptrString(s string) *string { return &s }

func motivoRegimeSomenteReceita() *MotivoEstadoOut {
	return &MotivoEstadoOut{
		Codigo:    "REGIME_SOMENTE_RECEITA",
		Descricao: "O optante apura o IBS e a CBS pelo regime regular, fora do Simples Nacional; o item leva ao Simples apenas a receita bruta.",
	}
}

func totalizar(objetos []ObjetoOut) *TotalOut {
	comTrib := make([]*TributosOut, 0, len(objetos))
	for i := range objetos {
		if objetos[i].TribCalc != nil {
			comTrib = append(comTrib, objetos[i].TribCalc)
		}
	}
	if len(comTrib) == 0 {
		return nil
	}

	somarPresentes := func(valor func(*TributosOut) *string) *string {
		total := decimalZero(2)
		encontrado := false
		for _, t := range comTrib {
			v := valor(t)
			if v == nil {
				continue
			}
			d, err := decimalDeTexto(*v)
			if err != nil {
				continue
			}
			total = total.Somar(d)
			encontrado = true
		}
		if !encontrado {
			return nil
		}
		return ptrString(formatarMoeda(total))
	}

	vRBSNtot := somarPresentes(func(t *TributosOut) *string { return ptrStringNaoNil(t.VRBSNitem) })
	vBC := somarPresentes(func(t *TributosOut) *string { return t.VBC })
	vIBSSNtot := somarPresentes(func(t *TributosOut) *string { return t.VIBSSN })
	vIBSPend := somarPresentes(func(t *TributosOut) *string { return t.VIBSPendSusp })
	vCBSSNtot := somarPresentes(func(t *TributosOut) *string { return t.VCBSSN })
	vCBSPend := somarPresentes(func(t *TributosOut) *string { return t.VCBSPendSusp })
	totalIs := somarPresentes(func(t *TributosOut) *string {
		if t.IS == nil {
			return nil
		}
		return &t.IS.Valor
	})

	var totalTributos *string
	if vIBSSNtot != nil || vCBSSNtot != nil || totalIs != nil {
		soma := decimalZero(2)
		for _, v := range []*string{vIBSSNtot, vCBSSNtot, totalIs} {
			if v == nil {
				continue
			}
			d, _ := decimalDeTexto(*v)
			soma = soma.Somar(d)
		}
		totalTributos = ptrString(formatarMoeda(soma))
	}

	return &TotalOut{
		VRBSNtot:          vRBSNtot,
		VBC:               vBC,
		VIBSSNtot:         vIBSSNtot,
		VIBSSNtotPendSusp: vIBSPend,
		VCBSSNtot:         vCBSSNtot,
		VCBSSNtotPendSusp: vCBSPend,
		TotalIs:           totalIs,
		TotalTributos:     totalTributos,
	}
}

func ptrStringNaoNil(s string) *string { return &s }
