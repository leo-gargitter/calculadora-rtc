package catalogo

import (
	"context"
	"errors"
	"testing"
)

func TestConsultasRegularClassificacaoETratamento(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	cl, err := cat.ConsultarClassificacaoRegular(ctx, "000001", TributoCBS, dataAberta)
	if err != nil {
		t.Fatalf("ConsultarClassificacaoRegular: %v", err)
	}
	if cl.Codigo != "000001" || cl.ID == 0 {
		t.Fatalf("classificação regular inesperada: %+v", cl)
	}
	if _, err := cat.ConsultarClassificacaoRegular(ctx, "000001", 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("tributo inválido: %v", err)
	}
	if _, err := cat.ConsultarClassificacaoRegular(ctx, "999999", TributoCBS, dataAberta); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("classificação inexistente: %v", err)
	}

	tc, err := cat.ConsultarTratamentoClassificacao(ctx, cl.ID, dataAberta)
	if err != nil || tc.ID == 0 || tc.TratamentoID == 0 {
		t.Fatalf("ConsultarTratamentoClassificacao: %+v err=%v", tc, err)
	}
	if _, err := cat.ConsultarTratamentoClassificacao(ctx, 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("classificação id zero: %v", err)
	}
	if _, err := cat.ConsultarTratamentoClassificacao(ctx, 999999, dataAberta); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("tratamento da classificação inexistente: %v", err)
	}

	tt, err := cat.ConsultarTratamentoTributario(ctx, tc.TratamentoID)
	if err != nil || tt.ID != tc.TratamentoID || tt.Descricao == "" {
		t.Fatalf("ConsultarTratamentoTributario: %+v err=%v", tt, err)
	}
	if _, err := cat.ConsultarTratamentoTributario(ctx, 0); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("tratamento id zero: %v", err)
	}
	if _, err := cat.ConsultarTratamentoTributario(ctx, 999999); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("tratamento inexistente: %v", err)
	}

	fund, err := cat.ConsultarFundamentacaoClassificacao(ctx, cl.ID, dataAberta)
	if err != nil || (fund.TextoCurto == "" && fund.MemoriaCalculo == "") {
		t.Fatalf("ConsultarFundamentacaoClassificacao: %+v err=%v", fund, err)
	}
	if _, err := cat.ConsultarFundamentacaoClassificacao(ctx, 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("fundamentação id zero: %v", err)
	}
	if _, err := cat.ConsultarFundamentacaoClassificacao(ctx, 999999, dataAberta); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("fundamentação inexistente: %v", err)
	}
}

func TestConsultasRegularMunicipioETipoDFe(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	municipio, err := cat.ConsultarMunicipioRegular(ctx, 3550308)
	if err != nil || municipio.Nome != "São Paulo" || municipio.UFSigla != "SP" {
		t.Fatalf("ConsultarMunicipioRegular: %+v err=%v", municipio, err)
	}
	if _, err := cat.ConsultarMunicipioRegular(ctx, 0); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("município id zero: %v", err)
	}
	if _, err := cat.ConsultarMunicipioRegular(ctx, 1234567); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("município inexistente: %v", err)
	}

	tipo, err := cat.ConsultarTipoDFePorTipo(ctx, 55, dataAberta)
	if err != nil || tipo.Tipo != 55 || tipo.Sigla == "" {
		t.Fatalf("ConsultarTipoDFePorTipo: %+v err=%v", tipo, err)
	}
	if _, err := cat.ConsultarTipoDFePorTipo(ctx, 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("tipo zero: %v", err)
	}
	if _, err := cat.ConsultarTipoDFePorTipo(ctx, 999, dataAberta); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("tipo inexistente: %v", err)
	}

	vinculada, err := cat.TipoDFeClassificacaoVinculada(ctx, 1, tipo.ID, dataAberta)
	if err != nil || !vinculada {
		t.Fatalf("TipoDFeClassificacaoVinculada = %v, err=%v", vinculada, err)
	}
	if _, err := cat.TipoDFeClassificacaoVinculada(ctx, 0, tipo.ID, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("vínculo com classificação zero: %v", err)
	}
}

func TestConsultasRegularAnexosECst(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	temNCM, err := cat.TemAnexoNCM(ctx, 14, dataAberta)
	if err != nil || !temNCM {
		t.Fatalf("TemAnexoNCM = %v, err=%v", temNCM, err)
	}
	temNBS, err := cat.TemAnexoNBS(ctx, 39, dataAberta)
	if err != nil || !temNBS {
		t.Fatalf("TemAnexoNBS = %v, err=%v", temNBS, err)
	}
	if _, err := cat.TemAnexoNCM(ctx, 14, "x"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("TemAnexoNCM data inválida: %v", err)
	}
	if _, err := cat.TemAnexoNBS(ctx, 39, "x"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("TemAnexoNBS data inválida: %v", err)
	}

	possui, err := cat.PossuiCst(ctx, "000", TributoCBS, dataAberta)
	if err != nil || !possui {
		t.Fatalf("PossuiCst = %v, err=%v", possui, err)
	}
	if _, err := cat.PossuiCst(ctx, "abc", TributoCBS, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("CST inválido: %v", err)
	}
	if _, err := cat.PossuiCst(ctx, "000", 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("tributo inválido no CST: %v", err)
	}
}

func TestConsultasRegularValoresEVigencia(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	redutor, err := cat.RedutorCompraGovernamental(ctx, dataAberta)
	if err != nil || redutor == "" {
		t.Fatalf("RedutorCompraGovernamental = %q, err=%v", redutor, err)
	}
	if _, err := cat.RedutorCompraGovernamental(ctx, "x"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("redutor com data inválida: %v", err)
	}

	percentual, err := cat.PercentualTransferenciaCBS(ctx, "2029-06-15")
	if err != nil || percentual == nil || *percentual == "" {
		t.Fatalf("PercentualTransferenciaCBS 2029 = %v, err=%v", percentual, err)
	}
	semPercentual, err := cat.PercentualTransferenciaCBS(ctx, "2025-06-15")
	if err != nil || semPercentual != nil {
		t.Fatalf("PercentualTransferenciaCBS 2025 = %v, err=%v", semPercentual, err)
	}
	if _, err := cat.PercentualTransferenciaCBS(ctx, "x"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("transferência com data inválida: %v", err)
	}

	produto, err := cat.ExisteAliquotaAdValoremProduto(ctx, "87032100", TributoIS, "2027-03-15")
	if err != nil || !produto {
		t.Fatalf("ExisteAliquotaAdValoremProduto = %v, err=%v", produto, err)
	}
	ausente, err := cat.ExisteAliquotaAdValoremProduto(ctx, "99999999", TributoIS, "2027-03-15")
	if err != nil || ausente {
		t.Fatalf("ExisteAliquotaAdValoremProduto ausente = %v, err=%v", ausente, err)
	}
	if _, err := cat.ExisteAliquotaAdValoremProduto(ctx, "87032100", 0, "2027-03-15"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("produto com tributo inválido: %v", err)
	}

	servico, err := cat.ExisteAliquotaAdValoremServico(ctx, "101011100", TributoCBS, "2027-03-15")
	if err != nil || servico {
		t.Fatalf("ExisteAliquotaAdValoremServico = %v, err=%v", servico, err)
	}
	if _, err := cat.ExisteAliquotaAdValoremServico(ctx, "abc", TributoCBS, "2027-03-15"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("serviço com NBS inválida: %v", err)
	}
}

func TestConsultasAliquotasAdValoremEspecificas(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	aav, err := cat.ConsultarAliquotaAdValoremPorClassificacao(ctx, TributoCBS, 5, dataAberta)
	if err != nil || aav.ID == 0 {
		t.Fatalf("ConsultarAliquotaAdValoremPorClassificacao: %+v err=%v", aav, err)
	}
	if _, err := cat.ConsultarAliquotaAdValoremPorClassificacao(ctx, TributoCBS, 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("classificação zero: %v", err)
	}
	if _, err := cat.ConsultarAliquotaAdValoremPorClassificacao(ctx, 0, 5, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("tributo zero: %v", err)
	}
	if _, err := cat.ConsultarAliquotaAdValoremPorClassificacao(ctx, TributoCBS, 999999, dataAberta); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("classificação sem alíquota: %v", err)
	}

	if _, err := cat.ConsultarAliquotaAdValoremServico(ctx, "101011100", TributoCBS, 0, "2027-03-15"); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("alíquota ad valorem de serviço ausente: %v", err)
	}
	if _, err := cat.ConsultarAliquotaAdValoremServico(ctx, "101011100", TributoCBS, -1, "2027-03-15"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("classificação negativa: %v", err)
	}
	if _, err := cat.ConsultarAliquotaAdValoremServico(ctx, "abc", TributoCBS, 0, "2027-03-15"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("NBS inválida: %v", err)
	}
	if _, err := cat.ConsultarAliquotaAdValoremServico(ctx, "101011100", 0, 0, "2027-03-15"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("tributo inválido: %v", err)
	}

	if _, err := cat.ConsultarAliquotaAdRemServico(ctx, "101011100", TributoCBS, "2027-03-15"); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("alíquota ad rem de serviço ausente: %v", err)
	}
	if _, err := cat.ConsultarAliquotaAdRemServico(ctx, "abc", TributoCBS, "2027-03-15"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("ad rem NBS inválida: %v", err)
	}
	if _, err := cat.ConsultarAliquotaAdRemServico(ctx, "101011100", 0, "2027-03-15"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("ad rem tributo inválido: %v", err)
	}
	if _, err := cat.ConsultarAliquotaAdRemServico(ctx, "101011100", TributoCBS, "x"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("ad rem data inválida: %v", err)
	}
}

func TestListarClassificacoesGeralEPorTributo(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	todas, err := cat.ListarClassificacoes(ctx, dataAberta)
	if err != nil || len(todas) == 0 {
		t.Fatalf("ListarClassificacoes: len=%d err=%v", len(todas), err)
	}
	if _, err := cat.ListarClassificacoes(ctx, "x"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("ListarClassificacoes data inválida: %v", err)
	}

	porTributo, err := cat.ListarClassificacoesPorTributo(ctx, TributoCBS, dataAberta)
	if err != nil || len(porTributo) == 0 {
		t.Fatalf("ListarClassificacoesPorTributo: len=%d err=%v", len(porTributo), err)
	}
	if _, err := cat.ListarClassificacoesPorTributo(ctx, 0, dataAberta); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("tributo inválido: %v", err)
	}
	if _, err := cat.ListarClassificacoesPorTributo(ctx, TributoCBS, "x"); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("data inválida: %v", err)
	}
}

func TestAbrirCachePadrao(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	cat, err := Abrir(context.Background())
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	defer func() {
		if err := cat.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
	}()
	if cat.Versao() != VersaoEsperada {
		t.Fatalf("versão = %q, esperada %q", cat.Versao(), VersaoEsperada)
	}
}
