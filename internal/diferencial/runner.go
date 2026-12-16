package diferencial

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Executor é a interface de execução do lado Go (servidor local ou fake em
// testes).
type Executor interface {
	Executar(ctx context.Context, caso Caso) (Resposta, error)
}

// Executar roda o corpus contra o executor Go e contra a fonte esperada
// (oráculo Java quando configurado, senão fixture curada). Casos gerados sem
// oráculo ficam marcados como ignorados, sem virar divergência.
func Executar(ctx context.Context, casos []Caso, executor Executor, opts OpcoesRunner) Relatorio {
	agora := opts.Agora
	if agora == nil {
		agora = time.Now
	}
	cliente := opts.Cliente
	if cliente == nil {
		cliente = clientePadrao
	}
	maxDiv := opts.MaxDivergencias
	if maxDiv <= 0 {
		maxDiv = 200
	}
	rel := Relatorio{
		GeradoEm:     agora().UTC().Format(time.RFC3339),
		Total:        len(casos),
		PorRegime:    []ResumoAgrupado{},
		PorFonte:     []ResumoAgrupado{},
		Divergencias: []ResultadoCaso{},
	}

	porRegime := map[string]*ResumoAgrupado{}
	porFonte := map[string]*ResumoAgrupado{}
	contar := func(m map[string]*ResumoAgrupado, chave string, res ResultadoCaso) {
		grupo := m[chave]
		if grupo == nil {
			grupo = &ResumoAgrupado{Chave: chave}
			m[chave] = grupo
		}
		grupo.Total++
		switch {
		case res.Ignorado:
			grupo.Ignorados++
		case res.Igual:
			grupo.Iguais++
		default:
			grupo.Divergentes++
		}
	}

	for _, caso := range casos {
		resultado := executarCaso(ctx, cliente, executor, caso, opts)
		if resultado.Ignorado {
			rel.Ignorados++
		} else if resultado.Igual {
			rel.Iguais++
		} else {
			rel.Divergentes++
			if len(rel.Divergencias) < maxDiv {
				rel.Divergencias = append(rel.Divergencias, resultado)
			} else {
				rel.Truncado = true
			}
		}
		contar(porRegime, valorOu(caso.Regime, "desconhecido"), resultado)
		contar(porFonte, valorOu(resultado.Fonte, FonteNenhuma), resultado)
	}

	rel.PorRegime = ordenarResumos(porRegime)
	rel.PorFonte = ordenarResumos(porFonte)
	return rel
}

func executarCaso(ctx context.Context, cliente HTTPCliente, executor Executor, caso Caso, opts OpcoesRunner) ResultadoCaso {
	res := ResultadoCaso{
		Nome:     caso.Nome,
		Origem:   caso.Origem,
		Regime:   caso.Regime,
		Operacao: caso.Operacao,
		Fonte:    FonteNenhuma,
	}
	if executor == nil {
		res.Diferenca = &Diferenca{Caminho: "$", Motivo: "executor Go ausente"}
		return res
	}
	goResposta, errGo := executor.Executar(ctx, caso)
	if errGo == nil {
		res.StatusGo = goResposta.Status
		res.HashGo = hashCurto(goResposta.Corpo)
	}

	esperado, fonte, ignorar, errEsperado := respostaEsperada(ctx, cliente, caso, opts)
	res.Fonte = fonte
	if ignorar {
		res.Ignorado = true
		res.MotivoIgnorado = "sem oráculo Java configurado para o regime"
		return res
	}
	if errEsperado == nil {
		res.StatusEsperado = esperado.Status
		res.HashEsperado = hashCurto(esperado.Corpo)
	}
	if errGo != nil {
		res.Diferenca = &Diferenca{Caminho: "$", Motivo: "falha ao executar o lado Go"}
		return res
	}
	if errEsperado != nil {
		res.Diferenca = &Diferenca{Caminho: "$", Motivo: "falha ao obter resposta esperada"}
		return res
	}
	if goResposta.Status != esperado.Status {
		res.Diferenca = &Diferenca{
			Caminho: "$status",
			Motivo:  fmt.Sprintf("status HTTP %d x %d", goResposta.Status, esperado.Status),
		}
		return res
	}
	diff, err := CompararJSON(goResposta.Corpo, esperado.Corpo, OpcoesComparacao{})
	if err != nil {
		res.Diferenca = &Diferenca{Caminho: "$", Motivo: "resposta não é JSON válido"}
		return res
	}
	if diff != nil {
		res.Diferenca = diff
		return res
	}
	res.Igual = true
	return res
}

func respostaEsperada(ctx context.Context, cliente HTTPCliente, caso Caso, opts OpcoesRunner) (Resposta, string, bool, error) {
	base := ""
	switch caso.Regime {
	case RegimeRegular:
		base = strings.TrimSpace(opts.URLRegular)
	case RegimeSimples:
		base = strings.TrimSpace(opts.URLSimples)
	}
	if base != "" {
		resposta, err := ExecutarCasoOracle(ctx, cliente, base, caso)
		return resposta, FonteOraculo, false, err
	}
	if len(strings.TrimSpace(string(caso.Resposta))) > 0 && string(caso.Resposta) != "null" {
		return Resposta{Status: 200, Corpo: caso.Resposta}, FonteFixture, false, nil
	}
	return Resposta{}, FonteNenhuma, true, nil
}

func valorOu(valor, padrao string) string {
	if strings.TrimSpace(valor) == "" {
		return padrao
	}
	return valor
}

func ordenarResumos(m map[string]*ResumoAgrupado) []ResumoAgrupado {
	out := make([]ResumoAgrupado, 0, len(m))
	for _, resumo := range m {
		out = append(out, *resumo)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Chave < out[j].Chave })
	return out
}
