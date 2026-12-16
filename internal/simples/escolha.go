package simples

import (
	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
)

type atividadeItem struct {
	codigo     string
	atividade  *catalogo.AtividadeSimplesNacional
	admissivel bool
}

func (a atividadeItem) valida() bool {
	return a.atividade != nil && a.admissivel
}

type escolhaPar struct {
	anexo                       *string
	tipoAliquota                *string
	regra                       *string
	par                         *valoresPar
	parSemRedistribuicaoAusente bool
	caminhoPar                  string
	motivo                      string
}

func ptrTexto(s string) *string { return &s }

func escolherPar(atividade atividadeItem, linha *linhaAliquotas, fatos map[string]int, situacoes []catalogo.SituacaoISSParAliquotaSimples) escolhaPar {
	if !atividade.admissivel {
		return escolhaPar{regra: ptrTexto("DOCUMENTO"), motivo: "ATIVIDADE_INADMISSIVEL_NO_DOCUMENTO"}
	}
	if atividade.atividade == nil {
		return escolhaPar{motivo: "ATIVIDADE_DESCONHECIDA"}
	}
	anexoCom := atividade.atividade.AnexoComFatorR
	anexoSem := atividade.atividade.AnexoSemFatorR
	if anexoCom == "" && anexoSem == "" {
		return escolhaPar{
			tipoAliquota: ptrTexto("SEM_ALIQUOTA"),
			regra:        ptrTexto("ATIVIDADE_NAO_TRIBUTADA"),
			par:          parZero(),
			motivo:       "ATIVIDADE_SEM_ANEXO",
		}
	}
	anexo := anexoSem
	if anexoCom != "" {
		if linha == nil || linha.fatorR == nil {
			return escolhaPar{motivo: "FATOR_R_AUSENTE"}
		}
		if *linha.fatorR {
			anexo = anexoCom
		}
	}
	al := linha.anexo(anexo)
	var parDoAnexo *valoresPar
	if al != nil {
		parDoAnexo = al.com
	}
	caminho := "anexo" + anexo
	if !anexoComISS(anexo) {
		tipo := "PAR_UNICO"
		regra := "ANEXO_SEM_ISS"
		return escolhido(ptrTexto(anexo), &tipo, &regra, parDoAnexo, false, caminho)
	}

	regra := "PADRAO"
	tipo := "COM_REDISTRIBUICAO"
	situacao := func(regraNome string) *catalogo.SituacaoISSParAliquotaSimples {
		for i := range situacoes {
			s := &situacoes[i]
			if s.Regra == regraNome && s.Valor == fatos[s.Campo] {
				return s
			}
		}
		return nil
	}
	if linha != nil && linha.impedimento {
		regra = "ISS_FORA_DO_SIMPLES"
		tipo = "SEM_REDISTRIBUICAO"
	} else if s := situacao("ISS_FORA_DO_SIMPLES"); s != nil {
		regra = s.Regra
		tipo = s.TipoAliquota
	} else if !atividade.atividade.ISSNoSimples {
		regra = "ATIVIDADE_SEM_ISS"
		tipo = "SEM_REDISTRIBUICAO"
	} else {
		for _, candidata := range []string{"ISS_NAO_INCIDE", "ISENCAO_MUNICIPAL", "ISS_RETIDO"} {
			if s := situacao(candidata); s != nil {
				regra = s.Regra
				tipo = s.TipoAliquota
				break
			}
		}
	}
	if tipo != "SEM_REDISTRIBUICAO" {
		return escolhido(ptrTexto(anexo), &tipo, &regra, parDoAnexo, false, caminho)
	}
	if al != nil && al.sem != nil {
		return escolhido(ptrTexto(anexo), &tipo, &regra, al.sem, false, caminho+"/semRedistribuicaoISS")
	}
	return escolhido(ptrTexto(anexo), &tipo, &regra, parDoAnexo, true, caminho)
}

func escolhido(anexo *string, tipo *string, regra *string, par *valoresPar, semAusente bool, caminho string) escolhaPar {
	motivo := "RESOLVIDA"
	if par == nil || par.valores.pCBS == nil {
		motivo = "ANEXO_SEM_ALIQUOTA"
	}
	return escolhaPar{
		anexo: anexo, tipoAliquota: tipo, regra: regra, par: par,
		parSemRedistribuicaoAusente: semAusente, caminhoPar: caminho, motivo: motivo,
	}
}

func avisoParSemRedistribuicaoAusente(anexo string) string {
	return "Par sem redistribuição do ISS ausente no anexo " + anexo + "; aplicado o par com redistribuição, igual quando o ISS não passa do teto."
}
