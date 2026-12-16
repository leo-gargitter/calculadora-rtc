package diferencial

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
)

type enteGerado struct {
	Municipio int64
	UF        string
	Rotulo    string
}

type poolCompetencia struct {
	Data           string
	NCMs           []string
	NBSs           []string
	Classificacoes []catalogo.ClassificacaoTributaria
	Entes          []enteGerado
	Atividades     []string
}

var competenciasPadrao = []string{"2026-01-01", "2027-03-15"}

var entesCandidatos = []enteGerado{
	{Municipio: 4314902, UF: "RS", Rotulo: "4314902/RS"},
	{Municipio: 3550308, UF: "SP", Rotulo: "3550308/SP"},
	{Municipio: 1200013, UF: "AC", Rotulo: "1200013/AC"},
}

// GerarCorpus monta um corpus sintético determinístico combinando valores do
// catálogo oficial nos eixos NCM x NBS x cClassTrib x ente x competência x
// regime. Não usa relógio nem aleatoriedade: a mesma versão do catálogo gera
// exatamente o mesmo corpus.
func GerarCorpus(ctx context.Context, cat *catalogo.Catalogo, opts OpcoesGeracao) ([]Caso, error) {
	if cat == nil {
		return nil, fmt.Errorf("catálogo obrigatório para gerar corpus")
	}
	maxCasos := opts.MaxCasos
	if maxCasos <= 0 {
		maxCasos = 48
	}
	limite := opts.LimitePorDimensao
	if limite <= 0 {
		limite = 4
	}
	competencias := opts.Competencias
	if len(competencias) == 0 {
		competencias = competenciasPadrao
	}
	competencias = append([]string(nil), competencias...)
	sort.Strings(competencias)

	pools := make([]poolCompetencia, 0, len(competencias))
	for _, data := range competencias {
		pool, err := montarPoolCompetencia(ctx, cat, data, limite)
		if err != nil {
			return nil, err
		}
		pools = append(pools, pool)
	}
	if len(pools) == 0 {
		return nil, fmt.Errorf("nenhuma competência disponível para gerar corpus")
	}

	regimes := []string{RegimeRegular, RegimeSimples}
	casos := make([]Caso, 0, maxCasos)
	for i := 0; i < maxCasos; i++ {
		pool := pools[i%len(pools)]
		if len(pool.NCMs) == 0 || len(pool.NBSs) == 0 || len(pool.Classificacoes) == 0 || len(pool.Entes) == 0 {
			continue
		}
		ncm := pool.NCMs[i%len(pool.NCMs)]
		nbs := pool.NBSs[(i+1)%len(pool.NBSs)]
		classe := pool.Classificacoes[(i+2)%len(pool.Classificacoes)]
		ente := pool.Entes[(i+3)%len(pool.Entes)]
		regime := regimes[(i+4)%len(regimes)]
		atividade := "01"
		if len(pool.Atividades) > 0 {
			atividade = pool.Atividades[(i+5)%len(pool.Atividades)]
		}

		caso, err := montarCasoGerado(i, pool.Data, ncm, nbs, classe, ente, atividade, regime)
		if err != nil {
			return nil, err
		}
		casos = append(casos, caso)
	}
	if len(casos) == 0 {
		return nil, fmt.Errorf("corpus gerado vazio")
	}
	return casos, nil
}

func montarPoolCompetencia(ctx context.Context, cat *catalogo.Catalogo, data string, limite int) (poolCompetencia, error) {
	pool := poolCompetencia{Data: data}
	ncms, err := cat.ListarNCM(ctx, data)
	if err != nil {
		return pool, fmt.Errorf("gerar corpus: listar NCM em %s: %w", data, err)
	}
	for _, idx := range amostrarEstavel(len(ncms), limite) {
		pool.NCMs = append(pool.NCMs, ncms[idx].Codigo)
	}
	nbss, err := cat.ListarNBS(ctx, data)
	if err != nil {
		return pool, fmt.Errorf("gerar corpus: listar NBS em %s: %w", data, err)
	}
	for _, idx := range amostrarEstavel(len(nbss), limite) {
		pool.NBSs = append(pool.NBSs, nbss[idx].Codigo)
	}
	classes, err := cat.ListarClassificacoes(ctx, data)
	if err != nil {
		return pool, fmt.Errorf("gerar corpus: listar classificações em %s: %w", data, err)
	}
	vistas := map[string]bool{}
	for _, idx := range amostrarEstavel(len(classes), limite+2) {
		cl := classes[idx]
		if cl.Codigo == "" || vistas[cl.Codigo] {
			continue
		}
		vistas[cl.Codigo] = true
		pool.Classificacoes = append(pool.Classificacoes, cl)
		if len(pool.Classificacoes) >= limite {
			break
		}
	}
	for _, candidato := range entesCandidatos {
		if _, err := cat.ConsultarMunicipioRegular(ctx, candidato.Municipio); err == nil {
			pool.Entes = append(pool.Entes, candidato)
		}
	}
	atividades, err := cat.ListarAtividadesSimplesNacional(ctx, data)
	if err != nil {
		return pool, fmt.Errorf("gerar corpus: listar atividades em %s: %w", data, err)
	}
	for _, idx := range amostrarEstavel(len(atividades), limite) {
		if codigo := atividades[idx].CativSN; codigo != "" {
			pool.Atividades = append(pool.Atividades, codigo)
		}
	}
	return pool, nil
}

func amostrarEstavel(total, limite int) []int {
	if total <= 0 || limite <= 0 {
		return nil
	}
	if total <= limite {
		out := make([]int, total)
		for i := range out {
			out[i] = i
		}
		return out
	}
	out := make([]int, 0, limite)
	vistos := map[int]bool{}
	for i := 0; i < limite; i++ {
		idx := i * total / limite
		if idx >= total {
			idx = total - 1
		}
		if vistos[idx] {
			continue
		}
		vistos[idx] = true
		out = append(out, idx)
	}
	return out
}

func montarCasoGerado(indice int, data, ncm, nbs string, classe catalogo.ClassificacaoTributaria, ente enteGerado, atividade, regime string) (Caso, error) {
	nomeBase := fmt.Sprintf("gerado/%s/%s/%02d", regime, data, indice)
	dimensoes := &Dimensoes{
		NCM:         ncm,
		NBS:         nbs,
		CClassTrib:  classe.Codigo,
		Ente:        ente.Rotulo,
		Competencia: data,
		Regime:      regime,
	}
	switch regime {
	case RegimeRegular:
		return montarCasoRegular(indice, nomeBase, data, ncm, nbs, classe, ente, dimensoes)
	case RegimeSimples:
		return montarCasoSimples(indice, nomeBase, data, ncm, nbs, classe, ente, atividade, dimensoes)
	default:
		return Caso{}, fmt.Errorf("regime desconhecido para corpus: %s", regime)
	}
}

func montarCasoRegular(indice int, nome, data, ncm, nbs string, classe catalogo.ClassificacaoTributaria, ente enteGerado, dimensoes *Dimensoes) (Caso, error) {
	servico := indice%2 == 1
	item := map[string]any{
		"numero":      1,
		"cst":         classe.CST,
		"cClassTrib":  classe.Codigo,
		"baseCalculo": 1000 + indice,
		"quantidade":  1,
		"unidade":     "VN",
	}
	if servico {
		item["nbs"] = nbs
	} else {
		item["ncm"] = ncm
	}
	requisicao := map[string]any{
		"id":            fmt.Sprintf("gerado-regular-%02d", indice),
		"versao":        "0.0.1",
		"dhFatoGerador": data + "T09:00:00-03:00",
		"municipio":     ente.Municipio,
		"uf":            ente.UF,
		"itens":         []any{item},
	}
	operacao := "calcularRegimeGeral"
	caminho := "/api/calculadora/regime-geral"
	if indice%4 >= 2 {
		operacao = "calcularObservabilidadeRegimeGeral"
		caminho = "/api/calculadora/observabilidade/regime-geral"
	}
	corpo, err := json.Marshal(requisicao)
	if err != nil {
		return Caso{}, fmt.Errorf("montar caso gerado %s: %w", nome, err)
	}
	return Caso{
		Nome:       nome + "/" + nomenclaturaDoCaso(servico, ncm, nbs),
		Origem:     OrigemGerado,
		Regime:     RegimeRegular,
		Metodo:     "POST",
		Caminho:    caminho,
		Operacao:   operacao,
		Requisicao: corpo,
		Dimensoes:  dimensoes,
	}, nil
}

func montarCasoSimples(indice int, nome, data, ncm, nbs string, classe catalogo.ClassificacaoTributaria, ente enteGerado, atividade string, dimensoes *Dimensoes) (Caso, error) {
	servico := indice%2 == 1
	item := map[string]any{
		"numero":               1,
		"cAtivSN":              atividade,
		"cClassTrib":           classe.Codigo,
		"baseCalculo":          fmt.Sprintf("%d.00", 1000+indice),
		"valorImpostoSeletivo": "0.00",
	}
	requisicao := map[string]any{
		"id":     fmt.Sprintf("gerado-simples-%02d", indice),
		"versao": "3.0.0",
		"data":   data,
	}
	if servico {
		item["nbs"] = nbs
		item["tribISSQN"] = "1"
		item["tpRetISSQN"] = "1"
		requisicao["tpDoc"] = "91"
		requisicao["opSimpNac"] = "3"
		requisicao["regApIBSCBSSN"] = "1"
		requisicao["regApTribSN"] = "1"
		requisicao["aliquotasEfetivas"] = map[string]any{
			"fatorR":               false,
			"impedimentoSublimite": false,
			"anexoIII": map[string]any{
				"pCBSSN": "2.3874",
				"pIBSSN": "0.0263",
			},
		}
	} else {
		item["ncm"] = ncm
		requisicao["tpDoc"] = "55"
		requisicao["CRT"] = "1"
		if indice%4 == 0 {
			item["pIBSSN"] = "0.0129"
			item["pCBSSN"] = "1.1612"
		} else {
			requisicao["aliquotasEfetivas"] = map[string]any{
				"fatorR":               false,
				"impedimentoSublimite": false,
				"anexoI": map[string]any{
					"pCBSSN": "1.1612",
					"pIBSSN": "0.0129",
				},
			}
		}
	}
	requisicao["itens"] = []any{item}

	operacao := "calcularObservabilidadeSimplesNacionalNaoAssistido"
	caminho := "/api/calculadora/observabilidade/simples-nacional/nao-assistido"
	if !servico && indice%4 == 0 {
		operacao = "calcularObservabilidadeSimplesNacional"
		caminho = "/api/calculadora/observabilidade/simples-nacional"
	}
	corpo, err := json.Marshal(requisicao)
	if err != nil {
		return Caso{}, fmt.Errorf("montar caso gerado %s: %w", nome, err)
	}
	return Caso{
		Nome:       nome + "/" + nomenclaturaDoCaso(servico, ncm, nbs),
		Origem:     OrigemGerado,
		Regime:     RegimeSimples,
		Metodo:     "POST",
		Caminho:    caminho,
		Operacao:   operacao,
		Requisicao: corpo,
		Dimensoes:  dimensoes,
	}, nil
}

func nomenclaturaDoCaso(servico bool, ncm, nbs string) string {
	if servico {
		return "nbs-" + nbs
	}
	return "ncm-" + ncm
}
