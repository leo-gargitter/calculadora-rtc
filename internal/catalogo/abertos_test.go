package catalogo

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

const dataAberta = "2026-06-15"

func TestNumeroAbertoEOrdenarStrings(t *testing.T) {
	dados, err := json.Marshal(NumeroAberto("12.30"))
	if err != nil || string(dados) != "12.30" {
		t.Fatalf("MarshalJSON(12.30) = %q, err=%v", dados, err)
	}
	dados, err = json.Marshal(NumeroAberto("  "))
	if err != nil || string(dados) != "null" {
		t.Fatalf("MarshalJSON(vazio) = %q, err=%v", dados, err)
	}
	entrada := []string{"c", "a", "b"}
	ordenada := OrdenarStrings(entrada)
	if !reflect.DeepEqual(ordenada, []string{"a", "b", "c"}) || entrada[0] != "c" {
		t.Fatalf("OrdenarStrings = %v, entrada=%v", ordenada, entrada)
	}
}

func TestListarClassificacoesAbertas(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	casos := []struct {
		nome   string
		filtro FiltroClassificacaoAberta
	}{
		{"padrao cbs ibs", FiltroClassificacaoAberta{}},
		{"por situacao", FiltroClassificacaoAberta{SituacaoID: 1}},
		{"por cst", FiltroClassificacaoAberta{CST: "000"}},
		{"por cst is", FiltroClassificacaoAberta{CST: "000", TributoSigla: "IS"}},
		{"somente is", FiltroClassificacaoAberta{TributoSigla: "IS"}},
		{"por codigo", FiltroClassificacaoAberta{Codigo: "000001"}},
		{"por atores", FiltroClassificacaoAberta{Fornecedor: 1, Adquirente: 1, SiglaDFe: "NF-e"}},
		{"por sigla dfe", FiltroClassificacaoAberta{SiglaDFe: "NFC-e"}},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			itens, err := cat.ListarClassificacoesAbertas(ctx, dataAberta, caso.filtro)
			if err != nil {
				t.Fatalf("ListarClassificacoesAbertas: %v", err)
			}
			if caso.nome == "por codigo" && (len(itens) != 1 || itens[0].Codigo != "000001") {
				t.Fatalf("filtro por código = %+v", itens)
			}
			for _, item := range itens {
				if item.Codigo == "" || item.Descricao == "" {
					t.Fatalf("classificação incompleta: %+v", item)
				}
			}
		})
	}
	if _, err := cat.ListarClassificacoesAbertas(ctx, "invalida", FiltroClassificacaoAberta{}); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("data inválida: %v", err)
	}
}

func TestConsultasAbertasNBSEClassificacao(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	vinculadas, err := cat.ListarClassificacoesVinculadasPorNBS(ctx, "122012000", dataAberta)
	if err != nil || len(vinculadas) == 0 {
		t.Fatalf("ListarClassificacoesVinculadasPorNBS: len=%d err=%v", len(vinculadas), err)
	}
	if _, err := cat.ListarClassificacoesVinculadasPorNBS(ctx, "abc", dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("NBS inválida: %v", err)
	}

	semVinculo, err := cat.ListarClassificacoesServicoSemVinculoNBS(ctx, dataAberta)
	if err != nil {
		t.Fatalf("ListarClassificacoesServicoSemVinculoNBS: %v", err)
	}
	_ = semVinculo

	aplicaveis, err := cat.ListarNBSAplicaveisClassificacao(ctx, 39, dataAberta)
	if err != nil || len(aplicaveis) == 0 {
		t.Fatalf("ListarNBSAplicaveisClassificacao: len=%d err=%v", len(aplicaveis), err)
	}
	if _, err := cat.ListarNBSAplicaveisClassificacao(ctx, 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("classificação inválida: %v", err)
	}

	aberta, err := cat.ConsultarClassificacaoAbertaPorCodigo(ctx, "000001", 2, dataAberta)
	if err != nil || aberta.Codigo != "000001" {
		t.Fatalf("ConsultarClassificacaoAbertaPorCodigo CBS: %+v err=%v", aberta, err)
	}
	// O caminho do Imposto Seletivo é exercitado mesmo quando o código não
	// pertence ao conjunto IS vigente.
	if _, err := cat.ConsultarClassificacaoAbertaPorCodigo(ctx, "000001", 1, dataAberta); err != nil && !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("ConsultarClassificacaoAbertaPorCodigo IS: %v", err)
	}
	if _, err := cat.ConsultarClassificacaoAbertaPorCodigo(ctx, " ", 2, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("código vazio: %v", err)
	}
	if _, err := cat.ConsultarClassificacaoAbertaPorCodigo(ctx, "999999", 2, dataAberta); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("código inexistente: %v", err)
	}

	idBasica, codigoBasico, nomenclatura, err := cat.ClassificacaoDTOBasica(ctx, "000001", dataAberta)
	if err != nil || idBasica == 0 || codigoBasico != "000001" || nomenclatura == "" {
		t.Fatalf("ClassificacaoDTOBasica: id=%d codigo=%q nomenclatura=%q err=%v", idBasica, codigoBasico, nomenclatura, err)
	}

	nbsOk, err := cat.NBSAplicavel(ctx, "122012000", 39, dataAberta)
	if err != nil || !nbsOk {
		t.Fatalf("NBSAplicavel existente = %v, err=%v", nbsOk, err)
	}
	if _, err := cat.NBSAplicavel(ctx, "abc", 39, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("NBSAplicavel nbs inválida: %v", err)
	}
	if _, err := cat.NBSAplicavel(ctx, "122012000", 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("NBSAplicavel classificação inválida: %v", err)
	}
}

func TestFundamentacoesESituacoesAbertas(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	fundamentacoes, err := cat.ListarFundamentacoesLegaisAbertas(ctx, dataAberta)
	if err != nil || len(fundamentacoes) == 0 {
		t.Fatalf("ListarFundamentacoesLegaisAbertas: len=%d err=%v", len(fundamentacoes), err)
	}
	for _, f := range fundamentacoes {
		if f.CodigoClassificacao == "" || f.ConjuntoTributo != "CBS e IBS" {
			t.Fatalf("fundamentação inesperada: %+v", f)
		}
	}

	for _, tributoID := range []int64{1, 2} {
		grupos, err := cat.ListarSituacoesComClassificacoes(ctx, dataAberta, tributoID, "")
		if err != nil {
			t.Fatalf("ListarSituacoesComClassificacoes(%d): %v", tributoID, err)
		}
		if tributoID == 2 && len(grupos) == 0 {
			t.Fatalf("ListarSituacoesComClassificacoes(%d) vazio", tributoID)
		}
		for _, g := range grupos {
			if g.Codigo == "" || len(g.ClassificacoesTributarias) == 0 {
				t.Fatalf("situação incompleta: %+v", g)
			}
		}
	}
	porDFe, err := cat.ListarSituacoesComClassificacoes(ctx, dataAberta, 2, "NF-e")
	if err != nil || len(porDFe) == 0 {
		t.Fatalf("ListarSituacoesComClassificacoes por DF-e: len=%d err=%v", len(porDFe), err)
	}
	if _, err := cat.ListarSituacoesComClassificacoes(ctx, dataAberta, 0, ""); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("tributo inválido: %v", err)
	}

	validade, err := cat.ConsultarValidadeDFeClassificacaoAberta(ctx, "NF-e", "000001", dataAberta)
	if err != nil {
		t.Fatalf("ConsultarValidadeDFeClassificacaoAberta: %v", err)
	}
	if !validade.ValidoParaSiglaDFeInformado || validade.SiglaDFeInformado != "NF-e" {
		t.Fatalf("validade inesperada: %+v", validade)
	}
	if _, err := cat.ConsultarValidadeDFeClassificacaoAberta(ctx, "NF-e", "999999", dataAberta); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("classificação inexistente: %v", err)
	}
}

func TestGruposEAtoresAbertos(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	gruposDFe, err := cat.ListarGruposDFeAbertos(ctx, dataAberta)
	if err != nil || len(gruposDFe) == 0 {
		t.Fatalf("ListarGruposDFeAbertos: len=%d err=%v", len(gruposDFe), err)
	}
	for _, g := range gruposDFe {
		if g.ID == "" || g.Titulo == "" || len(g.Tipos) == 0 {
			t.Fatalf("grupo DF-e incompleto: %+v", g)
		}
		for _, tipo := range g.Tipos {
			if tipo.Codigo == "" || tipo.Modelo == "" || tipo.Ordem == 0 {
				t.Fatalf("tipo DF-e incompleto: %+v", tipo)
			}
		}
	}

	for _, papel := range []string{"", "Fornecedor", "Adquirente", "fornecedor"} {
		grupos, err := cat.ListarGruposAtorAbertos(ctx, dataAberta, papel)
		if err != nil {
			t.Fatalf("ListarGruposAtorAbertos(%q): %v", papel, err)
		}
		_ = grupos
	}
	if _, err := cat.ListarGruposAtorAbertos(ctx, dataAberta, "Outro"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("papel inválido: %v", err)
	}

	redutores, err := cat.ListarRedutoresCompraGovernamentalAbertos(ctx)
	if err != nil || len(redutores) == 0 {
		t.Fatalf("ListarRedutoresCompraGovernamentalAbertos: len=%d err=%v", len(redutores), err)
	}
	transferencias, err := cat.ListarTransferenciasCBSAbertas(ctx)
	if err != nil || len(transferencias) == 0 {
		t.Fatalf("ListarTransferenciasCBSAbertas: len=%d err=%v", len(transferencias), err)
	}
}

func TestDescricaoNBSPrefixoAberta(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	descricao, err := cat.DescricaoNBSPrefixo(ctx, "101011100", 3, dataAberta)
	if err != nil || descricao == "" {
		t.Fatalf("DescricaoNBSPrefixo: %q err=%v", descricao, err)
	}
	if _, err := cat.DescricaoNBSPrefixo(ctx, "101011100", 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("limite zero: %v", err)
	}
	if _, err := cat.DescricaoNBSPrefixo(ctx, "101011100", 20, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("limite acima do código: %v", err)
	}
	if _, err := cat.DescricaoNBSPrefixo(ctx, "101011100", 3, "x"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("data inválida: %v", err)
	}
	if _, err := cat.DescricaoNBSPrefixo(ctx, "999999999", 9, dataAberta); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("NBS inexistente: %v", err)
	}
}

func TestIndicadoresOperacaoNfse(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	ind, err := cat.BuscarIndicadorOperacaoPorCodigo(ctx, "020101", dataAberta)
	if err != nil || ind.Codigo != "020101" || ind.Vigencia.Inicio == "" {
		t.Fatalf("BuscarIndicadorOperacaoPorCodigo: %+v err=%v", ind, err)
	}
	if _, err := cat.BuscarIndicadorOperacaoPorCodigo(ctx, " ", dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("código vazio: %v", err)
	}
	if _, err := cat.BuscarIndicadorOperacaoPorCodigo(ctx, "999999", dataAberta); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("código inexistente: %v", err)
	}

	todos, err := cat.ListarIndicadoresOperacaoNfse(ctx, dataAberta, "")
	if err != nil || len(todos) == 0 {
		t.Fatalf("ListarIndicadoresOperacaoNfse sem NBS: len=%d err=%v", len(todos), err)
	}
	porNBS, err := cat.ListarIndicadoresOperacaoNfse(ctx, dataAberta, "115021000")
	if err != nil || len(porNBS) == 0 {
		t.Fatalf("ListarIndicadoresOperacaoNfse por NBS: len=%d err=%v", len(porNBS), err)
	}
	if porNBS[0].PrestacaoServicoOnerosa == nil || porNBS[0].AdquirenteExterior == nil {
		t.Fatalf("flags NFS-e ausentes: %+v", porNBS[0])
	}

	valida, err := cat.ValidarCombinacaoIndicadorOperacao(ctx, "115021000", "000001", "100301", "", dataAberta)
	if err != nil || !valida {
		t.Fatalf("combinacao valida = %v, err=%v", valida, err)
	}
	invalida, err := cat.ValidarCombinacaoIndicadorOperacao(ctx, "115021000", "000002", "100301", "", dataAberta)
	if err != nil || invalida {
		t.Fatalf("combinacao invalida = %v, err=%v", invalida, err)
	}

	situacoes, err := cat.ListarSituacoesClassificacoesPorNBS(ctx, "115021000", dataAberta)
	if err != nil || len(situacoes) == 0 {
		t.Fatalf("ListarSituacoesClassificacoesPorNBS: len=%d err=%v", len(situacoes), err)
	}
	fallback, err := cat.ListarSituacoesClassificacoesPorNBS(ctx, "999999999", dataAberta)
	if err != nil || len(fallback) == 0 {
		t.Fatalf("ListarSituacoesClassificacoesPorNBS fallback: len=%d err=%v", len(fallback), err)
	}
	if _, err := cat.ListarSituacoesClassificacoesPorNBS(ctx, "115021000", "x"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("data inválida: %v", err)
	}
}

func TestVinculosEMunicipiosAbertos(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	ncm, err := cat.TemVinculoNCMClassificacao(ctx, 14, dataAberta)
	if err != nil || !ncm {
		t.Fatalf("TemVinculoNCMClassificacao = %v, err=%v", ncm, err)
	}
	nbs, err := cat.TemVinculoNBSClassificacao(ctx, 39, dataAberta)
	if err != nil || !nbs {
		t.Fatalf("TemVinculoNBSClassificacao = %v, err=%v", nbs, err)
	}
	existe, err := cat.ExisteVinculoNBSClassificacao(ctx, 39)
	if err != nil || !existe {
		t.Fatalf("ExisteVinculoNBSClassificacao = %v, err=%v", existe, err)
	}
	if _, err := cat.TemVinculoNCMClassificacao(ctx, 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("TemVinculoNCM id inválido: %v", err)
	}
	if _, err := cat.TemVinculoNBSClassificacao(ctx, 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("TemVinculoNBS id inválido: %v", err)
	}
	if _, err := cat.ExisteVinculoNBSClassificacao(ctx, 0); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("ExisteVinculoNBS id inválido: %v", err)
	}

	municipios, err := cat.ListarMunicipiosAbertos(ctx, "SP")
	if err != nil || len(municipios) == 0 {
		t.Fatalf("ListarMunicipiosAbertos: len=%d err=%v", len(municipios), err)
	}
	if _, err := cat.ListarMunicipiosAbertos(ctx, " "); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("UF vazia: %v", err)
	}
}
