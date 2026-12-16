package catalogo

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestMunicipiosVigenciasComHorarioNormalizadas(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	municipios, err := cat.ListarMunicipios(ctx, "SP", "2026-06-15")
	if err != nil {
		t.Fatalf("ListarMunicipios: %v", err)
	}
	if len(municipios) == 0 {
		t.Fatal("esperava municípios paulistas vigentes")
	}
	for _, m := range municipios {
		if len(m.Vigencia.Inicio) != 10 || strings.ContainsAny(m.Vigencia.Inicio, "T ") {
			t.Fatalf("município %d com início fora de AAAA-MM-DD: %q", m.Codigo, m.Vigencia.Inicio)
		}
		if m.Vigencia.Fim != "" && (len(m.Vigencia.Fim) != 10 || strings.ContainsAny(m.Vigencia.Fim, "T ")) {
			t.Fatalf("município %d com fim fora de AAAA-MM-DD: %q", m.Codigo, m.Vigencia.Fim)
		}
	}

	// O município 353950910 tem fim de vigência com horário no banco oficial.
	historicos, err := cat.ListarMunicipios(ctx, "SP", "2000-04-11")
	if err != nil {
		t.Fatalf("ListarMunicipios histórico: %v", err)
	}
	achou := false
	for _, m := range historicos {
		if m.Codigo == 353950910 {
			achou = true
			if m.Vigencia.Inicio != "1980-01-01" || m.Vigencia.Fim != "2000-04-11" {
				t.Fatalf("vigência histórica inesperada: %+v", m.Vigencia)
			}
		}
	}
	if !achou {
		t.Fatal("município 353950910 deveria estar vigente em 2000-04-11")
	}
}

func TestDominios(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	ufs, err := cat.ListarUFs(ctx)
	if err != nil {
		t.Fatalf("ListarUFs: %v", err)
	}
	if len(ufs) != 28 {
		t.Fatalf("UFs = %d, esperado 28", len(ufs))
	}
	sp, err := cat.ConsultarUF(ctx, "sp")
	if err != nil {
		t.Fatalf("ConsultarUF sigla: %v", err)
	}
	if sp.Codigo != 35 || sp.Sigla != "SP" || sp.Nome != "SÃO PAULO" {
		t.Fatalf("UF inesperada: %+v", sp)
	}
	spPorCodigo, err := cat.ConsultarUF(ctx, "35")
	if err != nil || spPorCodigo != sp {
		t.Fatalf("ConsultarUF código = %+v, err=%v", spPorCodigo, err)
	}
	if _, err := cat.ConsultarUF(ctx, "ZZ"); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("UF inexistente: erro = %v, esperado ErrNaoEncontrado", err)
	}

	municipios, err := cat.ListarMunicipios(ctx, "SP", "2026-06-15")
	if err != nil {
		t.Fatalf("ListarMunicipios: %v", err)
	}
	if len(municipios) == 0 {
		t.Fatal("esperava municípios paulistas vigentes")
	}
	achouSP := false
	for _, m := range municipios {
		if m.Codigo == 3550308 && m.Nome == "São Paulo" && m.UFCodigo == 35 {
			achouSP = true
			break
		}
	}
	if !achouSP {
		t.Fatal("município 3550308 (São Paulo) não encontrado")
	}
	if vazio, err := cat.ListarMunicipios(ctx, "ZZ", "2026-06-15"); err != nil || len(vazio) != 0 {
		t.Fatalf("UF inexistente deveria devolver lista vazia sem erro: len=%d err=%v", len(vazio), err)
	}

	tributos, err := cat.ListarTributos(ctx, "2026-06-15")
	if err != nil {
		t.Fatalf("ListarTributos: %v", err)
	}
	if len(tributos) != 3 {
		t.Fatalf("tributos em 2026 = %d, esperado 3", len(tributos))
	}
	tributos2027, err := cat.ListarTributos(ctx, "2027-01-15")
	if err != nil {
		t.Fatalf("ListarTributos 2027: %v", err)
	}
	if len(tributos2027) != 4 {
		t.Fatalf("tributos em 2027 = %d, esperado 4", len(tributos2027))
	}
	achouCBS := false
	for _, tr := range tributos {
		if tr.ID == TributoCBS && tr.Sigla == "CBS" && tr.EnteFederativo == "UNIÃO" {
			achouCBS = true
		}
	}
	if !achouCBS {
		t.Fatal("tributo CBS não encontrado")
	}

	tipos, err := cat.ListarTiposDFe(ctx, "2026-06-15")
	if err != nil {
		t.Fatalf("ListarTiposDFe: %v", err)
	}
	if len(tipos) != 18 {
		t.Fatalf("tipos de DF-e = %d, esperado 18", len(tipos))
	}
	if tipos[0].Sigla != "BP-e" {
		t.Fatalf("primeiro tipo de DF-e = %q, esperado BP-e", tipos[0].Sigla)
	}

	unidades, err := cat.ListarUnidadesMedida(ctx, "2026-06-15")
	if err != nil {
		t.Fatalf("ListarUnidadesMedida: %v", err)
	}
	if len(unidades) != 5 {
		t.Fatalf("unidades de medida = %d, esperado 5", len(unidades))
	}
	achouVN := false
	for _, u := range unidades {
		if u.ID == 2 && u.Sigla == "VN" {
			achouVN = true
		}
	}
	if !achouVN {
		t.Fatal("unidade VN não encontrada")
	}

	indicadores, err := cat.ListarIndicadoresOperacao(ctx, "2026-06-15")
	if err != nil {
		t.Fatalf("ListarIndicadoresOperacao: %v", err)
	}
	if len(indicadores) == 0 {
		t.Fatal("esperava indicadores de operação vigentes")
	}
	for i, ind := range indicadores {
		if ind.Codigo == "" || ind.LocalIncidencia == "" {
			t.Fatalf("indicador incompleto: %+v", ind)
		}
		if i > 0 && indicadores[i-1].Codigo > ind.Codigo {
			t.Fatalf("indicadores fora de ordem: %q antes de %q", indicadores[i-1].Codigo, ind.Codigo)
		}
	}

	servicos, err := cat.ListarServicosLC116(ctx, "2026-06-15")
	if err != nil {
		t.Fatalf("ListarServicosLC116: %v", err)
	}
	if len(servicos) != 255 {
		t.Fatalf("itens da LC 116 = %d, esperado 255", len(servicos))
	}

	atividades2026, err := cat.ListarAtividadesSimplesNacional(ctx, "2026-06-15")
	if err != nil {
		t.Fatalf("ListarAtividadesSimplesNacional 2026: %v", err)
	}
	if len(atividades2026) != 0 {
		t.Fatalf("atividades do Simples em 2026 = %d, esperado 0", len(atividades2026))
	}
	atividades, err := cat.ListarAtividadesSimplesNacional(ctx, "2027-06-15")
	if err != nil {
		t.Fatalf("ListarAtividadesSimplesNacional 2027: %v", err)
	}
	if len(atividades) != 15 {
		t.Fatalf("atividades do Simples em 2027 = %d, esperado 15", len(atividades))
	}
	if atividades[0].Ordem != 1 || atividades[0].CativSN != "01" || atividades[0].Rotulo != "I" {
		t.Fatalf("primeira atividade inesperada: %+v", atividades[0])
	}

	situacoes, err := cat.ListarSituacoesTributarias(ctx, 0, "2026-06-15")
	if err != nil {
		t.Fatalf("ListarSituacoesTributarias: %v", err)
	}
	if len(situacoes) == 0 {
		t.Fatal("esperava situações tributárias vigentes")
	}
	situacoesCBS, err := cat.ListarSituacoesTributarias(ctx, TributoCBS, "2026-06-15")
	if err != nil {
		t.Fatalf("ListarSituacoesTributarias CBS: %v", err)
	}
	if len(situacoesCBS) == 0 || situacoesCBS[0].Codigo != "000" {
		t.Fatalf("situações de CBS inesperadas: %+v", situacoesCBS)
	}
	situacoesIS2026, err := cat.ListarSituacoesTributarias(ctx, TributoIS, "2026-06-15")
	if err != nil {
		t.Fatalf("ListarSituacoesTributarias IS 2026: %v", err)
	}
	if len(situacoesIS2026) != 0 {
		t.Fatalf("situações de IS em 2026 = %d, esperado 0", len(situacoesIS2026))
	}
	situacoesIS2027, err := cat.ListarSituacoesTributarias(ctx, TributoIS, "2027-01-15")
	if err != nil {
		t.Fatalf("ListarSituacoesTributarias IS 2027: %v", err)
	}
	if len(situacoesIS2027) != 7 {
		t.Fatalf("situações de IS em 2027 = %d, esperado 7", len(situacoesIS2027))
	}
	if situacoesIS2027[0].Codigo != "000" || situacoesIS2027[0].Descricao != "Tributado com Imposto Seletivo" {
		t.Fatalf("primeira situação de IS em 2027 inesperada: %+v", situacoesIS2027[0])
	}

	if _, err := cat.ListarTributos(ctx, "data-invalida"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("data inválida: erro = %v, esperado ErrEntradaInvalida", err)
	}
}
