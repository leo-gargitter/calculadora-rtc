package regular

import (
	"context"
	"fmt"
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

func gerarMemoriaCbsIbs(ctx context.Context, s *Servico, classificacaoID int64, tratamentoID int64, data string,
	base *tributo.Decimal, aliquota *tributo.Decimal, percentualReducao *tributo.Decimal,
	diferimento *diferimentoInterno, quantidade, unidade string) (*string, error) {
	fund, err := s.Catalogo.ConsultarFundamentacaoClassificacao(ctx, classificacaoID, data)
	if err != nil {
		return nil, novoErro("CAL-011", "", fmt.Sprintf("Fundamentação legal não encontrada para classificação tributária de id %d e data %s", classificacaoID, data))
	}
	trat, err := s.Catalogo.ConsultarTratamentoTributario(ctx, tratamentoID)
	if err != nil {
		return nil, novoErro("CAL-009", "", fmt.Sprintf("Tratamento tributário com id %d não encontrado", tratamentoID))
	}
	percDif := decZero()
	valDif := decZero()
	if diferimento != nil {
		percDif = diferimento.PDif
		valDif = diferimento.VDif
	}
	valores := map[string]string{
		"norma":                  fund.TextoCurto,
		"tratamento":             trat.Descricao,
		"base_calculo":           fmtMoedaBR(decValor(base)),
		"aliquota_ad_valorem":    fmtPercentualBR(decValor(aliquota)),
		"aliquota_ad_rem":        "0,00",
		"quantidade":             quantidade,
		"unidade":                unidade,
		"percentual_reducao":     fmtPercentualBR(decValor(percentualReducao)),
		"percentual_diferimento": fmtPercentualBR(percDif),
		"valor_diferimento":      fmtMoedaBR(valDif),
		"aliquota_desoneracao":   "0,00",
		"montante_desoneracao":   "0,00",
	}
	texto := substituirPlaceholders(fund.MemoriaCalculo, valores)
	if strings.TrimSpace(texto) == "" {
		texto = "Texto de memória de cálculo não encontrado"
	}
	return &texto, nil
}

func gerarMemoriaIS(ctx context.Context, s *Servico, classificacaoID int64, tratamentoID int64, data string,
	base, aliquotaAdValorem, aliquotaAdRem tributo.Decimal, quantidade, unidade string) (*string, error) {
	fund, err := s.Catalogo.ConsultarFundamentacaoClassificacao(ctx, classificacaoID, data)
	if err != nil {
		return nil, novoErro("CAL-011", "", fmt.Sprintf("Fundamentação legal não encontrada para classificação tributária de id %d e data %s", classificacaoID, data))
	}
	trat, err := s.Catalogo.ConsultarTratamentoTributario(ctx, tratamentoID)
	if err != nil {
		return nil, novoErro("CAL-009", "", fmt.Sprintf("Tratamento tributário com id %d não encontrado", tratamentoID))
	}
	valores := map[string]string{
		"norma":               fund.TextoCurto,
		"tratamento":          trat.Descricao,
		"base_calculo":        fmtMoedaBR(base),
		"aliquota_ad_valorem": fmtPercentualBR(aliquotaAdValorem),
		"aliquota_ad_rem":     fmtPercentualBR(aliquotaAdRem),
		"quantidade":          quantidade,
		"unidade":             unidade,
	}
	texto := substituirPlaceholders(fund.MemoriaCalculo, valores)
	if strings.TrimSpace(texto) == "" {
		texto = "Texto de memória de cálculo não encontrado"
	}
	return &texto, nil
}

func substituirPlaceholders(template string, valores map[string]string) string {
	if !strings.Contains(template, "[") {
		return template
	}
	var b strings.Builder
	restante := template
	for {
		abre := strings.IndexByte(restante, '[')
		if abre < 0 {
			b.WriteString(restante)
			break
		}
		b.WriteString(restante[:abre])
		restante = restante[abre+1:]
		fecha := strings.IndexByte(restante, ']')
		if fecha < 0 {
			b.WriteByte('[')
			b.WriteString(restante)
			break
		}
		chave := restante[:fecha]
		b.WriteString(valores[chave])
		restante = restante[fecha+1:]
	}
	return b.String()
}
