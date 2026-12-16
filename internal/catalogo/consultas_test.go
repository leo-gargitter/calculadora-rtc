package catalogo

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestConsultasNCMENBS(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)
	data := "2026-06-15"

	ncm, err := cat.ConsultarNCM(ctx, "01012100", data)
	if err != nil {
		t.Fatalf("ConsultarNCM: %v", err)
	}
	if ncm.Codigo != "01012100" || !strings.Contains(ncm.Descricao, "Reprodutores") {
		t.Fatalf("NCM inesperado: %+v", ncm)
	}
	if ncm.Vigencia.Inicio != "2022-04-01" {
		t.Fatalf("vigência inesperada: %+v", ncm.Vigencia)
	}

	if existe, err := cat.ExisteNCM(ctx, "01012100", data); err != nil || !existe {
		t.Fatalf("ExisteNCM existente = %v, err=%v", existe, err)
	}
	if existe, err := cat.ExisteNCM(ctx, "99999999", data); err != nil || existe {
		t.Fatalf("ExisteNCM inexistente = %v, err=%v", existe, err)
	}
	if _, err := cat.ConsultarNCM(ctx, "99999999", data); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("NCM inexistente: erro = %v, esperado ErrNaoEncontrado", err)
	}

	ncms, err := cat.ListarNCM(ctx, data)
	if err != nil {
		t.Fatalf("ListarNCM: %v", err)
	}
	if len(ncms) < 1000 {
		t.Fatalf("esperava milhares de NCMs vigentes, obtive %d", len(ncms))
	}
	for i, item := range ncms {
		if len(item.Codigo) != 8 {
			t.Fatalf("NCM %q não tem 8 dígitos", item.Codigo)
		}
		if i > 0 && ncms[i-1].Codigo > item.Codigo {
			t.Fatalf("NCM fora de ordem: %q antes de %q", ncms[i-1].Codigo, item.Codigo)
		}
	}

	descricao, err := cat.DescricaoNCM(ctx, "01012100", 2, data)
	if err != nil {
		t.Fatalf("DescricaoNCM: %v", err)
	}
	if descricao == "" {
		t.Fatal("descrição do capítulo vazia")
	}

	nbs, err := cat.ConsultarNBS(ctx, "101011100", data)
	if err != nil {
		t.Fatalf("ConsultarNBS: %v", err)
	}
	if nbs.Codigo != "101011100" || !strings.Contains(nbs.Descricao, "construção") {
		t.Fatalf("NBS inesperada: %+v", nbs)
	}
	if existe, err := cat.ExisteNBS(ctx, "101011100", data); err != nil || !existe {
		t.Fatalf("ExisteNBS existente = %v, err=%v", existe, err)
	}
	if existe, err := cat.ExisteNBS(ctx, "999999999", data); err != nil || existe {
		t.Fatalf("ExisteNBS inexistente = %v, err=%v", existe, err)
	}
	if _, err := cat.ConsultarNBS(ctx, "999999999", data); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("NBS inexistente: erro = %v, esperado ErrNaoEncontrado", err)
	}

	nbss, err := cat.ListarNBS(ctx, data)
	if err != nil {
		t.Fatalf("ListarNBS: %v", err)
	}
	if len(nbss) == 0 {
		t.Fatal("esperava NBSs completas vigentes")
	}
	for i, item := range nbss {
		if len(item.Codigo) != 9 {
			t.Fatalf("NBS %q não tem 9 dígitos", item.Codigo)
		}
		if i > 0 && nbss[i-1].Codigo > item.Codigo {
			t.Fatalf("NBS fora de ordem: %q antes de %q", nbss[i-1].Codigo, item.Codigo)
		}
	}
}

func TestVigenciasComHorarioSaoNormalizadas(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	// Alguns registros oficiais guardam a vigência como data-hora
	// (ex.: 2026-02-01T00:00:00); o contrato do pacote é sempre AAAA-MM-DD e
	// o limite inicial deve ser inclusivo no próprio dia.
	casos := []struct {
		codigo, data, inicio, fim string
	}{
		{"29309051", "2026-02-01", "2026-02-01", "9999-12-31"},
		{"84515010", "2026-02-01", "2026-02-01", "9999-12-31"},
		{"85181020", "2026-10-01", "2026-10-01", "9999-12-31"},
	}
	for _, caso := range casos {
		ncm, err := cat.ConsultarNCM(ctx, caso.codigo, caso.data)
		if err != nil {
			t.Fatalf("ConsultarNCM(%s, %s): %v", caso.codigo, caso.data, err)
		}
		if ncm.Vigencia.Inicio != caso.inicio || ncm.Vigencia.Fim != caso.fim {
			t.Fatalf("NCM %s vigência inesperada em %s: %+v", caso.codigo, caso.data, ncm.Vigencia)
		}
		existe, err := cat.ExisteNCM(ctx, caso.codigo, caso.data)
		if err != nil || !existe {
			t.Fatalf("ExisteNCM(%s, %s) = %v, err=%v", caso.codigo, caso.data, existe, err)
		}
	}

	for _, data := range []string{"2026-02-01", "2026-10-01", "2027-01-15"} {
		ncms, err := cat.ListarNCM(ctx, data)
		if err != nil {
			t.Fatalf("ListarNCM(%s): %v", data, err)
		}
		for _, ncm := range ncms {
			for _, valor := range []string{ncm.Vigencia.Inicio, ncm.Vigencia.Fim} {
				if valor == "" {
					continue
				}
				if len(valor) != 10 || strings.ContainsAny(valor, "T ") {
					t.Fatalf("NCM %s com vigência fora de AAAA-MM-DD em %s: %q",
						ncm.Codigo, data, valor)
				}
			}
		}
	}

	ncms, err := cat.ListarNCM(ctx, "2026-02-01")
	if err != nil {
		t.Fatalf("ListarNCM: %v", err)
	}
	achou := false
	for _, ncm := range ncms {
		if ncm.Codigo == "29309051" {
			achou = true
			break
		}
	}
	if !achou {
		t.Fatal("NCM 29309051 deveria estar vigente em 2026-02-01")
	}
}

func TestAplicabilidadeNCMENBS(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)
	data := "2026-06-15"

	if ok, err := cat.NCMAplicavel(ctx, "100620", 14, data); err != nil || !ok {
		t.Fatalf("NCM 100620/cltr 14 deveria ser aplicável: ok=%v err=%v", ok, err)
	}
	if ok, err := cat.NCMAplicavel(ctx, "100620", 39, data); err != nil || ok {
		t.Fatalf("NCM 100620/cltr 39 não deveria ser aplicável: ok=%v err=%v", ok, err)
	}
	// 02074300 tem exceção vigente e os vínculos da classificação 14 também
	// possuem exceções vigentes, logo é rejeitado pela tabela-verdade oficial.
	if ok, err := cat.NCMAplicavel(ctx, "02074300", 14, data); err != nil || ok {
		t.Fatalf("NCM 02074300/cltr 14 não deveria ser aplicável: ok=%v err=%v", ok, err)
	}
	if ok, err := cat.NCMAplicavel(ctx, "02074100", 14, data); err != nil || !ok {
		t.Fatalf("NCM 02074100/cltr 14 deveria ser aplicável: ok=%v err=%v", ok, err)
	}

	if ok, err := cat.NBSAplicavel(ctx, "122011", 39, data); err != nil || !ok {
		t.Fatalf("NBS 122011/cltr 39 deveria ser aplicável: ok=%v err=%v", ok, err)
	}
	if ok, err := cat.NBSAplicavel(ctx, "122011", 14, data); err != nil || ok {
		t.Fatalf("NBS 122011/cltr 14 não deveria ser aplicável: ok=%v err=%v", ok, err)
	}

	classes, err := cat.ClassificacoesPorNCM(ctx, "100620", data)
	if err != nil {
		t.Fatalf("ClassificacoesPorNCM: %v", err)
	}
	encontrou := false
	for _, cl := range classes {
		if cl.ID == 14 && cl.Codigo == "200003" {
			encontrou = true
		}
	}
	if !encontrou {
		t.Fatalf("classificação 200003 não retornada para NCM 100620: %+v", classes)
	}

	classesNBS, err := cat.ClassificacoesPorNBS(ctx, "122011", data)
	if err != nil {
		t.Fatalf("ClassificacoesPorNBS: %v", err)
	}
	encontrou = false
	for _, cl := range classesNBS {
		if cl.ID == 39 && cl.Codigo == "200028" {
			encontrou = true
		}
	}
	if !encontrou {
		t.Fatalf("classificação 200028 não retornada para NBS 122011: %+v", classesNBS)
	}
}

func TestClassificacaoTributaria(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)
	data := "2026-06-15"

	cl, err := cat.ConsultarClassificacao(ctx, "000001", TributoCBS, data)
	if err != nil {
		t.Fatalf("ConsultarClassificacao: %v", err)
	}
	if cl.ID != 1 || cl.Codigo != "000001" {
		t.Fatalf("classificação inesperada: %+v", cl)
	}
	if cl.CST != "000" || cl.CSTDescricao != "Tributação integral" {
		t.Fatalf("CST inesperado: %+v", cl)
	}
	if cl.TratamentoID != 3 || cl.Tratamento != "Tributação integral" {
		t.Fatalf("tratamento inesperado: %+v", cl)
	}
	if cl.TipoAliquota != "Padrão" || cl.Nomenclatura != "NBS ou NCM" {
		t.Fatalf("tipo/nomenclatura inesperados: %+v", cl)
	}

	clIS, err := cat.ConsultarClassificacao(ctx, "000001", TributoIS, "2027-01-15")
	if err != nil {
		t.Fatalf("ConsultarClassificacao IS: %v", err)
	}
	if clIS.ID != 139 || clIS.CST != "000" || clIS.CSTDescricao != "Tributado com Imposto Seletivo" {
		t.Fatalf("classificação IS inesperada: %+v", clIS)
	}
	if !strings.Contains(clIS.TipoAliquota, "Combinadas") || !strings.Contains(clIS.Tratamento, "Imposto Seletivo") {
		t.Fatalf("tipo/tratamento IS inesperados: %+v", clIS)
	}

	if _, err := cat.ConsultarClassificacao(ctx, "999999", TributoCBS, data); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("código inexistente: erro = %v, esperado ErrNaoEncontrado", err)
	}
	if _, err := cat.ConsultarClassificacao(ctx, "000001", TributoIS, data); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("IS em 2026: erro = %v, esperado ErrNaoEncontrado", err)
	}

	todas, err := cat.ListarClassificacoes(ctx, data)
	if err != nil {
		t.Fatalf("ListarClassificacoes: %v", err)
	}
	if len(todas) != 170 {
		t.Fatalf("classificações vigentes em %s = %d, esperado 170", data, len(todas))
	}

	cbs, err := cat.ListarClassificacoesPorTributo(ctx, TributoCBS, data)
	if err != nil {
		t.Fatalf("ListarClassificacoesPorTributo CBS: %v", err)
	}
	if len(cbs) == 0 {
		t.Fatal("esperava classificações de CBS/IBS vigentes")
	}

	is2027, err := cat.ListarClassificacoesPorTributo(ctx, TributoIS, "2027-01-15")
	if err != nil {
		t.Fatalf("ListarClassificacoesPorTributo IS: %v", err)
	}
	if len(is2027) != 29 {
		t.Fatalf("classificações de IS em 2027 = %d, esperado 29", len(is2027))
	}
	achouIS := false
	for _, cl := range is2027 {
		if cl.ID == 139 && cl.Codigo == "000001" {
			achouIS = true
		}
	}
	if !achouIS {
		t.Fatal("classificação 000001 de IS não encontrada em 2027")
	}
}

func TestReducoesClassificacao(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	reducoes, err := cat.ReducoesClassificacao(ctx, 7, "2026-06-15")
	if err != nil {
		t.Fatalf("ReducoesClassificacao: %v", err)
	}
	if len(reducoes) != 3 {
		t.Fatalf("reduções = %d, esperado 3: %+v", len(reducoes), reducoes)
	}
	if reducoes[0].TributoID != TributoCBS || reducoes[0].TributoSigla != "CBS" || reducoes[0].Valor != "60.0" {
		t.Fatalf("primeira redução inesperada: %+v", reducoes[0])
	}

	vazio, err := cat.ReducoesClassificacao(ctx, 999999, "2026-06-15")
	if err != nil {
		t.Fatalf("ReducoesClassificacao sem registros: %v", err)
	}
	if len(vazio) != 0 {
		t.Fatalf("esperava lista vazia, obtive %+v", vazio)
	}
}

func TestAliquotas(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)
	data := "2026-06-15"

	ref, err := cat.ConsultarAliquotaReferencia(ctx, TributoCBS, data)
	if err != nil {
		t.Fatalf("ConsultarAliquotaReferencia: %v", err)
	}
	if ref.TributoID != TributoCBS || ref.TributoSigla != "CBS" || ref.Valor != "0.9" {
		t.Fatalf("alíquota de referência inesperada: %+v", ref)
	}
	if ref.Vigencia.Inicio != "2026-01-01" || ref.Vigencia.Fim != "2026-12-31" {
		t.Fatalf("vigência inesperada: %+v", ref.Vigencia)
	}
	if _, err := cat.ConsultarAliquotaReferencia(ctx, TributoCBS, "2027-06-15"); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("fora de vigência: erro = %v, esperado ErrNaoEncontrado", err)
	}

	refs, err := cat.ListarAliquotasReferencia(ctx, data)
	if err != nil {
		t.Fatalf("ListarAliquotasReferencia: %v", err)
	}
	if len(refs) != 3 {
		t.Fatalf("alíquotas de referência = %d, esperado 3", len(refs))
	}
	if refs[0].TributoSigla != "CBS" || refs[0].Valor != "0.9" {
		t.Fatalf("primeira alíquota inesperada: %+v", refs[0])
	}

	padrao, err := cat.ConsultarAliquotaPadrao(ctx, TributoCBS, 0, 0, data)
	if err != nil {
		t.Fatalf("ConsultarAliquotaPadrao: %v", err)
	}
	if padrao.ValorReferencia != "0.9" || padrao.ValorProprio != nil || padrao.FormaAplicacao != "" {
		t.Fatalf("alíquota padrão inesperada: %+v", padrao)
	}
	if _, err := cat.ConsultarAliquotaPadrao(ctx, TributoCBS, 0, 0, "2027-06-15"); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("alíquota padrão fora de vigência: erro = %v", err)
	}

	adValorem, err := cat.ConsultarAliquotaAdValoremProduto(ctx, "87032100", TributoIS, "2027-06-15")
	if err != nil {
		t.Fatalf("ConsultarAliquotaAdValoremProduto: %v", err)
	}
	if adValorem.ID != 1 || adValorem.Valor != nil || adValorem.TributoID != TributoIS {
		t.Fatalf("ad valorem produto inesperado: %+v", adValorem)
	}
	if _, err := cat.ConsultarAliquotaAdValoremProduto(ctx, "87032100", TributoIS, data); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("ad valorem produto fora de vigência: erro = %v", err)
	}

	porClasse, err := cat.ConsultarAliquotaAdValoremPorClassificacao(ctx, TributoCBS, 5, data)
	if err != nil {
		t.Fatalf("ConsultarAliquotaAdValoremPorClassificacao: %v", err)
	}
	if porClasse.ID != 39 || porClasse.Valor == nil || *porClasse.Valor != "0.9" {
		t.Fatalf("ad valorem por classificação inesperado: %+v", porClasse)
	}

	adRem, err := cat.ConsultarAliquotaAdRemProduto(ctx, "24021000", TributoIS, "2027-06-15")
	if err != nil {
		t.Fatalf("ConsultarAliquotaAdRemProduto: %v", err)
	}
	if adRem.ID != 1 || adRem.UnidadeSigla != "VN" || adRem.Valor != nil {
		t.Fatalf("ad rem produto inesperado: %+v", adRem)
	}
	if _, err := cat.ConsultarAliquotaAdRemProduto(ctx, "24021000", TributoIS, data); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("ad rem produto fora de vigência: erro = %v", err)
	}

	if _, err := cat.ConsultarAliquotaAdValoremServico(ctx, "101011100", TributoIS, 0, data); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("ad valorem serviço sem registro: erro = %v", err)
	}
}

func TestConsultasConcorrentes(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	const (
		goroutines = 8
		iteracoes  = 12
	)
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iteracoes; i++ {
				if _, err := cat.ConsultarClassificacao(ctx, "000001", TributoCBS, "2026-06-15"); err != nil {
					errs <- err
					return
				}
				if _, err := cat.ConsultarAliquotaReferencia(ctx, TributoCBS, "2026-06-15"); err != nil {
					errs <- err
					return
				}
				if _, err := cat.ListarUFs(ctx); err != nil {
					errs <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("consulta concorrente falhou: %v", err)
	}
}
