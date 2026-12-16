package catalogo

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

func numeroAbertoPtr(v sql.NullString) *NumeroAberto {
	if !v.Valid || strings.TrimSpace(v.String) == "" {
		return nil
	}
	n := NumeroAberto(strings.TrimSpace(v.String))
	return &n
}

func (c *Catalogo) escanearClassificacoesBasicas(ctx context.Context, query string, args ...any) ([]ClassificacaoAberta, error) {
	rows, err := c.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, erroConsulta("listar classificações abertas", err)
	}
	defer rows.Close()
	out := make([]ClassificacaoAberta, 0)
	for rows.Next() {
		var a ClassificacaoAberta
		var incompat, exige, gred int
		var dataAtualiz sql.NullString
		if err := rows.Scan(&a.ID, &a.Codigo, &a.Descricao, &a.TipoAliquota,
			&a.Nomenclatura, &a.DescricaoTratamentoTributario,
			&incompat, &exige, &gred, &dataAtualiz); err != nil {
			return nil, erroConsulta("ler classificação aberta", err)
		}
		a.IncompativelComSuspensao = incompat != 0
		a.ExigeGrupoDesoneracao = exige != 0
		a.PossuiPercentualReducao = gred != 0
		a.DataAtualizacao = dataAtualizPtr(dataAtualiz)
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer classificações abertas", err)
	}
	return out, nil
}

func (c *Catalogo) escanearClassificacoesCompletas(ctx context.Context, data string, query string, incluirTPRBSN bool, args ...any) ([]ClassificacaoAberta, error) {
	rows, err := c.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, erroConsulta("listar classificações abertas", err)
	}
	defer rows.Close()
	tiposPorCltr, err := c.tiposDFePorClassificacao(ctx, data)
	if err != nil {
		return nil, err
	}
	out := make([]ClassificacaoAberta, 0)
	for rows.Next() {
		var a ClassificacaoAberta
		var incompat, exige, gred, apCBS, apIBS, cpForn, cpAdq, tprbsn int
		var credito, percCBS, percUF, percMun, dataAtualiz sql.NullString
		if err := rows.Scan(&a.ID, &a.Codigo, &a.Descricao, &a.TipoAliquota,
			&a.Nomenclatura, &a.DescricaoTratamentoTributario,
			&incompat, &exige, &gred, &apCBS, &apIBS, &cpForn, &cpAdq,
			&credito, &percCBS, &percUF, &percMun, &dataAtualiz, &tprbsn); err != nil {
			return nil, erroConsulta("ler classificação aberta", err)
		}
		a.IncompativelComSuspensao = incompat != 0
		a.ExigeGrupoDesoneracao = exige != 0
		a.PossuiPercentualReducao = gred != 0
		a.IndicaApropriacaoCreditoAdqCBS = apCBS != 0
		a.IndicaApropriacaoCreditoAdqIBS = apIBS != 0
		a.IndicaCreditoPresumidoFornecedor = cpForn != 0
		a.IndicaCreditoPresumidoAdquirente = cpAdq != 0
		a.CreditoOperacaoAntecedente = textoPtr(credito)
		a.PercentualReducaoCBS = numeroAbertoPtr(percCBS)
		a.PercentualReducaoIBSUF = numeroAbertoPtr(percUF)
		a.PercentualReducaoIBSMun = numeroAbertoPtr(percMun)
		a.DataAtualizacao = dataAtualizPtr(dataAtualiz)
		if incluirTPRBSN && tprbsn != 0 {
			v := tprbsn
			a.TipoReceitaBrutaSimplesNacional = &v
		}
		a.TiposDFeClassificacao = tiposPorCltr[a.ID]
		if a.TiposDFeClassificacao == nil {
			a.TiposDFeClassificacao = []TipoDFeClassificacaoAberta{}
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer classificações abertas", err)
	}
	return out, nil
}

func (c *Catalogo) listarClassificacoesPorSituacaoAberta(ctx context.Context, situacaoID int64, data string) ([]ClassificacaoAberta, error) {
	query := `
		SELECT ct.CLTR_ID, ct.CLTR_CD, ct.CLTR_DESCRICAO, ct.CLTR_TIPO_ALIQUOTA,
		       COALESCE(ct.CLTR_NOMENCLATURA, ''), tt.TRTR_DESCRICAO,
		       COALESCE(tt.TRTR_IN_INCOMPATIVEL_COM_SUSPENSAO, 0),
		       COALESCE(tt.TRTR_IN_EXIGE_GRUPO_DESONERACAO, 0),
		       COALESCE(st.SITR_IND_GRED, 0), ct.CLTR_DATA_ATUALIZACAO
		FROM TRATAMENTO_CLASSIFICACAO tc
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON tc.TRCL_CLTR_ID = ct.CLTR_ID
		JOIN SITUACAO_TRIBUTARIA st ON st.SITR_ID = ct.CLTR_SITR_ID
		JOIN TRATAMENTO_TRIBUTARIO tt ON tt.TRTR_ID = tc.TRCL_TRTR_ID
		WHERE ct.CLTR_SITR_ID = ?
		  AND ? BETWEEN substr(tc.TRCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tc.TRCL_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		  AND ? BETWEEN substr(tt.TRTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tt.TRTR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		  AND ? BETWEEN substr(st.SITR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		ORDER BY ct.CLTR_CD`
	itens, err := c.escanearClassificacoesBasicas(ctx, query, situacaoID, data, data, data, data)
	if err != nil {
		return nil, err
	}
	tipos, err := c.tiposDFePorClassificacao(ctx, data)
	if err != nil {
		return nil, err
	}
	for i := range itens {
		itens[i].TiposDFeClassificacao = tipos[itens[i].ID]
		if itens[i].TiposDFeClassificacao == nil {
			itens[i].TiposDFeClassificacao = []TipoDFeClassificacaoAberta{}
		}
	}
	return itens, nil
}

func (c *Catalogo) listarClassificacoesPorCSTAberta(ctx context.Context, data, cst string, siglas []string) ([]ClassificacaoAberta, error) {
	if len(siglas) == 0 {
		siglas = []string{"CBS", "IBSUF", "IBSMun"}
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(siglas)), ",")
	query := `
		SELECT ct.CLTR_ID, ct.CLTR_CD, ct.CLTR_DESCRICAO, ct.CLTR_TIPO_ALIQUOTA,
		       COALESCE(ct.CLTR_NOMENCLATURA, ''), tt.TRTR_DESCRICAO,
		       COALESCE(tt.TRTR_IN_INCOMPATIVEL_COM_SUSPENSAO, 0),
		       COALESCE(tt.TRTR_IN_EXIGE_GRUPO_DESONERACAO, 0),
		       COALESCE(st.SITR_IND_GRED, 0), ct.CLTR_DATA_ATUALIZACAO
		FROM TRATAMENTO_CLASSIFICACAO tc
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON tc.TRCL_CLTR_ID = ct.CLTR_ID
		JOIN SITUACAO_TRIBUTARIA st ON st.SITR_ID = ct.CLTR_SITR_ID
		JOIN TRATAMENTO_TRIBUTARIO tt ON tt.TRTR_ID = tc.TRCL_TRTR_ID
		WHERE st.SITR_CD = ?
		  AND EXISTS (
		      SELECT 1 FROM TRIBUTO_SITUACAO_TRIBUTARIA tst2
		      JOIN TRIBUTO tb2 ON tst2.TRST_TBTO_ID = tb2.TBTO_ID
		      WHERE tst2.TRST_SITR_ID = st.SITR_ID
		        AND tb2.TBTO_SIGLA IN (` + placeholders + `)
		        AND ? BETWEEN substr(tst2.TRST_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tst2.TRST_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		        AND ? BETWEEN substr(tb2.TBTO_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tb2.TBTO_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		  )
		  AND ? BETWEEN substr(tc.TRCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tc.TRCL_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		  AND ? BETWEEN substr(tt.TRTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tt.TRTR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		  AND ? BETWEEN substr(st.SITR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		ORDER BY ct.CLTR_CD`
	args := []any{cst}
	for _, s := range siglas {
		args = append(args, s)
	}
	args = append(args, data, data, data, data, data, data)
	itens, err := c.escanearClassificacoesBasicas(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	tipos, err := c.tiposDFePorClassificacao(ctx, data)
	if err != nil {
		return nil, err
	}
	for i := range itens {
		itens[i].TiposDFeClassificacao = tipos[itens[i].ID]
		if itens[i].TiposDFeClassificacao == nil {
			itens[i].TiposDFeClassificacao = []TipoDFeClassificacaoAberta{}
		}
	}
	return itens, nil
}

const consultaClassificacoesISAbertas = `
	SELECT ct.CLTR_ID, ct.CLTR_CD, ct.CLTR_DESCRICAO, ct.CLTR_TIPO_ALIQUOTA,
	       COALESCE(ct.CLTR_NOMENCLATURA, ''), tt.TRTR_DESCRICAO,
	       COALESCE(tt.TRTR_IN_INCOMPATIVEL_COM_SUSPENSAO, 0),
	       COALESCE(tt.TRTR_IN_EXIGE_GRUPO_DESONERACAO, 0),
	       COALESCE(st.SITR_IND_GRED, 0), ct.CLTR_DATA_ATUALIZACAO
	FROM TRATAMENTO_CLASSIFICACAO tc
	JOIN CLASSIFICACAO_TRIBUTARIA ct ON tc.TRCL_CLTR_ID = ct.CLTR_ID
	JOIN SITUACAO_TRIBUTARIA st ON st.SITR_ID = ct.CLTR_SITR_ID
	JOIN TRATAMENTO_TRIBUTARIO tt ON tt.TRTR_ID = tc.TRCL_TRTR_ID
	JOIN TRIBUTO_SITUACAO_TRIBUTARIA tst ON tst.TRST_SITR_ID = ct.CLTR_SITR_ID
	WHERE ? BETWEEN substr(tc.TRCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tc.TRCL_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	  AND ? BETWEEN substr(tt.TRTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tt.TRTR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	  AND ? BETWEEN substr(tst.TRST_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tst.TRST_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	  AND ? BETWEEN substr(st.SITR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	  AND tst.TRST_TBTO_ID = 1`

func (c *Catalogo) listarClassificacoesISAbertas(ctx context.Context, data string) ([]ClassificacaoAberta, error) {
	query := consultaClassificacoesISAbertas + ` ORDER BY ct.CLTR_CD`
	itens, err := c.escanearClassificacoesBasicas(ctx, query, data, data, data, data, data)
	if err != nil {
		return nil, err
	}
	tipos, err := c.tiposDFePorClassificacao(ctx, data)
	if err != nil {
		return nil, err
	}
	for i := range itens {
		itens[i].TiposDFeClassificacao = tipos[itens[i].ID]
		if itens[i].TiposDFeClassificacao == nil {
			itens[i].TiposDFeClassificacao = []TipoDFeClassificacaoAberta{}
		}
	}
	return itens, nil
}

func (c *Catalogo) listarClassificacoesISAbertasPorCodigo(ctx context.Context, data, codigo string) ([]ClassificacaoAberta, error) {
	query := consultaClassificacoesISAbertas + ` AND ct.CLTR_CD = ? ORDER BY ct.CLTR_CD LIMIT 1`
	itens, err := c.escanearClassificacoesBasicas(ctx, query, data, data, data, data, data, strings.TrimSpace(codigo))
	if err != nil {
		return nil, err
	}
	tipos, err := c.tiposDFePorClassificacao(ctx, data)
	if err != nil {
		return nil, err
	}
	for i := range itens {
		itens[i].TiposDFeClassificacao = tipos[itens[i].ID]
		if itens[i].TiposDFeClassificacao == nil {
			itens[i].TiposDFeClassificacao = []TipoDFeClassificacaoAberta{}
		}
	}
	return itens, nil
}

const consultaClassificacoesCbsIbsAbertas = `
	SELECT ct.CLTR_ID, ct.CLTR_CD, ct.CLTR_DESCRICAO, ct.CLTR_TIPO_ALIQUOTA,
	       COALESCE(ct.CLTR_NOMENCLATURA, ''), tt.TRTR_DESCRICAO,
	       COALESCE(tt.TRTR_IN_INCOMPATIVEL_COM_SUSPENSAO, 0),
	       COALESCE(tt.TRTR_IN_EXIGE_GRUPO_DESONERACAO, 0),
	       COALESCE(st.SITR_IND_GRED, 0),
	       COALESCE(ct.CLTR_IN_APROPRIACAO_CREDITOS_ADQUIRENTES_CBS, 0),
	       COALESCE(ct.CLTR_IN_APROPRIACAO_CREDITOS_ADQUIRENTES_IBS, 0),
	       COALESCE(ct.CLTR_IN_CREDITO_PRESUMIDO_FORNECEDOR, 0),
	       COALESCE(ct.CLTR_IN_CREDITO_PRESUMIDO_ADQUIRENTE, 0),
	       ct.CLTR_CREDITO_OPERACAO_ANTECEDENTE,
	       CAST(pr_cbs.PERE_VALOR AS TEXT),
	       CAST(pr_ibsuf.PERE_VALOR AS TEXT),
	       CAST(pr_ibsmun.PERE_VALOR AS TEXT),
	       ct.CLTR_DATA_ATUALIZACAO, COALESCE(ct.CLTR_TPRBSN, 0)
	FROM TRATAMENTO_CLASSIFICACAO tc
	JOIN CLASSIFICACAO_TRIBUTARIA ct ON tc.TRCL_CLTR_ID = ct.CLTR_ID
	JOIN SITUACAO_TRIBUTARIA st ON st.SITR_ID = ct.CLTR_SITR_ID
	JOIN TRATAMENTO_TRIBUTARIO tt ON tt.TRTR_ID = tc.TRCL_TRTR_ID
	JOIN TRIBUTO_SITUACAO_TRIBUTARIA tst ON tst.TRST_SITR_ID = ct.CLTR_SITR_ID
	LEFT JOIN PERCENTUAL_REDUCAO pr_cbs ON pr_cbs.PERE_CLTR_ID = ct.CLTR_ID
	  AND pr_cbs.PERE_TBTO_ID = 2
	  AND ? BETWEEN substr(pr_cbs.PERE_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(pr_cbs.PERE_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	LEFT JOIN PERCENTUAL_REDUCAO pr_ibsuf ON pr_ibsuf.PERE_CLTR_ID = ct.CLTR_ID
	  AND pr_ibsuf.PERE_TBTO_ID = 3
	  AND ? BETWEEN substr(pr_ibsuf.PERE_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(pr_ibsuf.PERE_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	LEFT JOIN PERCENTUAL_REDUCAO pr_ibsmun ON pr_ibsmun.PERE_CLTR_ID = ct.CLTR_ID
	  AND pr_ibsmun.PERE_TBTO_ID = 4
	  AND ? BETWEEN substr(pr_ibsmun.PERE_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(pr_ibsmun.PERE_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	WHERE ? BETWEEN substr(tc.TRCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tc.TRCL_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	  AND ? BETWEEN substr(tt.TRTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tt.TRTR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	  AND ? BETWEEN substr(tst.TRST_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tst.TRST_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	  AND tst.TRST_TBTO_ID = 2`

func (c *Catalogo) listarClassificacoesCbsIbsAbertas(ctx context.Context, data string) ([]ClassificacaoAberta, error) {
	query := consultaClassificacoesCbsIbsAbertas + ` ORDER BY ct.CLTR_CD`
	return c.escanearClassificacoesCompletas(ctx, data, query, false,
		data, data, data, data, data, data, data)
}

func (c *Catalogo) listarClassificacoesCbsIbsAbertasPorCodigo(ctx context.Context, data, codigo string) ([]ClassificacaoAberta, error) {
	query := consultaClassificacoesCbsIbsAbertas + ` AND ct.CLTR_CD = ? ORDER BY ct.CLTR_CD LIMIT 1`
	return c.escanearClassificacoesCompletas(ctx, data, query, true,
		data, data, data, data, data, data, data, strings.TrimSpace(codigo))
}

func (c *Catalogo) listarSituacoesComClassificacoesAbertas(ctx context.Context, data string, tributoID int64, siglaDfe string) ([]SituacaoAninhadaAberta, error) {
	var (
		query string
		args  []any
	)
	if tributoID == 1 {
		query = `
			SELECT DISTINCT st.SITR_ID, st.SITR_CD, st.SITR_DESCRICAO, ct.CLTR_CD, ct.CLTR_DESCRICAO
			FROM CLASSIFICACAO_TRIBUTARIA ct
			JOIN SITUACAO_TRIBUTARIA st ON ct.CLTR_SITR_ID = st.SITR_ID
			JOIN TRIBUTO_SITUACAO_TRIBUTARIA tst ON tst.TRST_SITR_ID = st.SITR_ID
			  AND tst.TRST_TBTO_ID = 1
			  AND ? BETWEEN substr(tst.TRST_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tst.TRST_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
			ORDER BY st.SITR_CD ASC, ct.CLTR_CD ASC`
		args = []any{data}
	} else if strings.TrimSpace(siglaDfe) == "" {
		query = `
			SELECT DISTINCT st.SITR_ID, st.SITR_CD, st.SITR_DESCRICAO, ct.CLTR_CD, ct.CLTR_DESCRICAO
			FROM CLASSIFICACAO_TRIBUTARIA ct
			JOIN SITUACAO_TRIBUTARIA st ON ct.CLTR_SITR_ID = st.SITR_ID
			JOIN TRIBUTO_SITUACAO_TRIBUTARIA tst ON tst.TRST_SITR_ID = st.SITR_ID
			  AND tst.TRST_TBTO_ID != 1
			  AND ? BETWEEN substr(tst.TRST_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tst.TRST_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
			ORDER BY st.SITR_CD ASC, ct.CLTR_CD ASC`
		args = []any{data}
	} else {
		query = `
			SELECT DISTINCT st.SITR_ID, st.SITR_CD, st.SITR_DESCRICAO, ct.CLTR_CD, ct.CLTR_DESCRICAO
			FROM TIPO_DFE_CLASSIFICACAO tdcl
			JOIN TIPO_DFE td ON tdcl.TDCL_TPDF_ID = td.TPDF_ID
			JOIN CLASSIFICACAO_TRIBUTARIA ct ON tdcl.TDCL_CLTR_ID = ct.CLTR_ID
			JOIN SITUACAO_TRIBUTARIA st ON ct.CLTR_SITR_ID = st.SITR_ID
			JOIN TRIBUTO_SITUACAO_TRIBUTARIA tst ON tst.TRST_SITR_ID = st.SITR_ID
			  AND tst.TRST_TBTO_ID != 1
			  AND ? BETWEEN substr(tst.TRST_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tst.TRST_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
			WHERE UPPER(REPLACE(REPLACE(REPLACE(td.TPDF_SIGLA, ' ', ''), '-', ''), '_', '')) = ?
			  AND ? BETWEEN substr(tdcl.TDCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tdcl.TDCL_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
			ORDER BY st.SITR_CD ASC, ct.CLTR_CD ASC`
		args = []any{data, normalizarSiglaDFe(siglaDfe), data}
	}
	rows, err := c.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, erroConsulta("listar situações com classificações", err)
	}
	defer rows.Close()
	porCodigo := map[string]*SituacaoAninhadaAberta{}
	ordem := make([]string, 0)
	for rows.Next() {
		var id int64
		var cst, descCST, codCl, descCl string
		if err := rows.Scan(&id, &cst, &descCST, &codCl, &descCl); err != nil {
			return nil, erroConsulta("ler situação com classificação", err)
		}
		s, ok := porCodigo[cst]
		if !ok {
			s = &SituacaoAninhadaAberta{ID: id, Codigo: cst, Descricao: descCST,
				ClassificacoesTributarias: []ClassificacaoResumidaAberta{}}
			porCodigo[cst] = s
			ordem = append(ordem, cst)
		}
		s.ClassificacoesTributarias = append(s.ClassificacoesTributarias,
			ClassificacaoResumidaAberta{Codigo: codCl, Descricao: descCl})
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer situações com classificações", err)
	}
	out := make([]SituacaoAninhadaAberta, 0, len(ordem))
	for _, cst := range ordem {
		out = append(out, *porCodigo[cst])
	}
	return out, nil
}

// ListarMunicipiosAbertos lista todos os municípios da UF sem filtro de
// vigência, como no endpoint público do serviço Java.
func (c *Catalogo) ListarMunicipiosAbertos(ctx context.Context, siglaUF string) ([]Municipio, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	siglaUF = strings.TrimSpace(siglaUF)
	if siglaUF == "" {
		return nil, fmt.Errorf("%w: sigla da UF é obrigatória", ErrEntradaInvalida)
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT m.MUNI_CD, m.MUNI_UF_CD, m.MUNI_NOME
		FROM MUNICIPIO m
		JOIN UF u ON u.UF_CD = m.MUNI_UF_CD
		WHERE lower(u.UF_SIGLA) = lower(?)
		ORDER BY m.MUNI_CD`, siglaUF)
	if err != nil {
		return nil, erroConsulta("listar municípios", err)
	}
	defer rows.Close()
	out := make([]Municipio, 0)
	for rows.Next() {
		var m Municipio
		if err := rows.Scan(&m.Codigo, &m.UFCodigo, &m.Nome); err != nil {
			return nil, erroConsulta("ler município", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer municípios", err)
	}
	return out, nil
}
