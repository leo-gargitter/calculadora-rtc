package regular

import (
	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

// CreditoPresumidoOperacaoSaida espelha o grupo gCredPresOper do ROC/NF-e.
type CreditoPresumidoOperacaoSaida struct {
	VBCCredPres  *string                `json:"vBCCredPres,omitempty"`
	CCredPres    *int                   `json:"cCredPres,omitempty"`
	GIBSCredPres *CreditoPresumidoSaida `json:"gIBSCredPres,omitempty"`
	GCBSCredPres *CreditoPresumidoSaida `json:"gCBSCredPres,omitempty"`
}

// CreditoPresumidoSaida detalha o crédito presumido de um tributo.
type CreditoPresumidoSaida struct {
	PCredPres        *string `json:"pCredPres,omitempty"`
	VCredPres        *string `json:"vCredPres,omitempty"`
	VCredPresCondSus *string `json:"vCredPresCondSus,omitempty"`
}

// calcularCreditoPresumidoOperacao calcula o crédito presumido da operação
// quando a classificação permite o grupo (ind_gCredPresOper = 1). Segue as
// hipóteses e percentuais das tabelas cClassTrib e cCredPres do IT 2025.002.
//
// Classificações com ind_gCredPresOper = 1:
//   - 410016 (resíduos sólidos, cCredPres 3): CBS de 7% a partir de 2027 e IBS
//     de 1,3% em 2029, 2,6% em 2030, 3,9% em 2031, 5,2% em 2032 e 13% a partir
//     de 2033.
//   - 000003 (regime automotivo, art. 311, cCredPres 5): somente CBS, com
//     percentual decrescente a partir de 2029 até a extinção em 2033.
//   - 000004 (regime automotivo, art. 312, cCredPres 6): somente CBS, com os
//     fatores multiplicadores anuais até a extinção em 2032.
func calcularCreditoPresumidoOperacao(classe catalogo.ClassificacaoRegular, base tributo.Decimal, ano int) *CreditoPresumidoOperacaoSaida {
	if !classe.IndGCredPresOper || base.Sinal() <= 0 || ano < 2027 {
		return nil
	}
	baseTexto := fmtMoeda(base)
	saida := &CreditoPresumidoOperacaoSaida{VBCCredPres: &baseTexto}
	switch classe.Codigo {
	case "410016":
		saida.CCredPres = intPtr(3)
		anexarCreditoTributo(&saida.GCBSCredPres, base, decInteiro(7))
		anexarCreditoTributo(&saida.GIBSCredPres, base, percentualCreditoResiduosIBS(ano))
	case "000003":
		saida.CCredPres = intPtr(5)
		anexarCreditoTributo(&saida.GCBSCredPres, base, percentualCreditoArt311(ano))
	case "000004":
		saida.CCredPres = intPtr(6)
		anexarCreditoTributo(&saida.GCBSCredPres, base, percentualCreditoArt312(ano))
	default:
		return nil
	}
	if saida.GCBSCredPres == nil && saida.GIBSCredPres == nil {
		return nil
	}
	return saida
}

func anexarCreditoTributo(destino **CreditoPresumidoSaida, base, percentual tributo.Decimal) {
	if percentual.Sinal() <= 0 {
		return
	}
	valor := round2(base.Multiplicar(pctParaFracao(percentual)))
	pTexto := fmtAliquota(percentual)
	vTexto := fmtMoeda(valor)
	*destino = &CreditoPresumidoSaida{PCredPres: &pTexto, VCredPres: &vTexto}
}

func percentualCreditoResiduosIBS(ano int) tributo.Decimal {
	switch {
	case ano >= 2033:
		return decInteiro(13)
	case ano == 2032:
		return decTextoOuZero("5.2")
	case ano == 2031:
		return decTextoOuZero("3.9")
	case ano == 2030:
		return decTextoOuZero("2.6")
	case ano == 2029:
		return decTextoOuZero("1.3")
	default:
		return decZero()
	}
}

func percentualCreditoArt311(ano int) tributo.Decimal {
	switch {
	case ano >= 2033:
		return decZero()
	case ano <= 2028:
		return decTextoOuZero("11.6")
	case ano == 2029:
		return decTextoOuZero("9.28")
	case ano == 2030:
		return decTextoOuZero("6.96")
	case ano == 2031:
		return decTextoOuZero("4.64")
	case ano == 2032:
		return decTextoOuZero("2.32")
	default:
		return decZero()
	}
}

func percentualCreditoArt312(ano int) tributo.Decimal {
	switch {
	case ano >= 2033:
		return decZero()
	case ano <= 2028:
		return decInteiro(32)
	case ano == 2029:
		return decTextoOuZero("25.6")
	case ano == 2030:
		return decTextoOuZero("19.2")
	case ano == 2031:
		return decTextoOuZero("12.8")
	case ano == 2032:
		return decTextoOuZero("6.4")
	default:
		return decZero()
	}
}

func intPtr(v int) *int { return &v }
