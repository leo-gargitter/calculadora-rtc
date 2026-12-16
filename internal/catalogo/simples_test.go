package catalogo

import (
	"context"
	"testing"
)

func abrirCatalogoSimplesTeste(t *testing.T) *Catalogo {
	t.Helper()
	cat, err := AbrirComOpcoes(context.Background(), Opcoes{DirCache: t.TempDir()})
	if err != nil {
		t.Fatalf("abrir catálogo: %v", err)
	}
	t.Cleanup(func() { cat.Close() })
	return cat
}

func TestConsultasSimplesNacional(t *testing.T) {
	ctx := context.Background()
	cat := abrirCatalogoSimplesTeste(t)

	doc, err := cat.BuscarTipoDFeCalculoSimples(ctx, 55, "2027-03-15")
	if err != nil {
		t.Fatalf("documento 55: %v", err)
	}
	if doc.Vocabulario != "CRT" || doc.Sigla != "NF-e" || !doc.AdmiteIS || !doc.PermiteNCMZero {
		t.Fatalf("documento inesperado: %+v", doc)
	}
	if doc.CasasAliquota != nil || doc.MaximoItens != nil {
		t.Fatalf("parametrização inesperada: %+v", doc)
	}
	nfse, err := cat.BuscarTipoDFeCalculoSimples(ctx, 91, "2027-03-15")
	if err != nil {
		t.Fatalf("documento 91: %v", err)
	}
	if nfse.Vocabulario != "NFSE" || nfse.CasasAliquota == nil || *nfse.CasasAliquota != 2 || nfse.AdmiteIS {
		t.Fatalf("NFS-e inesperada: %+v", nfse)
	}
	if _, err := cat.BuscarTipoDFeCalculoSimples(ctx, 999, "2027-03-15"); err == nil {
		t.Fatal("tpDoc inexistente deveria falhar")
	}
	semTrat, err := cat.TipoDFeSemTratamentoCalculadora(ctx, 77, "2027-03-15")
	if err != nil || !semTrat {
		t.Fatalf("tpDoc 77 deveria estar sem tratamento: %v %v", semTrat, err)
	}

	tr, err := cat.BuscarTipoReceitaBrutaSimples(ctx, 4, "", "2027-03-15")
	if err != nil {
		t.Fatalf("tpRBSN 4: %v", err)
	}
	if !tr.PendenteSuspenso || tr.FatorReceita != "1" || tr.Descricao != "Receita bruta - exportação indireta" {
		t.Fatalf("tpRBSN 4 inesperado: %+v", tr)
	}
	trNfse, err := cat.BuscarTipoReceitaBrutaSimples(ctx, 4, "NFSE", "2027-03-15")
	if err != nil {
		t.Fatalf("tpRBSN 4 NFSE: %v", err)
	}
	if trNfse.PendenteSuspenso || trNfse.FatorReceita != "0" || trNfse.Vocabulario != "NFSE" {
		t.Fatalf("tpRBSN 4 NFSE inesperado: %+v", trNfse)
	}

	um := 1
	enq, err := cat.BuscarEnquadramentoRegimeSimples(ctx, "CRT", &um, nil, nil, nil, "2027-03-15")
	if err != nil {
		t.Fatalf("enquadramento CRT1: %v", err)
	}
	if enq.Regime.Codigo != "SN_PLENO" || !enq.Regime.CalculaTributos || !enq.Regime.GeraIBS {
		t.Fatalf("regime CRT1 inesperado: %+v", enq.Regime)
	}
	umReg := 1
	enq, err = cat.BuscarEnquadramentoRegimeSimples(ctx, "CRT", &um, &umReg, nil, nil, "2027-03-15")
	if err != nil {
		t.Fatalf("enquadramento SOMENTE_RECEITA: %v", err)
	}
	if enq.Regime.Codigo != "SOMENTE_RECEITA" || enq.Regime.CalculaTributos || enq.Regime.GeraIBS {
		t.Fatalf("regime SOMENTE_RECEITA inesperado: %+v", enq.Regime)
	}
	if _, err := cat.BuscarEnquadramentoRegimeSimples(ctx, "CRT", func() *int { v := 3; return &v }(), nil, nil, nil, "2027-03-15"); err == nil {
		t.Fatal("CRT=3 sem tpRegimeIBSCBS deveria estar fora do escopo")
	}

	fator, err := cat.BuscarFatorTransicaoCompraGovSimples(ctx, "2029-03-15")
	if err != nil || fator.Fator != "0.1" {
		t.Fatalf("fator 2029 inesperado: %+v err=%v", fator, err)
	}
	if _, err := cat.BuscarFatorTransicaoCompraGovSimples(ctx, "2026-03-15"); err == nil {
		t.Fatal("data sem transição deveria falhar")
	}
	situacoes, err := cat.ListarSituacoesISSParAliquotaSimples(ctx, "2027-03-15")
	if err != nil || len(situacoes) != 10 {
		t.Fatalf("situações ISS inesperadas: len=%d err=%v", len(situacoes), err)
	}

	atv, err := cat.ConsultarAtividadeSimplesNacional(ctx, "09", "2027-03-15")
	if err != nil || !atv.ISSNoSimples || atv.AnexoComFatorR != "III" || atv.AnexoSemFatorR != "V" {
		t.Fatalf("atividade 09 inesperada: %+v err=%v", atv, err)
	}
	vinculada, err := cat.AtividadeSimplesVinculadaAoTipoDFe(ctx, atv.ID, 91, "2027-03-15")
	if err != nil || !vinculada {
		t.Fatalf("atividade 09 deveria ser admissível na NFS-e: %v %v", vinculada, err)
	}
	vinculada, err = cat.AtividadeSimplesVinculadaAoTipoDFe(ctx, atv.ID, 55, "2027-03-15")
	if err != nil || vinculada {
		t.Fatalf("atividade 09 não deveria ser admissível na NF-e: %v %v", vinculada, err)
	}

	cl, err := cat.ConsultarClassificacaoTributariaSimples(ctx, "000001", "2027-03-15")
	if err != nil || cl.TpRBSN != 1 {
		t.Fatalf("classificação 000001 inesperada: %+v err=%v", cl, err)
	}
	vinculada, err = cat.ClassificacaoTributariaSimplesVinculadaAoTipoDFe(ctx, "000001", 55, "2027-03-15")
	if err != nil || !vinculada {
		t.Fatalf("classificação 000001 deveria vincular NF-e: %v %v", vinculada, err)
	}
	naoImpl, err := cat.ClassificacaoTributariaSimplesNaoImplementada(ctx, "000001", "2027-03-15")
	if err != nil || naoImpl {
		t.Fatalf("classificação 000001 não deveria estar sem implementação: %v %v", naoImpl, err)
	}
}

func TestVinculosAtividadesETiposDFe(t *testing.T) {
	ctx := context.Background()
	cat := abrirCatalogoSimplesTeste(t)

	total55, err := cat.ContarTiposDfePorTipo(ctx, 55)
	if err != nil || total55 == 0 {
		t.Fatalf("tpDoc 55 deveria existir: total=%d err=%v", total55, err)
	}
	total99, err := cat.ContarTiposDfePorTipo(ctx, 99)
	if err != nil || total99 != 0 {
		t.Fatalf("tpDoc 99 não deveria existir: total=%d err=%v", total99, err)
	}

	vinculos, err := cat.ListarVinculosTpDocVigentes(ctx, "2027-01-01")
	if err != nil || len(vinculos) == 0 {
		t.Fatalf("vínculos de atividades: len=%d err=%v", len(vinculos), err)
	}
	atv09, err := cat.ConsultarAtividadeSimplesNacional(ctx, "09", "2027-01-01")
	if err != nil {
		t.Fatalf("atividade 09: %v", err)
	}
	tipos09 := make([]int, 0)
	for _, vinculo := range vinculos {
		if vinculo.AtividadeID == atv09.ID {
			tipos09 = append(tipos09, vinculo.TpDoc)
		}
	}
	if len(tipos09) != 1 || tipos09[0] != 91 {
		t.Fatalf("vínculos da atividade 09 inesperados: %v", tipos09)
	}
}
