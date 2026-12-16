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
// hipóteses e percentuais da tabela cCredPres do IT 2025.002.
//
// A classificação 410016 (resíduos sólidos) tem percentuais fechados por ano:
// CBS de 7% a partir de 2027 e IBS de 1,3% em 2029, 2,6% em 2030, 3,9% em 2031,
// 5,2% em 2032 e 13% a partir de 2033.
func calcularCreditoPresumidoOperacao(classe catalogo.ClassificacaoRegular, base tributo.Decimal, ano int) *CreditoPresumidoOperacaoSaida {
	if !classe.IndGCredPresOper || base.Sinal() <= 0 {
		return nil
	}
	if classe.Codigo != "410016" || ano < 2027 {
		return nil
	}
	baseTexto := fmtMoeda(base)
	saida := &CreditoPresumidoOperacaoSaida{
		VBCCredPres: &baseTexto,
		CCredPres:   intPtr(3),
	}
	pCBS := decInteiro(7)
	vCBS := round2(base.Multiplicar(pctParaFracao(pCBS)))
	pCBSTexto := fmtAliquota(pCBS)
	vCBSTexto := fmtMoeda(vCBS)
	saida.GCBSCredPres = &CreditoPresumidoSaida{
		PCredPres: &pCBSTexto,
		VCredPres: &vCBSTexto,
	}

	var pIBS tributo.Decimal
	switch {
	case ano >= 2033:
		pIBS = decInteiro(13)
	case ano == 2032:
		pIBS = decTextoOuZero("5.2")
	case ano == 2031:
		pIBS = decTextoOuZero("3.9")
	case ano == 2030:
		pIBS = decTextoOuZero("2.6")
	case ano == 2029:
		pIBS = decTextoOuZero("1.3")
	}
	if pIBS.Sinal() > 0 {
		vIBS := round2(base.Multiplicar(pctParaFracao(pIBS)))
		pIBSTexto := fmtAliquota(pIBS)
		vIBSTexto := fmtMoeda(vIBS)
		saida.GIBSCredPres = &CreditoPresumidoSaida{
			PCredPres: &pIBSTexto,
			VCredPres: &vIBSTexto,
		}
	}
	return saida
}

func intPtr(v int) *int { return &v }
