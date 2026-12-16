package regular

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

type modeloIS struct {
	AliquotaAdValorem *tributo.Decimal
	AliquotaAdRem     *tributo.Decimal
	UnidadeMedida     string
}

type tributacaoRegularInterna struct {
	CST             string
	CClassTrib      string
	AliquotaEfetiva tributo.Decimal // pontos percentuais publicados
	TributoDevido   tributo.Decimal
}

type grupoReducaoInterno struct {
	PRedAliq  tributo.Decimal // pontos percentuais
	PAliqEfet tributo.Decimal // pontos percentuais
}

type diferimentoInterno struct {
	PDif tributo.Decimal // pontos percentuais
	VDif tributo.Decimal // valor fiscal
}

type compraGovInterno struct {
	PAliqCBS    *tributo.Decimal
	VTribCBS    *tributo.Decimal
	PAliqIBSUF  *tributo.Decimal
	VTribIBSUF  *tributo.Decimal
	PAliqIBSMun *tributo.Decimal
	VTribIBSMun *tributo.Decimal
}

type resultadoCbsIbs struct {
	Aliquota            *tributo.Decimal // pontos percentuais (regra geral)
	BaseCalculo         tributo.Decimal
	Quantidade          tributo.Decimal
	TributoCalculado    tributo.Decimal
	TributoDevido       *tributo.Decimal
	GrupoReducao        *grupoReducaoInterno
	TributacaoRegular   *tributacaoRegularInterna
	CompraGovernamental *compraGovInterno
	GrupoDiferimento    *diferimentoInterno
}

func (s *Servico) existeIncidenciaIS(ctx context.Context, item *ItemEntrada, data string) (bool, error) {
	ncm := strings.TrimSpace(item.NCM)
	nbs := strings.TrimSpace(item.NBS)
	if len(ncm) == 8 {
		if _, err := s.Catalogo.ConsultarAliquotaAdValoremProduto(ctx, ncm, catalogo.TributoIS, data); err == nil {
			return true, nil
		} else if !errors.Is(err, catalogo.ErrNaoEncontrado) && !errors.Is(err, catalogo.ErrEntradaInvalida) {
			return false, erroInterno("falha ao consultar alíquota ad valorem do Imposto Seletivo")
		}
		if _, err := s.Catalogo.ConsultarAliquotaAdRemProduto(ctx, ncm, catalogo.TributoIS, data); err == nil {
			return true, nil
		} else if !errors.Is(err, catalogo.ErrNaoEncontrado) && !errors.Is(err, catalogo.ErrEntradaInvalida) {
			return false, erroInterno("falha ao consultar alíquota ad rem do Imposto Seletivo")
		}
		return false, nil
	}
	if len(nbs) == 9 {
		if _, err := s.Catalogo.ConsultarAliquotaAdValoremServico(ctx, nbs, catalogo.TributoIS, 0, data); err == nil {
			return true, nil
		} else if !errors.Is(err, catalogo.ErrNaoEncontrado) && !errors.Is(err, catalogo.ErrEntradaInvalida) {
			return false, erroInterno("falha ao consultar alíquota ad valorem do Imposto Seletivo")
		}
	}
	return false, nil
}

func (s *Servico) analisarAliquotaIS(ctx context.Context, item *ItemEntrada, ano int, data string) (*modeloIS, bool, error) {
	var adValorem, adRem *tributo.Decimal
	if item.ImpostoSeletivo != nil && item.AliquotasNominais != nil && item.AliquotasNominais.ImpostoSeletivo != nil {
		nominal := item.AliquotasNominais.ImpostoSeletivo
		if nominal.AdValorem != nil {
			d, err := nominal.AdValorem.Decimal()
			if err != nil || d.Sinal() < 0 {
				return nil, false, novoErro("REG-024", "aliquotasNominais.impostoSeletivo.adValorem", "Alíquota ad valorem do Imposto Seletivo inválida.")
			}
			adValorem = &d
		}
		if nominal.AdRem != nil {
			d, err := nominal.AdRem.Decimal()
			if err != nil || d.Sinal() < 0 {
				return nil, false, novoErro("REG-024", "aliquotasNominais.impostoSeletivo.adRem", "Alíquota ad rem do Imposto Seletivo inválida.")
			}
			if item.ImpostoSeletivo != nil && strings.TrimSpace(item.ImpostoSeletivo.Unidade) == "" {
				return nil, false, novoErro("REG-024", "impostoSeletivo.unidade", "A unidade de medida do Imposto Seletivo deve ser informada quando a alíquota ad rem é informada pelo usuário")
			}
			adRem = &d
		}
	}
	incidencia, err := s.existeIncidenciaIS(ctx, item, data)
	if err != nil {
		return nil, false, err
	}
	ncm := strings.TrimSpace(item.NCM)
	nbs := strings.TrimSpace(item.NBS)
	if len(ncm) == 8 {
		if adValorem == nil {
			reg, err := s.Catalogo.ConsultarAliquotaAdValoremProduto(ctx, ncm, catalogo.TributoIS, data)
			if err == nil {
				if reg.Valor != nil && strings.TrimSpace(*reg.Valor) != "" {
					d, errP := decTexto(*reg.Valor)
					if errP != nil {
						return nil, false, erroInterno("alíquota ad valorem do Imposto Seletivo inválida no catálogo")
					}
					adValorem = &d
				}
			} else if !errors.Is(err, catalogo.ErrNaoEncontrado) && !errors.Is(err, catalogo.ErrEntradaInvalida) {
				return nil, false, erroInterno("falha ao consultar alíquota ad valorem do Imposto Seletivo")
			}
		}
		if adRem == nil {
			reg, err := s.Catalogo.ConsultarAliquotaAdRemProduto(ctx, ncm, catalogo.TributoIS, data)
			if err == nil {
				if reg.Valor != nil && strings.TrimSpace(*reg.Valor) != "" {
					d, errP := decTexto(*reg.Valor)
					if errP != nil {
						return nil, false, erroInterno("alíquota ad rem do Imposto Seletivo inválida no catálogo")
					}
					adRem = &d
				}
			} else if !errors.Is(err, catalogo.ErrNaoEncontrado) && !errors.Is(err, catalogo.ErrEntradaInvalida) {
				return nil, false, erroInterno("falha ao consultar alíquota ad rem do Imposto Seletivo")
			}
		}
	} else if len(nbs) == 9 && adValorem == nil {
		reg, err := s.Catalogo.ConsultarAliquotaAdValoremServico(ctx, nbs, catalogo.TributoIS, 0, data)
		if err == nil {
			if reg.Valor != nil && strings.TrimSpace(*reg.Valor) != "" {
				d, errP := decTexto(*reg.Valor)
				if errP != nil {
					return nil, false, erroInterno("alíquota ad valorem do Imposto Seletivo inválida no catálogo")
				}
				adValorem = &d
			}
		} else if !errors.Is(err, catalogo.ErrNaoEncontrado) && !errors.Is(err, catalogo.ErrEntradaInvalida) {
			return nil, false, erroInterno("falha ao consultar alíquota ad valorem do Imposto Seletivo")
		}
	}
	if adValorem != nil || adRem != nil {
		m := &modeloIS{AliquotaAdValorem: adValorem, AliquotaAdRem: adRem}
		if item.ImpostoSeletivo != nil {
			m.UnidadeMedida = item.ImpostoSeletivo.Unidade
		}
		return m, incidencia, nil
	}
	return nil, incidencia, nil
}

func (s *Servico) calcularIS(ctx context.Context, item *ItemEntrada, classe *catalogo.ClassificacaoRegular,
	tc *catalogo.TratamentoClassificacao, tt *catalogo.TratamentoTributario, modelo *modeloIS, data string) (*ImpostoSeletivoSaida, tributo.Decimal, error) {
	if tc == nil || tt == nil {
		return nil, decZero(), novoErro("REG-008", "impostoSeletivo", "Tratamento tributário do Imposto Seletivo não encontrado.")
	}
	is := item.ImpostoSeletivo
	baseInformada, err := is.BaseCalculo.Decimal()
	if err != nil {
		return nil, decZero(), novoErro("REG-024", "impostoSeletivo.baseCalculo", "Base de cálculo do Imposto Seletivo inválida.")
	}
	impostoInformado := decZero()
	if is.ImpostoInformado != nil {
		d, errI := is.ImpostoInformado.Decimal()
		if errI != nil {
			return nil, decZero(), novoErro("REG-024", "impostoSeletivo.impostoInformado", "Imposto Seletivo informado inválido.")
		}
		impostoInformado = d
	}
	quantidade := decZero()
	if is.Quantidade != nil {
		d, errQ := is.Quantidade.Decimal()
		if errQ != nil {
			return nil, decZero(), novoErro("REG-024", "impostoSeletivo.quantidade", "Quantidade do Imposto Seletivo inválida.")
		}
		quantidade = d
	}
	var aliquotaAdValoremFracao *tributo.Decimal
	var pIS *tributo.Decimal
	if modelo.AliquotaAdValorem != nil {
		publicada := round4(*modelo.AliquotaAdValorem)
		pIS = &publicada
		f := pctParaFracao(publicada)
		aliquotaAdValoremFracao = &f
	}
	var adRemPublicada *tributo.Decimal
	if modelo.AliquotaAdRem != nil {
		publicada := round4(*modelo.AliquotaAdRem)
		adRemPublicada = &publicada
	}

	varsBase := mapaVariaveisIS(quantidade, baseInformada, impostoInformado, aliquotaAdValoremFracao, adRemPublicada)
	base, err := AvaliarExpressao(tt.ExpressaoBaseCalculo, varsBase)
	if err != nil {
		return nil, decZero(), novoErro("REG-023", "impostoSeletivo", "Erro ao avaliar expressão da base de cálculo do Imposto Seletivo.")
	}
	base = round2(base)

	varsTributo := mapaVariaveisIS(quantidade, baseInformada, impostoInformado, aliquotaAdValoremFracao, adRemPublicada)
	varsTributo["baseCalculo"] = base
	calculadoExato, err := AvaliarExpressao(tt.ExpressaoTributoCalculado, varsTributo)
	if err != nil {
		return nil, decZero(), novoErro("REG-023", "impostoSeletivo", "Erro ao avaliar expressão do tributo do Imposto Seletivo.")
	}
	calculado := round2(calculadoExato)

	var devido *tributo.Decimal
	if strings.TrimSpace(tt.ExpressaoTributoDevido) != "" {
		varsDevido := mapaVariaveisIS(quantidade, baseInformada, impostoInformado, aliquotaAdValoremFracao, adRemPublicada)
		varsDevido["baseCalculo"] = base
		varsDevido["tributoCalculado"] = calculado
		d, errD := AvaliarExpressao(tt.ExpressaoTributoDevido, varsDevido)
		if errD != nil {
			return nil, decZero(), novoErro("REG-023", "impostoSeletivo", "Erro ao avaliar expressão do tributo devido do Imposto Seletivo.")
		}
		r := round2(d)
		devido = &r
	}
	valorDevido := decZero()
	if devido != nil {
		valorDevido = *devido
	}

	saida := &ImpostoSeletivoSaida{
		CSTIS:        is.CST,
		CClassTribIS: is.CClassTrib,
		VBCIS:        strPtr(fmtMoeda(base)),
		PIS:          strPtrPtr(pIS),
		PISEspec:     strPtrPtr(adRemPublicada),
		AdRemIS:      strPtrPtr(adRemPublicada),
	}
	if is.Unidade != "" {
		u := is.Unidade
		saida.UTrib = &u
	}
	if is.Quantidade != nil {
		q := fmtQuantidade(quantidade)
		saida.QTrib = &q
	}
	if devido != nil {
		saida.VIS = strPtr(fmtMoeda(valorDevido))
	}

	aliquotaAdValoremPonto := decZero()
	if pIS != nil {
		aliquotaAdValoremPonto = *pIS
	}
	aliquotaAdRemPonto := decZero()
	if adRemPublicada != nil {
		aliquotaAdRemPonto = *adRemPublicada
	}
	quantidadeTexto := ""
	if is.Quantidade != nil {
		quantidadeTexto = string(*is.Quantidade)
	}
	memoria, errM := gerarMemoriaIS(ctx, s, classe.ID, tc.TratamentoID, data, base, aliquotaAdValoremPonto, aliquotaAdRemPonto, quantidadeTexto, is.Unidade)
	if errM == nil && memoria != nil {
		saida.MemoriaCalculo = memoria
	}
	return saida, valorDevido, nil
}

func mapaVariaveisIS(quantidade, baseInformada, impostoInformado tributo.Decimal,
	aliquotaAdValorem *tributo.Decimal, aliquotaAdRem *tributo.Decimal) map[string]tributo.Decimal {
	m := mapaVariaveisBase()
	m["quantidade"] = quantidade
	m["baseCalculoInformada"] = baseInformada
	m["impostoSeletivoInformado"] = impostoInformado
	m["impostoSeletivoCalculado"] = decZero()
	if aliquotaAdValorem != nil {
		m["aliquotaAdValorem"] = *aliquotaAdValorem
	}
	if aliquotaAdRem != nil {
		m["aliquotaAdRem"] = *aliquotaAdRem
	}
	return m
}

func mapaVariaveisBase() map[string]tributo.Decimal {
	z := decZero()
	return map[string]tributo.Decimal{
		"baseCalculo":                z,
		"impostoSeletivoCalculado":   z,
		"baseCalculoInformada":       z,
		"impostoSeletivoInformado":   z,
		"aliquotaEfetiva":            z,
		"redutor":                    z,
		"ajuste":                     z,
		"aliquotaAdRem":              z,
		"aliquotaAdValorem":          z,
		"aliquotaReferencia":         z,
		"aliquotaPadraoOuReferencia": z,
		"percentualReducao":          z,
		"pRedutorCompraGov":          z,
		"aliquota":                   z,
		"quantidade":                 z,
		"tributoCalculado":           z,
		"percentualDiferimento":      z,
		"aliquotaAdRemPrincipal":     z,
		"aliquotaAdRemSecundaria":    z,
		"variacaoPontoPercentual":    z,
		"pBio":                       z,
	}
}

func (s *Servico) calcularCbsIbs(ctx context.Context, item *ItemEntrada, classe catalogo.ClassificacaoRegular,
	tc *catalogo.TratamentoClassificacao, tt *catalogo.TratamentoTributario, data string,
	ufCodigo, municipioCodigo int64, tributoID int64, temTributacaoRegular bool, impostoSeletivoCalculado tributo.Decimal,
	baseCalculoInformada, impostoSeletivoInformado, pRedutor tributo.Decimal, tpEnteGov *int) (*resultadoCbsIbs, error) {
	if tt == nil || tc == nil {
		return nil, novoErro("CAL-009", "", "Tratamento tributário não encontrado.")
	}
	if tt.PossuiAjuste {
		return nil, novoErro("CAL-007", "cClassTrib", fmt.Sprintf("A classificação tributária %s ainda não possui tratamento tributário implementado na Calculadora. Essa funcionalidade está prevista no roadmap e será disponibilizada em versão futura.", classe.Codigo))
	}
	st, errSt := s.Catalogo.ConsultarSituacaoTributariaRegular(ctx, item.CST, tributoID, data)
	if errSt != nil {
		return nil, erroInterno("falha ao consultar situação tributária")
	}
	possuiPercentualReducao := tt.PossuiPercentualReducao
	percentualReducao := decZero()
	if possuiPercentualReducao {
		reducoes, err := s.Catalogo.ReducoesClassificacao(ctx, classe.ID, data)
		if err != nil {
			return nil, erroInterno("falha ao consultar percentuais de redução")
		}
		encontrado := false
		for _, r := range reducoes {
			if r.TributoID == tributoID {
				d, errP := decTexto(r.Valor)
				if errP != nil {
					return nil, erroInterno("percentual de redução inválido no catálogo")
				}
				percentualReducao = pctParaFracao(d)
				encontrado = true
				break
			}
		}
		if !encontrado {
			return nil, novoErro("CAL-010", "", fmt.Sprintf("Percentual de redução não encontrado para classificação tributária com id %d e data %s", classe.ID, data))
		}
	}

	quantidade := decZero()
	if item.Quantidade != nil {
		q, errQ := item.Quantidade.Decimal()
		if errQ != nil {
			return nil, novoErro("REG-024", "quantidade", "Quantidade inválida.")
		}
		quantidade = q
	}

	var aliquotaNominal *tributo.Decimal
	if item.AliquotasNominais != nil {
		var campo *TextoDecimal
		switch tributoID {
		case catalogo.TributoCBS:
			campo = item.AliquotasNominais.CBS
		case catalogo.TributoIBSUF:
			campo = item.AliquotasNominais.IBSEstadual
		case catalogo.TributoIBSMun:
			campo = item.AliquotasNominais.IBSMunicipal
		}
		if campo != nil {
			d, errN := campo.Decimal()
			if errN != nil || d.Sinal() < 0 {
				return nil, novoErro("REG-024", "aliquotasNominais", "Alíquota nominal inválida.")
			}
			aliquotaNominal = &d
		}
	}

	tipoAliquota := classe.TipoAliquota
	if classe.Codigo == "510001" {
		tipoAliquota = "Padrão"
	}

	var valorAliquota *tributo.Decimal
	aliquotaInformadaAplicada := false
	aliquotaDivididaPorCem := false
	var aliquotaAdRemPrincipal, aliquotaAdRemSecundaria, variacaoPontoPercentual, pBio, pDifConst *tributo.Decimal
	switch tipoAliquota {
	case "Padrão":
		if aliquotaNominal != nil {
			v := pctParaFracao(*aliquotaNominal)
			valorAliquota = &v
			aliquotaInformadaAplicada = true
		} else {
			v, err := s.buscarAliquotaPadrao(ctx, tributoID, ufCodigo, municipioCodigo, data)
			if err != nil {
				return nil, err
			}
			valorAliquota = &v
		}
		aliquotaDivididaPorCem = true
	case "Uniforme nacional (referência)":
		if aliquotaNominal != nil {
			v := pctParaFracao(*aliquotaNominal)
			valorAliquota = &v
			aliquotaInformadaAplicada = true
		} else {
			v, err := s.buscarAliquotaReferencia(ctx, tributoID, data)
			if err != nil {
				return nil, err
			}
			valorAliquota = &v
		}
		aliquotaDivididaPorCem = true
	case "Uniforme setorial":
		if tt.PossuiMonofasia {
			a := decTextoOuZero("0.7925")
			b := decTextoOuZero("0.1922")
			pb := pctParaFracao(decTextoOuZero("30"))
			pd := pctParaFracao(decTextoOuZero("100"))
			va := decTextoOuZero("5")
			aliquotaAdRemPrincipal, aliquotaAdRemSecundaria = &a, &b
			pBio, pDifConst, variacaoPontoPercentual = &pb, &pd, &va
		} else {
			if aliquotaNominal != nil {
				v := pctParaFracao(*aliquotaNominal)
				valorAliquota = &v
				aliquotaInformadaAplicada = true
			} else {
				v, err := s.buscarAliquotaUniformeSetorial(ctx, item, tributoID, classe.ID, data)
				if err != nil {
					return nil, err
				}
				valorAliquota = &v
			}
			aliquotaDivididaPorCem = true
		}
	case "Fixa":
		if aliquotaNominal != nil {
			v := pctParaFracao(*aliquotaNominal)
			valorAliquota = &v
			aliquotaInformadaAplicada = true
		} else {
			v, err := s.buscarAliquotaFixa(ctx, tributoID, classe.ID, data)
			if err != nil {
				return nil, err
			}
			valorAliquota = &v
		}
		aliquotaDivididaPorCem = true
	case "Sem alíquota":
		if aliquotaNominal != nil {
			v := pctParaFracao(*aliquotaNominal)
			valorAliquota = &v
			aliquotaInformadaAplicada = true
			aliquotaDivididaPorCem = true
		} else {
			z := decZero()
			valorAliquota = &z
		}
	case "Alíquotas Combinadas (Ad Valorem e Ad Rem)":
		// O serviço Java não implementa este tipo: segue com alíquota nula.
	default:
		return nil, novoErro("CAL-006", "", fmt.Sprintf("Tipo de alíquota (%s) desconhecido para cClassTrib %s e CST %s", tipoAliquota, classe.Codigo, item.CST))
	}

	vars0 := mapaVariaveisBase()
	vars0["aliquota"] = decValor(valorAliquota)
	vars0["quantidade"] = quantidade
	vars0["percentualReducao"] = percentualReducao
	vars0["pRedutorCompraGov"] = pRedutor
	if aliquotaAdRemPrincipal != nil {
		vars0["aliquotaAdRemPrincipal"] = *aliquotaAdRemPrincipal
	}
	if aliquotaAdRemSecundaria != nil {
		vars0["aliquotaAdRemSecundaria"] = *aliquotaAdRemSecundaria
	}
	if variacaoPontoPercentual != nil {
		vars0["variacaoPontoPercentual"] = *variacaoPontoPercentual
	}
	if pBio != nil {
		vars0["pBio"] = *pBio
	}
	if pDifConst != nil {
		vars0["percentualDiferimento"] = *pDifConst
	}

	var resultadoAliquota *tributo.Decimal
	if aliquotaInformadaAplicada && !expressaoUsaAliquota(tt.ExpressaoAliquota) {
		resultadoAliquota = valorAliquota
	} else if strings.TrimSpace(tt.ExpressaoAliquota) != "" {
		v, errA := AvaliarExpressao(tt.ExpressaoAliquota, vars0)
		if errA != nil {
			return nil, novoErro("REG-023", "cClassTrib", "Erro ao avaliar expressão da alíquota.")
		}
		resultadoAliquota = &v
	}
	if aliquotaDivididaPorCem && resultadoAliquota != nil {
		pub := publicarAliquota(*resultadoAliquota)
		resultadoAliquota = &pub
	}

	var resultadoAliquotaEfetiva *tributo.Decimal
	if strings.TrimSpace(tt.ExpressaoAliquotaEfetiva) != "" {
		vars1 := mapaVariaveisBase()
		vars1["aliquota"] = decValor(resultadoAliquota)
		vars1["quantidade"] = quantidade
		vars1["percentualReducao"] = percentualReducao
		vars1["pRedutorCompraGov"] = pRedutor
		if aliquotaAdRemPrincipal != nil {
			vars1["aliquotaAdRemPrincipal"] = *aliquotaAdRemPrincipal
		}
		if aliquotaAdRemSecundaria != nil {
			vars1["aliquotaAdRemSecundaria"] = *aliquotaAdRemSecundaria
		}
		if variacaoPontoPercentual != nil {
			vars1["variacaoPontoPercentual"] = *variacaoPontoPercentual
		}
		if pBio != nil {
			vars1["pBio"] = *pBio
		}
		if pDifConst != nil {
			vars1["percentualDiferimento"] = *pDifConst
		}
		v, errE := AvaliarExpressao(tt.ExpressaoAliquotaEfetiva, vars1)
		if errE != nil {
			return nil, novoErro("REG-023", "cClassTrib", "Erro ao avaliar expressão da alíquota efetiva.")
		}
		if aliquotaDivididaPorCem {
			pub := publicarAliquota(v)
			v = pub
		}
		resultadoAliquotaEfetiva = &v
	}

	vars2 := mapaVariaveisBase()
	vars2["quantidade"] = quantidade
	vars2["aliquota"] = decValor(resultadoAliquota)
	vars2["aliquotaEfetiva"] = decValor(resultadoAliquotaEfetiva)
	vars2["baseCalculoInformada"] = baseCalculoInformada
	vars2["impostoSeletivoInformado"] = impostoSeletivoInformado
	vars2["impostoSeletivoCalculado"] = impostoSeletivoCalculado
	vars2["percentualReducao"] = percentualReducao
	vars2["pRedutorCompraGov"] = pRedutor
	if aliquotaAdRemPrincipal != nil {
		vars2["aliquotaAdRemPrincipal"] = *aliquotaAdRemPrincipal
	}
	if aliquotaAdRemSecundaria != nil {
		vars2["aliquotaAdRemSecundaria"] = *aliquotaAdRemSecundaria
	}
	if variacaoPontoPercentual != nil {
		vars2["variacaoPontoPercentual"] = *variacaoPontoPercentual
	}
	if pBio != nil {
		vars2["pBio"] = *pBio
	}
	if pDifConst != nil {
		vars2["percentualDiferimento"] = *pDifConst
	}
	resultadoBase, errB := AvaliarExpressao(tt.ExpressaoBaseCalculo, vars2)
	if errB != nil {
		return nil, novoErro("REG-023", "cClassTrib", "Erro ao avaliar expressão da base de cálculo.")
	}
	if !tt.PossuiMonofasia {
		resultadoBase = round2(resultadoBase)
	}
	if resultadoBase.Sinal() < 0 {
		resultadoBase = decZero()
	}

	vars3 := mapaVariaveisBase()
	vars3["quantidade"] = quantidade
	vars3["baseCalculo"] = resultadoBase
	vars3["aliquota"] = decValor(resultadoAliquota)
	vars3["aliquotaEfetiva"] = decValor(resultadoAliquotaEfetiva)
	vars3["baseCalculoInformada"] = baseCalculoInformada
	vars3["impostoSeletivoInformado"] = impostoSeletivoInformado
	vars3["impostoSeletivoCalculado"] = impostoSeletivoCalculado
	vars3["percentualReducao"] = percentualReducao
	vars3["pRedutorCompraGov"] = pRedutor
	if aliquotaAdRemPrincipal != nil {
		vars3["aliquotaAdRemPrincipal"] = *aliquotaAdRemPrincipal
	}
	if aliquotaAdRemSecundaria != nil {
		vars3["aliquotaAdRemSecundaria"] = *aliquotaAdRemSecundaria
	}
	if variacaoPontoPercentual != nil {
		vars3["variacaoPontoPercentual"] = *variacaoPontoPercentual
	}
	if pBio != nil {
		vars3["pBio"] = *pBio
	}
	if pDifConst != nil {
		vars3["percentualDiferimento"] = *pDifConst
	}
	calculadoExato, errT := AvaliarExpressao(tt.ExpressaoTributoCalculado, vars3)
	if errT != nil {
		return nil, novoErro("REG-023", "cClassTrib", "Erro ao avaliar expressão do tributo calculado.")
	}
	resultadoTributoCalculado := round2(calculadoExato)

	var resultadoTributoDevido *tributo.Decimal
	if strings.TrimSpace(tt.ExpressaoTributoDevido) != "" {
		vars4 := mapaVariaveisBase()
		vars4["tributoCalculado"] = resultadoTributoCalculado
		vars4["quantidade"] = quantidade
		vars4["baseCalculo"] = resultadoBase
		vars4["aliquota"] = decValor(resultadoAliquota)
		vars4["aliquotaEfetiva"] = decValor(resultadoAliquotaEfetiva)
		vars4["baseCalculoInformada"] = baseCalculoInformada
		vars4["impostoSeletivoInformado"] = impostoSeletivoInformado
		vars4["impostoSeletivoCalculado"] = impostoSeletivoCalculado
		vars4["percentualReducao"] = percentualReducao
		vars4["pRedutorCompraGov"] = pRedutor
		v, errD := AvaliarExpressao(tt.ExpressaoTributoDevido, vars4)
		if errD != nil {
			return nil, novoErro("REG-023", "cClassTrib", "Erro ao avaliar expressão do tributo devido.")
		}
		r := round2(v)
		resultadoTributoDevido = &r
	}

	var resultadoPercentualDiferimento *tributo.Decimal
	var resultadoValorDiferimento *tributo.Decimal
	if strings.TrimSpace(tt.ExpressaoPercentualDif) != "" && strings.TrimSpace(tt.ExpressaoValorDif) != "" {
		vars5 := mapaVariaveisBase()
		vars5["tributoCalculado"] = resultadoTributoCalculado
		vars5["quantidade"] = quantidade
		vars5["baseCalculo"] = resultadoBase
		vars5["aliquota"] = decValor(resultadoAliquota)
		vars5["aliquotaEfetiva"] = decValor(resultadoAliquotaEfetiva)
		vars5["baseCalculoInformada"] = baseCalculoInformada
		vars5["impostoSeletivoInformado"] = impostoSeletivoInformado
		vars5["impostoSeletivoCalculado"] = impostoSeletivoCalculado
		vars5["percentualReducao"] = percentualReducao
		vars5["pRedutorCompraGov"] = pRedutor
		v, errP := AvaliarExpressao(tt.ExpressaoPercentualDif, vars5)
		if errP != nil {
			return nil, novoErro("REG-023", "cClassTrib", "Erro ao avaliar expressão do percentual de diferimento.")
		}
		pub := publicarAliquota(v)
		resultadoPercentualDiferimento = &pub

		vars6 := mapaVariaveisBase()
		vars6["percentualDiferimento"] = pub
		vars6["tributoCalculado"] = calculadoExato
		vars6["quantidade"] = quantidade
		vars6["baseCalculo"] = resultadoBase
		vars6["aliquota"] = decValor(resultadoAliquota)
		vars6["aliquotaEfetiva"] = decValor(resultadoAliquotaEfetiva)
		vars6["baseCalculoInformada"] = baseCalculoInformada
		vars6["impostoSeletivoInformado"] = impostoSeletivoInformado
		vars6["impostoSeletivoCalculado"] = impostoSeletivoCalculado
		vars6["percentualReducao"] = percentualReducao
		vars6["pRedutorCompraGov"] = pRedutor
		v, errV := AvaliarExpressao(tt.ExpressaoValorDif, vars6)
		if errV != nil {
			return nil, novoErro("REG-023", "cClassTrib", "Erro ao avaliar expressão do valor de diferimento.")
		}
		rv := round2(v)
		resultadoValorDiferimento = &rv
		rDev := resultadoTributoCalculado.Subtrair(rv)
		if rDev.Sinal() < 0 {
			rDev = decZero()
		}
		resultadoTributoDevido = &rDev
	}

	if !st.IndGIBSCBS {
		return nil, nil
	}

	res := &resultadoCbsIbs{
		BaseCalculo:      resultadoBase,
		Quantidade:       quantidade,
		TributoCalculado: resultadoTributoCalculado,
		TributoDevido:    resultadoTributoDevido,
	}
	if resultadoTributoDevido == nil {
		z := decZero()
		res.TributoDevido = &z
	}

	if !(!classe.IndGRed || (temTributacaoRegular && tpEnteGov == nil)) {
		if resultadoAliquotaEfetiva != nil && possuiPercentualReducao {
			pRed := fracaoParaPct(percentualReducao)
			pEfet := *resultadoAliquotaEfetiva
			if aliquotaDivididaPorCem {
				pEfet = fracaoParaPct(pEfet)
			}
			res.GrupoReducao = &grupoReducaoInterno{PRedAliq: pRed, PAliqEfet: pEfet}
		}
	}
	if temTributacaoRegular && item.TributacaoRegular != nil {
		aliquotaEfetiva := decValor(resultadoAliquota)
		if possuiPercentualReducao {
			um := decInteiro(1)
			redutor := um.Subtrair(percentualReducao)
			aliquotaEfetiva = aliquotaEfetiva.Multiplicar(redutor)
		}
		if aliquotaDivididaPorCem {
			aliquotaEfetiva = publicarAliquota(aliquotaEfetiva)
		}
		devido := round2(resultadoBase.Multiplicar(aliquotaEfetiva))
		saidaAliquota := aliquotaEfetiva
		if aliquotaDivididaPorCem {
			saidaAliquota = fracaoParaPct(aliquotaEfetiva)
		}
		res.TributacaoRegular = &tributacaoRegularInterna{
			CST:             item.TributacaoRegular.CST,
			CClassTrib:      item.TributacaoRegular.CClassTrib,
			AliquotaEfetiva: saidaAliquota,
			TributoDevido:   devido,
		}
	}
	if resultadoPercentualDiferimento != nil && resultadoValorDiferimento != nil {
		res.GrupoDiferimento = &diferimentoInterno{
			PDif: fracaoParaPct(*resultadoPercentualDiferimento),
			VDif: *resultadoValorDiferimento,
		}
	}
	if tpEnteGov != nil && resultadoAliquotaEfetiva != nil && res.TributoDevido != nil {
		aliquotaPonto := *resultadoAliquotaEfetiva
		if aliquotaDivididaPorCem {
			aliquotaPonto = fracaoParaPct(aliquotaPonto)
		}
		valor := *res.TributoDevido
		cg := &compraGovInterno{}
		switch tributoID {
		case catalogo.TributoCBS:
			cg.PAliqCBS = &aliquotaPonto
			cg.VTribCBS = &valor
		case catalogo.TributoIBSUF:
			cg.PAliqIBSUF = &aliquotaPonto
			cg.VTribIBSUF = &valor
		case catalogo.TributoIBSMun:
			cg.PAliqIBSMun = &aliquotaPonto
			cg.VTribIBSMun = &valor
		}
		res.CompraGovernamental = cg
	}

	if temTributacaoRegular {
		z := decZero()
		res.TributoCalculado = z
		res.TributoDevido = &z
		res.Aliquota = &z
	} else if aliquotaDivididaPorCem && resultadoAliquota != nil {
		p := fracaoParaPct(*resultadoAliquota)
		res.Aliquota = &p
	} else {
		res.Aliquota = resultadoAliquota
	}
	return res, nil
}

func (s *Servico) buscarAliquotaPadrao(ctx context.Context, tributoID, ufCodigo, municipioCodigo int64, data string) (tributo.Decimal, error) {
	uf, mun := int64(0), int64(0)
	switch tributoID {
	case catalogo.TributoIBSUF:
		uf = ufCodigo
	case catalogo.TributoIBSMun:
		mun = municipioCodigo
	}
	a, err := s.Catalogo.ConsultarAliquotaPadrao(ctx, tributoID, uf, mun, data)
	if err != nil {
		if errors.Is(err, catalogo.ErrNaoEncontrado) {
			return tributo.Decimal{}, novoErro("CAL-001", "", fmt.Sprintf("Alíquota de referencia ou padrão não encontrada para o tributo com id %d, UF %d, município %d e data %s", tributoID, ufCodigo, municipioCodigo, data))
		}
		return tributo.Decimal{}, erroInterno("falha ao consultar alíquota padrão")
	}
	referencia, err := decTexto(a.ValorReferencia)
	if err != nil {
		return tributo.Decimal{}, erroInterno("alíquota de referência inválida no catálogo")
	}
	if a.ValorProprio == nil {
		return pctParaFracao(referencia), nil
	}
	propria, err := decTexto(*a.ValorProprio)
	if err != nil {
		return tributo.Decimal{}, erroInterno("alíquota padrão inválida no catálogo")
	}
	switch a.FormaAplicacao {
	case "ACRESCIMO":
		return pctParaFracao(referencia.Somar(propria)), nil
	case "DECRESCIMO":
		res := referencia.Subtrair(propria)
		if res.Sinal() < 0 {
			return tributo.Decimal{}, novoErro("CAL-005", "", "Alíquota aplicável resultante não pode ter valor negativo")
		}
		return pctParaFracao(res), nil
	case "SUBSTITUICAO":
		return pctParaFracao(propria), nil
	default:
		return tributo.Decimal{}, novoErro("CAL-005", "", "Forma de aplicação da alíquota própria não tratada")
	}
}

func (s *Servico) buscarAliquotaReferencia(ctx context.Context, tributoID int64, data string) (tributo.Decimal, error) {
	a, err := s.Catalogo.ConsultarAliquotaReferencia(ctx, tributoID, data)
	if err != nil {
		return tributo.Decimal{}, novoErro("CAL-003", "", fmt.Sprintf("Alíquota de referência não encontrada para o tributo com id %d e data %s", tributoID, data))
	}
	d, err := decTexto(a.Valor)
	if err != nil {
		return tributo.Decimal{}, erroInterno("alíquota de referência inválida no catálogo")
	}
	return pctParaFracao(d), nil
}

func (s *Servico) buscarAliquotaUniformeSetorial(ctx context.Context, item *ItemEntrada, tributoID, classificacaoID int64, data string) (tributo.Decimal, error) {
	nbs := strings.TrimSpace(item.NBS)
	if nbs != "" {
		reg, err := s.Catalogo.ConsultarAliquotaAdValoremServico(ctx, nbs, tributoID, classificacaoID, data)
		if err == nil && reg.Valor != nil && strings.TrimSpace(*reg.Valor) != "" {
			d, errP := decTexto(*reg.Valor)
			if errP != nil {
				return tributo.Decimal{}, erroInterno("alíquota uniforme setorial inválida no catálogo")
			}
			return pctParaFracao(d), nil
		}
		if err != nil && !errors.Is(err, catalogo.ErrNaoEncontrado) && !errors.Is(err, catalogo.ErrEntradaInvalida) {
			return tributo.Decimal{}, erroInterno("falha ao consultar alíquota uniforme setorial")
		}
	}
	reg, err := s.Catalogo.ConsultarAliquotaAdValoremPorClassificacao(ctx, tributoID, classificacaoID, data)
	if err != nil || reg.Valor == nil || strings.TrimSpace(*reg.Valor) == "" {
		return tributo.Decimal{}, novoErro("REG-023", "", fmt.Sprintf("Alíquota uniforme setorial não encontrada em %s", data))
	}
	d, errP := decTexto(*reg.Valor)
	if errP != nil {
		return tributo.Decimal{}, erroInterno("alíquota uniforme setorial inválida no catálogo")
	}
	return pctParaFracao(d), nil
}

func (s *Servico) buscarAliquotaFixa(ctx context.Context, tributoID, classificacaoID int64, data string) (tributo.Decimal, error) {
	reg, err := s.Catalogo.ConsultarAliquotaAdValoremPorClassificacao(ctx, tributoID, classificacaoID, data)
	if err != nil || reg.Valor == nil || strings.TrimSpace(*reg.Valor) == "" {
		return tributo.Decimal{}, novoErro("REG-023", "", fmt.Sprintf("Alíquota fixa não encontrada em %s", data))
	}
	d, errP := decTexto(*reg.Valor)
	if errP != nil {
		return tributo.Decimal{}, erroInterno("alíquota fixa inválida no catálogo")
	}
	return pctParaFracao(d), nil
}

func expressaoUsaAliquota(expr string) bool {
	if strings.TrimSpace(expr) == "" {
		return false
	}
	campos := strings.FieldsFunc(expr, func(r rune) bool {
		return !(r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'))
	})
	for _, c := range campos {
		if c == "aliquota" {
			return true
		}
	}
	return false
}

func strPtr(s string) *string { return &s }

func strPtrPtr(d *tributo.Decimal) *string {
	if d == nil {
		return nil
	}
	s := fmtAliquota(*d)
	return &s
}

func (s *Servico) montarIBSCBS(ctx context.Context, item *ItemEntrada, cbs, uf, mun *resultadoCbsIbs,
	tpEnteGov *int, data string, pTransferenciaCBS, pRedutor tributo.Decimal, ufSigla string) *IBSCBSSaida {
	saida := &IBSCBSSaida{CST: item.CST, CClassTrib: item.CClassTrib}
	if cbs == nil && uf == nil && mun == nil {
		return saida
	}
	var vBC *tributo.Decimal
	if mun != nil {
		v := mun.BaseCalculo
		vBC = &v
	} else if uf != nil {
		v := uf.BaseCalculo
		vBC = &v
	} else if cbs != nil {
		v := cbs.BaseCalculo
		vBC = &v
	}

	compraGov := montarCompraGovernamental(cbs, uf, mun)
	if compraGov != nil && tpEnteGov != nil && vBC != nil {
		efetiva := calcularCompraGovEfetiva(compraGov, *tpEnteGov, pTransferenciaCBS, data, *vBC)
		if efetiva != nil {
			aplicarImpactoCompraGov(cbs, efetiva.PAliqCBS, efetiva.VTribCBS, *vBC)
			aplicarImpactoCompraGov(uf, efetiva.PAliqIBSUF, efetiva.VTribIBSUF, *vBC)
			aplicarImpactoCompraGov(mun, efetiva.PAliqIBSMun, efetiva.VTribIBSMun, *vBC)
		}
	}

	grupo := &GrupoIBSCBSSaida{}
	if vBC != nil {
		grupo.VBC = strPtr(fmtMoeda(*vBC))
	}
	var vIBSUF, vIBSMun tributo.Decimal
	if uf != nil {
		p := ""
		if uf.Aliquota != nil {
			p = fmtAliquota(*uf.Aliquota)
		}
		grupo.GIBSUF = &IBSUFSaida{
			PIBSUF: p,
			GDif:   montarDiferimento(uf.GrupoDiferimento),
			GRed:   montarReducao(uf.GrupoReducao),
			VIBSUF: fmtMoeda(decValor(uf.TributoDevido)),
		}
		vIBSUF = decValor(uf.TributoDevido)
	}
	if mun != nil {
		p := ""
		if mun.Aliquota != nil {
			p = fmtAliquota(*mun.Aliquota)
		}
		grupo.GIBSMun = &IBSMunSaida{
			PIBSMun: p,
			GDif:    montarDiferimento(mun.GrupoDiferimento),
			GRed:    montarReducao(mun.GrupoReducao),
			VIBSMun: fmtMoeda(decValor(mun.TributoDevido)),
		}
		vIBSMun = decValor(mun.TributoDevido)
	}
	vIBS := vIBSUF.Somar(vIBSMun)
	grupo.VIBS = strPtr(fmtMoeda(vIBS))
	if cbs != nil {
		p := ""
		if cbs.Aliquota != nil {
			p = fmtAliquota(*cbs.Aliquota)
		}
		grupo.GCBS = &CBSSaida{
			PCBS: p,
			GDif: montarDiferimento(cbs.GrupoDiferimento),
			GRed: montarReducao(cbs.GrupoReducao),
			VCBS: fmtMoeda(decValor(cbs.TributoDevido)),
		}
	}
	grupo.GTribRegular = montarTributacaoRegular(cbs, uf, mun)
	if grupo.GTribRegular != nil && compraGov != nil {
		compraGov = &TributacaoCompraGovernamentalSaida{
			PAliqIBSUF:  "0.00",
			VTribIBSUF:  "0.00",
			PAliqIBSMun: "0.00",
			VTribIBSMun: "0.00",
			PAliqCBS:    "0.00",
			VTribCBS:    "0.00",
		}
	}
	grupo.GTribCompraGov = compraGov
	saida.GIBSCBS = grupo
	return saida
}

func aplicarImpactoCompraGov(r *resultadoCbsIbs, aliquotaEfetiva, valor *tributo.Decimal, vBC tributo.Decimal) {
	if r == nil || aliquotaEfetiva == nil || valor == nil {
		return
	}
	if r.GrupoReducao == nil {
		r.GrupoReducao = &grupoReducaoInterno{PRedAliq: decZero(), PAliqEfet: decZero()}
	}
	if r.TributacaoRegular != nil {
		r.GrupoReducao.PRedAliq = decZero()
		r.GrupoReducao.PAliqEfet = decZero()
		v := decZero()
		r.TributoDevido = &v
		r.TributacaoRegular.AliquotaEfetiva = *aliquotaEfetiva
		r.TributacaoRegular.TributoDevido = *valor
		return
	}
	r.GrupoReducao.PAliqEfet = *aliquotaEfetiva
	if r.GrupoDiferimento == nil {
		v := *valor
		r.TributoDevido = &v
		return
	}
	fracao := pctParaFracao(*aliquotaEfetiva)
	bruto := round2(vBC.Multiplicar(fracao))
	vDif := round2(vBC.Multiplicar(fracao).Multiplicar(pctParaFracao(r.GrupoDiferimento.PDif)))
	r.GrupoDiferimento.VDif = vDif
	devido := bruto.Subtrair(vDif)
	if devido.Sinal() < 0 {
		devido = decZero()
	}
	r.TributoDevido = &devido
}

func calcularCompraGovEfetiva(cg *TributacaoCompraGovernamentalSaida, tpEnteGov int, pTransferenciaCBS tributo.Decimal, data string, vBC tributo.Decimal) *compraGovValoresEfetivos {
	if cg == nil {
		return nil
	}
	pCBS := decTextoOuZero(cg.PAliqCBS)
	pIBSUF := decTextoOuZero(cg.PAliqIBSUF)
	pIBSMun := decTextoOuZero(cg.PAliqIBSMun)
	if data < "2027-01-01" {
		return &compraGovValoresEfetivos{
			PAliqCBS: &pCBS, VTribCBS: strPtrDec(round2(vBC.Multiplicar(pctParaFracao(pCBS)))),
			PAliqIBSUF: &pIBSUF, VTribIBSUF: strPtrDec(round2(vBC.Multiplicar(pctParaFracao(pIBSUF)))),
			PAliqIBSMun: &pIBSMun, VTribIBSMun: strPtrDec(round2(vBC.Multiplicar(pctParaFracao(pIBSMun)))),
		}
	}
	soma := pCBS.Somar(pIBSUF).Somar(pIBSMun)
	zero := decZero()
	comAliquotas := func(aCBS, aUF, aMun tributo.Decimal) *compraGovValoresEfetivos {
		return &compraGovValoresEfetivos{
			PAliqCBS: &aCBS, VTribCBS: strPtrDec(round2(vBC.Multiplicar(pctParaFracao(aCBS)))),
			PAliqIBSUF: &aUF, VTribIBSUF: strPtrDec(round2(vBC.Multiplicar(pctParaFracao(aUF)))),
			PAliqIBSMun: &aMun, VTribIBSMun: strPtrDec(round2(vBC.Multiplicar(pctParaFracao(aMun)))),
		}
	}
	switch tpEnteGov {
	case 1:
		return comAliquotas(soma, zero, zero)
	case 2, 3:
		cbsFinal := round4(pCBS.Subtrair(pCBS.Multiplicar(pctParaFracao(pTransferenciaCBS))))
		recebedor := soma.Subtrair(cbsFinal)
		return comAliquotas(cbsFinal, recebedor, zero)
	case 4, 5, 6:
		cbsFinal := round4(pCBS.Subtrair(pCBS.Multiplicar(pctParaFracao(pTransferenciaCBS))))
		recebedor := soma.Subtrair(cbsFinal)
		return comAliquotas(cbsFinal, zero, recebedor)
	default:
		cbsFinal := round4(pCBS.Subtrair(pCBS.Multiplicar(pctParaFracao(pTransferenciaCBS))))
		return comAliquotas(cbsFinal, zero, zero)
	}
}

type compraGovValoresEfetivos struct {
	PAliqCBS    *tributo.Decimal
	VTribCBS    *tributo.Decimal
	PAliqIBSUF  *tributo.Decimal
	VTribIBSUF  *tributo.Decimal
	PAliqIBSMun *tributo.Decimal
	VTribIBSMun *tributo.Decimal
}

func strPtrDec(d tributo.Decimal) *tributo.Decimal {
	return &d
}

func montarReducao(r *grupoReducaoInterno) *ReducaoAliquotaSaida {
	if r == nil {
		return nil
	}
	pRed := fmtAliquota(r.PRedAliq)
	pEfet := fmtAliquota(r.PAliqEfet)
	return &ReducaoAliquotaSaida{PRedAliq: &pRed, PAliqEfet: &pEfet}
}

func montarDiferimento(d *diferimentoInterno) *DiferimentoSaida {
	if d == nil {
		return nil
	}
	v := fmtMoeda(d.VDif)
	return &DiferimentoSaida{PDif: fmtAliquota(d.PDif), VDif: &v}
}

func montarTributacaoRegular(cbs, uf, mun *resultadoCbsIbs) *TributacaoRegularSaida {
	var out *TributacaoRegularSaida
	iniciar := func(tr *tributacaoRegularInterna) *TributacaoRegularSaida {
		if out == nil {
			out = &TributacaoRegularSaida{
				CSTReg:             tr.CST,
				CClassTribReg:      tr.CClassTrib,
				PAliqEfetRegIBSUF:  "0.00",
				VTribRegIBSUF:      "0.00",
				PAliqEfetRegIBSMun: "0.00",
				VTribRegIBSMun:     "0.00",
				PAliqEfetRegCBS:    "0.00",
				VTribRegCBS:        "0.00",
			}
		}
		return out
	}
	if cbs != nil && cbs.TributacaoRegular != nil {
		o := iniciar(cbs.TributacaoRegular)
		o.PAliqEfetRegCBS = fmtAliquota(cbs.TributacaoRegular.AliquotaEfetiva)
		o.VTribRegCBS = fmtMoeda(cbs.TributacaoRegular.TributoDevido)
	}
	if uf != nil && uf.TributacaoRegular != nil {
		o := iniciar(uf.TributacaoRegular)
		o.PAliqEfetRegIBSUF = fmtAliquota(uf.TributacaoRegular.AliquotaEfetiva)
		o.VTribRegIBSUF = fmtMoeda(uf.TributacaoRegular.TributoDevido)
	}
	if mun != nil && mun.TributacaoRegular != nil {
		o := iniciar(mun.TributacaoRegular)
		o.PAliqEfetRegIBSMun = fmtAliquota(mun.TributacaoRegular.AliquotaEfetiva)
		o.VTribRegIBSMun = fmtMoeda(mun.TributacaoRegular.TributoDevido)
	}
	return out
}

func montarCompraGovernamental(cbs, uf, mun *resultadoCbsIbs) *TributacaoCompraGovernamentalSaida {
	var out *TributacaoCompraGovernamentalSaida
	iniciar := func() *TributacaoCompraGovernamentalSaida {
		if out == nil {
			out = &TributacaoCompraGovernamentalSaida{
				PAliqIBSUF:  "0.00",
				VTribIBSUF:  "0.00",
				PAliqIBSMun: "0.00",
				VTribIBSMun: "0.00",
				PAliqCBS:    "0.00",
				VTribCBS:    "0.00",
			}
		}
		return out
	}
	if cbs != nil && cbs.CompraGovernamental != nil {
		o := iniciar()
		if cbs.CompraGovernamental.PAliqCBS != nil {
			o.PAliqCBS = fmtAliquota(*cbs.CompraGovernamental.PAliqCBS)
		}
		if cbs.CompraGovernamental.VTribCBS != nil {
			o.VTribCBS = fmtMoeda(*cbs.CompraGovernamental.VTribCBS)
		}
	}
	if uf != nil && uf.CompraGovernamental != nil {
		o := iniciar()
		if uf.CompraGovernamental.PAliqIBSUF != nil {
			o.PAliqIBSUF = fmtAliquota(*uf.CompraGovernamental.PAliqIBSUF)
		}
		if uf.CompraGovernamental.VTribIBSUF != nil {
			o.VTribIBSUF = fmtMoeda(*uf.CompraGovernamental.VTribIBSUF)
		}
	}
	if mun != nil && mun.CompraGovernamental != nil {
		o := iniciar()
		if mun.CompraGovernamental.PAliqIBSMun != nil {
			o.PAliqIBSMun = fmtAliquota(*mun.CompraGovernamental.PAliqIBSMun)
		}
		if mun.CompraGovernamental.VTribIBSMun != nil {
			o.VTribIBSMun = fmtMoeda(*mun.CompraGovernamental.VTribIBSMun)
		}
	}
	return out
}

func (s *Servico) montarMemoriaCbsIbs(ctx context.Context, classeID, tratamentoID int64, data string, item *ItemEntrada,
	base *tributo.Decimal, cbs, uf, mun *resultadoCbsIbs) (*MemoriaCalculoSaida, error) {
	quantidadeTexto := ""
	if item.Quantidade != nil {
		quantidadeTexto = string(*item.Quantidade)
	}
	gerar := func(r *resultadoCbsIbs) (*string, error) {
		baseCalc := decValor(base)
		var aliquota *tributo.Decimal
		var red *tributo.Decimal
		if r != nil {
			baseCalc = r.BaseCalculo
			aliquota = r.Aliquota
			if r.GrupoReducao != nil {
				v := r.GrupoReducao.PRedAliq
				red = &v
			}
		}
		var dif *diferimentoInterno
		if r != nil {
			dif = r.GrupoDiferimento
		}
		return gerarMemoriaCbsIbs(ctx, s, classeID, tratamentoID, data, &baseCalc, aliquota, red, dif, quantidadeTexto, item.Unidade)
	}
	cbsMem, err := gerar(cbs)
	if err != nil {
		return nil, err
	}
	ufMem, err := gerar(uf)
	if err != nil {
		return nil, err
	}
	munMem, err := gerar(mun)
	if err != nil {
		return nil, err
	}
	return &MemoriaCalculoSaida{CBS: cbsMem, IBSUF: ufMem, IBSMun: munMem}, nil
}

func totalizar(objetos []ObjetoRegularSaida) *ValoresTotaisSaida {
	if len(objetos) == 0 {
		return nil
	}
	var totalIS *tributo.Decimal
	vBC := decZero()
	var gIBSUF, gIBSMun, gCBS *tributo.Decimal
	vIBS := decZero()
	vDifIBSUF := decZero()
	vDifIBSMun := decZero()
	vDifCBS := decZero()

	for _, obj := range objetos {
		if obj.TribCalc == nil {
			continue
		}
		if obj.TribCalc.IS != nil {
			val := parseSaidaDecimal(obj.TribCalc.IS.VIS)
			if totalIS == nil {
				t := val
				totalIS = &t
			} else {
				soma := totalIS.Somar(val)
				totalIS = &soma
			}
		}
		if obj.TribCalc.IBSCBS == nil {
			continue
		}
		g := obj.TribCalc.IBSCBS.GIBSCBS
		if g == nil {
			continue
		}
		if g.VBC != nil {
			vBC = vBC.Somar(parseSaidaDecimal(g.VBC))
		}
		if g.GIBSUF != nil {
			if gIBSUF == nil {
				z := decZero()
				gIBSUF = &z
			}
			*gIBSUF = gIBSUF.Somar(parseSaidaDecimal(&g.GIBSUF.VIBSUF))
			if g.GIBSUF.GDif != nil {
				vDifIBSUF = vDifIBSUF.Somar(parseSaidaDecimal(g.GIBSUF.GDif.VDif))
			}
		}
		if g.GIBSMun != nil {
			if gIBSMun == nil {
				z := decZero()
				gIBSMun = &z
			}
			*gIBSMun = gIBSMun.Somar(parseSaidaDecimal(&g.GIBSMun.VIBSMun))
			if g.GIBSMun.GDif != nil {
				vDifIBSMun = vDifIBSMun.Somar(parseSaidaDecimal(g.GIBSMun.GDif.VDif))
			}
		}
		if g.VIBS != nil {
			vIBS = vIBS.Somar(parseSaidaDecimal(g.VIBS))
		}
		if g.GCBS != nil {
			if gCBS == nil {
				z := decZero()
				gCBS = &z
			}
			*gCBS = gCBS.Somar(parseSaidaDecimal(&g.GCBS.VCBS))
			if g.GCBS.GDif != nil {
				vDifCBS = vDifCBS.Somar(parseSaidaDecimal(g.GCBS.GDif.VDif))
			}
		}
	}
	if gIBSUF == nil {
		z := decZero()
		gIBSUF = &z
	}
	if gIBSMun == nil {
		z := decZero()
		gIBSMun = &z
	}
	if gCBS == nil {
		z := decZero()
		gCBS = &z
	}
	ibsTotal := &IBSTotalSaida{
		GIBSUF:           &IBSUFTotalSaida{VDif: fmtMoeda(vDifIBSUF), VDevTrib: "0.00", VIBSUF: fmtMoeda(*gIBSUF)},
		GIBSMun:          &IBSMunTotalSaida{VDif: fmtMoeda(vDifIBSMun), VDevTrib: "0.00", VIBSMun: fmtMoeda(*gIBSMun)},
		VIBS:             fmtMoeda(vIBS),
		VCredPres:        "0.00",
		VCredPresCondSus: "0.00",
	}
	cbsTotal := &CBSTotalSaida{
		VDif:             fmtMoeda(vDifCBS),
		VDevTrib:         "0.00",
		VCBS:             fmtMoeda(*gCBS),
		VCredPres:        "0.00",
		VCredPresCondSus: "0.00",
	}
	monoTotal := &MonofasiaTotalSaida{
		VIBSMono:      "0.00",
		VCBSMono:      "0.00",
		VIBSMonoReten: "0.00",
		VCBSMonoReten: "0.00",
		VIBSMonoRet:   "0.00",
		VCBSMonoRet:   "0.00",
	}
	totais := &TributosTotaisSaida{
		IBSCBSTot: &IBSCBSTotalSaida{
			VBCIBSCBS: strPtr(fmtMoeda(vBC)),
			GIBS:      ibsTotal,
			GCBS:      cbsTotal,
			GMono:     monoTotal,
		},
	}
	if totalIS != nil {
		totais.ISTot = &ImpostoSeletivoTotalSaida{VIS: fmtMoeda(*totalIS)}
	}
	return &ValoresTotaisSaida{TribCalc: totais}
}

func parseSaidaDecimal(v *string) tributo.Decimal {
	if v == nil {
		return decZero()
	}
	d, err := decTexto(*v)
	if err != nil {
		return decZero()
	}
	return d
}
