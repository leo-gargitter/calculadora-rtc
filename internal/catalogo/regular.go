package catalogo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// ClassificacaoRegular reúne os dados da classificação tributária e da
// situação tributária necessários ao cálculo do regime regular.
type ClassificacaoRegular struct {
	ID                          int64
	Codigo                      string
	Descricao                   string
	MemoriaCalculo              string
	TipoAliquota                string
	CST                         string
	SituacaoID                  int64
	IndGIBSCBS                  bool
	IndGRed                     bool
	IndGDif                     bool
	IndGIBSCBSMono              bool
	IndGMonofasiaPadrao         bool
	IndGMonofasiaReten          bool
	IndGMonofasiaRet            bool
	IndGMonofasiaDiferimento    bool
	PossuiApropriacaoCreditoCBS bool
	PossuiApropriacaoCreditoIBS bool
	PossuiCredPresFornecedor    bool
	PossuiCredPresAdquirente    bool
	IndGCredPresOper            bool
}

// TratamentoTributario contém as expressões e indicadores da regra de cálculo.
type TratamentoTributario struct {
	ID                        int64
	Descricao                 string
	ExpressaoAliquota         string
	ExpressaoAliquotaEfetiva  string
	ExpressaoBaseCalculo      string
	ExpressaoTributoCalculado string
	ExpressaoTributoDevido    string
	ExpressaoPercentualDif    string
	ExpressaoValorDif         string
	IncompativelComSuspensao  bool
	ExigeGrupoDesoneracao     bool
	PossuiPercentualReducao   bool
	PossuiAjuste              bool
	PossuiRedutor             bool
	PossuiMonofasia           bool
}

// TratamentoClassificacao é o vínculo vigente entre classificação e tratamento.
type TratamentoClassificacao struct {
	ID               int64
	ClassificacaoID  int64
	TratamentoID     int64
	Incompativel     bool
	ExigeDesoneracao bool
	PossuiReducao    bool
}

// FundamentacaoClassificacao reúne o texto legal curto e o template de memória.
type FundamentacaoClassificacao struct {
	TextoCurto     string
	MemoriaCalculo string
}

// MunicipioRegular é o município com a UF resolvida.
type MunicipioRegular struct {
	Codigo   int64
	UFCodigo int64
	UFSigla  string
	Nome     string
}

// ConsultarClassificacaoRegular busca a classificação vigente pelo código,
// filtrando pela situação vinculada ao tributo informado.
func (c *Catalogo) ConsultarClassificacaoRegular(ctx context.Context, codigo string, tributoID int64, data string) (ClassificacaoRegular, error) {
	if err := c.validarPronto(); err != nil {
		return ClassificacaoRegular{}, err
	}
	if err := validarData(data); err != nil {
		return ClassificacaoRegular{}, err
	}
	var err error
	codigo, err = validarCodigoNumerico("código da classificação tributária", codigo)
	if err != nil {
		return ClassificacaoRegular{}, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return ClassificacaoRegular{}, err
	}
	var cl ClassificacaoRegular
	var gIBS, gRed, gDif, gMono, gMPadrao, gMReten, gMRet, gMDif int
	var apropCBS, apropIBS, credForn, credAdq, credOper int
	err = c.db.QueryRowContext(ctx, `
		SELECT ct.CLTR_ID, ct.CLTR_CD, ct.CLTR_DESCRICAO, COALESCE(ct.CLTR_MEMORIA_CALCULO, ''),
		       ct.CLTR_TIPO_ALIQUOTA, st.SITR_ID, st.SITR_CD,
		       COALESCE(st.SITR_IND_GIBSCBS,0), COALESCE(st.SITR_IND_GRED,0), COALESCE(st.SITR_IND_GDIF,0), COALESCE(st.SITR_IND_GIBSCBSMONO,0),
		       COALESCE(ct.CLTR_IND_GMONOPADRAO,0), COALESCE(ct.CLTR_IND_GMONORETEN,0), COALESCE(ct.CLTR_IND_GMONORET,0), COALESCE(ct.CLTR_IND_GMONODIF,0),
		       COALESCE(ct.CLTR_IN_APROPRIACAO_CREDITOS_ADQUIRENTES_CBS,0), COALESCE(ct.CLTR_IN_APROPRIACAO_CREDITOS_ADQUIRENTES_IBS,0),
		       COALESCE(ct.CLTR_IN_CREDITO_PRESUMIDO_FORNECEDOR,0), COALESCE(ct.CLTR_IN_CREDITO_PRESUMIDO_ADQUIRENTE,0),
		       COALESCE(ct.CLTR_IND_GCREDPRESOPER,0)
		FROM CLASSIFICACAO_TRIBUTARIA ct
		JOIN SITUACAO_TRIBUTARIA st ON st.SITR_ID = ct.CLTR_SITR_ID
		WHERE ct.CLTR_CD = ?
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(st.SITR_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND EXISTS (
		      SELECT 1 FROM TRIBUTO_SITUACAO_TRIBUTARIA tst
		      JOIN TRIBUTO tb ON tb.TBTO_ID = tst.TRST_TBTO_ID
		      WHERE tst.TRST_SITR_ID = st.SITR_ID
		        AND tb.TBTO_ID = ?
		        AND ? BETWEEN substr(tst.TRST_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tst.TRST_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		        AND ? BETWEEN substr(tb.TBTO_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tb.TBTO_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  )
		ORDER BY ct.CLTR_ID DESC
		LIMIT 1`, codigo, data, data, tributoID, data, data, data).
		Scan(&cl.ID, &cl.Codigo, &cl.Descricao, &cl.MemoriaCalculo, &cl.TipoAliquota,
			&cl.SituacaoID, &cl.CST, &gIBS, &gRed, &gDif, &gMono,
			&gMPadrao, &gMReten, &gMRet, &gMDif,
			&apropCBS, &apropIBS, &credForn, &credAdq, &credOper)
	if errors.Is(err, sql.ErrNoRows) {
		return ClassificacaoRegular{}, fmt.Errorf("%w: classificação %s (tributo %d) não vigente em %s",
			ErrNaoEncontrado, codigo, tributoID, data)
	}
	if err != nil {
		return ClassificacaoRegular{}, erroConsulta("consultar classificação regular", err)
	}
	cl.IndGIBSCBS = gIBS != 0
	cl.IndGRed = gRed != 0
	cl.IndGDif = gDif != 0
	cl.IndGIBSCBSMono = gMono != 0
	cl.IndGMonofasiaPadrao = gMPadrao != 0
	cl.IndGMonofasiaReten = gMReten != 0
	cl.IndGMonofasiaRet = gMRet != 0
	cl.IndGMonofasiaDiferimento = gMDif != 0
	cl.PossuiApropriacaoCreditoCBS = apropCBS != 0
	cl.PossuiApropriacaoCreditoIBS = apropIBS != 0
	cl.PossuiCredPresFornecedor = credForn != 0
	cl.PossuiCredPresAdquirente = credAdq != 0
	cl.IndGCredPresOper = credOper != 0
	return cl, nil
}

// ConsultarTratamentoClassificacao busca o vínculo vigente de tratamento.
func (c *Catalogo) ConsultarTratamentoClassificacao(ctx context.Context, classificacaoID int64, data string) (TratamentoClassificacao, error) {
	if err := c.validarPronto(); err != nil {
		return TratamentoClassificacao{}, err
	}
	if err := validarData(data); err != nil {
		return TratamentoClassificacao{}, err
	}
	if classificacaoID <= 0 {
		return TratamentoClassificacao{}, fmt.Errorf("%w: classificação id deve ser positivo", ErrEntradaInvalida)
	}
	var tc TratamentoClassificacao
	var incompat, exige, possui int
	err := c.db.QueryRowContext(ctx, `
		SELECT tc.TRCL_ID, tc.TRCL_CLTR_ID, tc.TRCL_TRTR_ID,
		       tt.TRTR_IN_INCOMPATIVEL_COM_SUSPENSAO,
		       tt.TRTR_IN_EXIGE_GRUPO_DESONERACAO,
		       tt.TRTR_IN_POSSUI_PERCENTUAL_REDUCAO
		FROM TRATAMENTO_CLASSIFICACAO tc
		JOIN TRATAMENTO_TRIBUTARIO tt ON tt.TRTR_ID = tc.TRCL_TRTR_ID
		WHERE tc.TRCL_CLTR_ID = ?
		  AND ? BETWEEN substr(tc.TRCL_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tc.TRCL_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(tt.TRTR_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tt.TRTR_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY tc.TRCL_ID DESC
		LIMIT 1`, classificacaoID, data, data).
		Scan(&tc.ID, &tc.ClassificacaoID, &tc.TratamentoID, &incompat, &exige, &possui)
	if errors.Is(err, sql.ErrNoRows) {
		return TratamentoClassificacao{}, fmt.Errorf("%w: tratamento da classificação %d não vigente em %s",
			ErrNaoEncontrado, classificacaoID, data)
	}
	if err != nil {
		return TratamentoClassificacao{}, erroConsulta("consultar tratamento da classificação", err)
	}
	tc.Incompativel = incompat != 0
	tc.ExigeDesoneracao = exige != 0
	tc.PossuiReducao = possui != 0
	return tc, nil
}

// ConsultarTratamentoTributario busca o tratamento e suas expressões pelo id.
func (c *Catalogo) ConsultarTratamentoTributario(ctx context.Context, id int64) (TratamentoTributario, error) {
	if err := c.validarPronto(); err != nil {
		return TratamentoTributario{}, err
	}
	if id <= 0 {
		return TratamentoTributario{}, fmt.Errorf("%w: tratamento id deve ser positivo", ErrEntradaInvalida)
	}
	var tt TratamentoTributario
	var exprAliquota, exprEfetiva, exprPercentualDif, exprValorDif sql.NullString
	var incompat, exige, possuiRed, ajuste, redutor, mono int
	err := c.db.QueryRowContext(ctx, `
		SELECT TRTR_ID, TRTR_DESCRICAO, TRTR_EXPRESSAO_ALIQUOTA,
		       TRTR_EXPRESSAO_ALIQUOTA_EFETIVA, TRTR_EXPRESSAO_BASE_CALCULO,
		       TRTR_EXPRESSAO_TRIBUTO_CALCULADO, TRTR_EXPRESSAO_TRIBUTO_DEVIDO,
		       TRTR_EXPRESSAO_PERCENTUAL_DIFERIMENTO, TRTR_EXPRESSAO_VALOR_DIFERIMENTO,
		       TRTR_IN_INCOMPATIVEL_COM_SUSPENSAO, TRTR_IN_EXIGE_GRUPO_DESONERACAO,
		       TRTR_IN_POSSUI_PERCENTUAL_REDUCAO, TRTR_IN_POSSUI_AJUSTE,
		       TRTR_IN_POSSUI_REDUTOR, TRTR_IN_POSSUI_MONOFASIA
		FROM TRATAMENTO_TRIBUTARIO WHERE TRTR_ID = ?`, id).
		Scan(&tt.ID, &tt.Descricao, &exprAliquota, &exprEfetiva, &tt.ExpressaoBaseCalculo,
			&tt.ExpressaoTributoCalculado, &tt.ExpressaoTributoDevido,
			&exprPercentualDif, &exprValorDif,
			&incompat, &exige, &possuiRed, &ajuste, &redutor, &mono)
	if errors.Is(err, sql.ErrNoRows) {
		return TratamentoTributario{}, fmt.Errorf("%w: tratamento tributário %d não encontrado", ErrNaoEncontrado, id)
	}
	if err != nil {
		return TratamentoTributario{}, erroConsulta("consultar tratamento tributário", err)
	}
	tt.ExpressaoAliquota = textoNaoNulo(exprAliquota)
	tt.ExpressaoAliquotaEfetiva = textoNaoNulo(exprEfetiva)
	tt.ExpressaoPercentualDif = textoNaoNulo(exprPercentualDif)
	tt.ExpressaoValorDif = textoNaoNulo(exprValorDif)
	tt.IncompativelComSuspensao = incompat != 0
	tt.ExigeGrupoDesoneracao = exige != 0
	tt.PossuiPercentualReducao = possuiRed != 0
	tt.PossuiAjuste = ajuste != 0
	tt.PossuiRedutor = redutor != 0
	tt.PossuiMonofasia = mono != 0
	return tt, nil
}

// ConsultarFundamentacaoClassificacao devolve o texto legal curto e o template
// de memória de cálculo vigentes para a classificação.
func (c *Catalogo) ConsultarFundamentacaoClassificacao(ctx context.Context, classificacaoID int64, data string) (FundamentacaoClassificacao, error) {
	if err := c.validarPronto(); err != nil {
		return FundamentacaoClassificacao{}, err
	}
	if err := validarData(data); err != nil {
		return FundamentacaoClassificacao{}, err
	}
	if classificacaoID <= 0 {
		return FundamentacaoClassificacao{}, fmt.Errorf("%w: classificação id deve ser positivo", ErrEntradaInvalida)
	}
	var f FundamentacaoClassificacao
	err := c.db.QueryRowContext(ctx, `
		SELECT COALESCE(fl.FDLG_TEXTO_CURTO, ''), COALESCE(ct.CLTR_MEMORIA_CALCULO, '')
		FROM FUNDAMENTACAO_CLASSIFICACAO fc
		JOIN FUNDAMENTACAO_LEGAL fl ON fl.FDLG_ID = fc.FDCL_FDLG_ID
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON ct.CLTR_ID = fc.FDCL_CLTR_ID
		WHERE fc.FDCL_CLTR_ID = ?
		  AND ? BETWEEN substr(fc.FDCL_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(fc.FDCL_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY fc.FDCL_ID
		LIMIT 1`, classificacaoID, data).Scan(&f.TextoCurto, &f.MemoriaCalculo)
	if errors.Is(err, sql.ErrNoRows) {
		return FundamentacaoClassificacao{}, fmt.Errorf("%w: fundamentação da classificação %d não vigente em %s",
			ErrNaoEncontrado, classificacaoID, data)
	}
	if err != nil {
		return FundamentacaoClassificacao{}, erroConsulta("consultar fundamentação da classificação", err)
	}
	return f, nil
}

// ConsultarMunicipioRegular resolve o município e sua UF pelo código IBGE.
func (c *Catalogo) ConsultarMunicipioRegular(ctx context.Context, codigo int64) (MunicipioRegular, error) {
	if err := c.validarPronto(); err != nil {
		return MunicipioRegular{}, err
	}
	if codigo <= 0 {
		return MunicipioRegular{}, fmt.Errorf("%w: código do município deve ser positivo", ErrEntradaInvalida)
	}
	var m MunicipioRegular
	err := c.db.QueryRowContext(ctx, `
		SELECT m.MUNI_CD, u.UF_CD, u.UF_SIGLA, m.MUNI_NOME
		FROM MUNICIPIO m JOIN UF u ON u.UF_CD = m.MUNI_UF_CD
		WHERE m.MUNI_CD = ?`, codigo).
		Scan(&m.Codigo, &m.UFCodigo, &m.UFSigla, &m.Nome)
	if errors.Is(err, sql.ErrNoRows) {
		return MunicipioRegular{}, fmt.Errorf("%w: município %d não encontrado", ErrNaoEncontrado, codigo)
	}
	if err != nil {
		return MunicipioRegular{}, erroConsulta("consultar município", err)
	}
	return m, nil
}

// ConsultarTipoDFePorTipo busca o tipo de DF-e vigente pelo código numérico.
func (c *Catalogo) ConsultarTipoDFePorTipo(ctx context.Context, tipo int64, data string) (TipoDFe, error) {
	if err := c.validarPronto(); err != nil {
		return TipoDFe{}, err
	}
	if err := validarData(data); err != nil {
		return TipoDFe{}, err
	}
	if tipo <= 0 {
		return TipoDFe{}, fmt.Errorf("%w: tpDoc deve ser positivo", ErrEntradaInvalida)
	}
	var t TipoDFe
	var permite, possui int
	var inicio, fim string
	err := c.db.QueryRowContext(ctx, `
		SELECT TPDF_ID, TPDF_SIGLA, TPDF_DESCRICAO, TPDF_GRDF_ID, TPDF_TIPO,
		       TPDF_B_PERMITE_NCM_ZERO, TPDF_B_POSSUI_TRATAMENTO_CALCULADORA,
		       substr(TPDF_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(TPDF_FIM_VIGENCIA, 1, 10), ''), '')
		FROM TIPO_DFE
		WHERE TPDF_TIPO = ?
		  AND ? BETWEEN substr(TPDF_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(TPDF_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY TPDF_ID DESC
		LIMIT 1`, tipo, data).
		Scan(&t.ID, &t.Sigla, &t.Descricao, &t.GrupoID, &t.Tipo,
			&permite, &possui, &inicio, &fim)
	if errors.Is(err, sql.ErrNoRows) {
		return TipoDFe{}, fmt.Errorf("%w: tipo de DF-e %d não vigente em %s", ErrNaoEncontrado, tipo, data)
	}
	if err != nil {
		return TipoDFe{}, erroConsulta("consultar tipo de DF-e", err)
	}
	t.PermiteNCMZero = permite != 0
	t.PossuiTratamentoCalculadora = possui != 0
	t.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return t, nil
}

// TipoDFeClassificacaoVinculada indica se há vínculo vigente entre a
// classificação e o tipo de DF-e.
func (c *Catalogo) TipoDFeClassificacaoVinculada(ctx context.Context, classificacaoID, tipoDFeID int64, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	if classificacaoID <= 0 || tipoDFeID <= 0 {
		return false, fmt.Errorf("%w: classificação e tipo de DF-e devem ser positivos", ErrEntradaInvalida)
	}
	return c.existeBooleano(ctx, "verificar vínculo tipo de DF-e x classificação", `
		SELECT EXISTS (
			SELECT 1 FROM TIPO_DFE_CLASSIFICACAO
			WHERE TDCL_CLTR_ID = ? AND TDCL_TPDF_ID = ?
			  AND ? BETWEEN substr(TDCL_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(TDCL_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		)`, classificacaoID, tipoDFeID, data)
}

// TemAnexoNCM indica se a classificação possui algum vínculo NCM vigente.
func (c *Catalogo) TemAnexoNCM(ctx context.Context, classificacaoID int64, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	return c.existeBooleano(ctx, "verificar anexo NCM", `
		SELECT EXISTS (
			SELECT 1 FROM NCM_APLICAVEL
			WHERE NCMA_CLTR_ID = ?
			  AND ? BETWEEN substr(NCMA_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(NCMA_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		)`, classificacaoID, data)
}

// TemAnexoNBS indica se a classificação possui algum vínculo NBS vigente.
func (c *Catalogo) TemAnexoNBS(ctx context.Context, classificacaoID int64, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	return c.existeBooleano(ctx, "verificar anexo NBS", `
		SELECT EXISTS (
			SELECT 1 FROM NBS_APLICAVEL
			WHERE NBSA_CLTR_ID = ?
			  AND ? BETWEEN substr(NBSA_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(NBSA_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		)`, classificacaoID, data)
}

// PossuiCst indica se o CST existe e está vinculado ao tributo na data.
func (c *Catalogo) PossuiCst(ctx context.Context, cst string, tributoID int64, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	cst = strings.TrimSpace(cst)
	if _, err := validarCodigoNumerico("cst", cst); err != nil {
		return false, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return false, err
	}
	return c.existeBooleano(ctx, "verificar CST", `
		SELECT EXISTS (
			SELECT 1
			FROM SITUACAO_TRIBUTARIA st
			JOIN TRIBUTO_SITUACAO_TRIBUTARIA tst ON tst.TRST_SITR_ID = st.SITR_ID
			JOIN TRIBUTO tb ON tb.TBTO_ID = tst.TRST_TBTO_ID
			WHERE st.SITR_CD = ? AND tb.TBTO_ID = ?
			  AND ? BETWEEN substr(tst.TRST_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tst.TRST_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
			  AND ? BETWEEN substr(st.SITR_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
			  AND ? BETWEEN substr(tb.TBTO_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tb.TBTO_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		)`, cst, tributoID, data, data, data)
}

// ConsultarSituacaoTributariaRegular busca a situação tributária pelo CST,
// vinculada ao tributo informado e vigente na data.
func (c *Catalogo) ConsultarSituacaoTributariaRegular(ctx context.Context, cst string, tributoID int64, data string) (SituacaoTributaria, error) {
	if err := c.validarPronto(); err != nil {
		return SituacaoTributaria{}, err
	}
	if err := validarData(data); err != nil {
		return SituacaoTributaria{}, err
	}
	cst = strings.TrimSpace(cst)
	if _, err := validarCodigoNumerico("cst", cst); err != nil {
		return SituacaoTributaria{}, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return SituacaoTributaria{}, err
	}
	var st SituacaoTributaria
	var gIBS, gMono, gRed, gDif, gTransf, gZFM, gAjuste int
	var inicio, fim string
	err := c.db.QueryRowContext(ctx, `
		SELECT st.SITR_ID, st.SITR_CD, st.SITR_DESCRICAO,
		       COALESCE(st.SITR_IND_GIBSCBS,0), COALESCE(st.SITR_IND_GIBSCBSMONO,0),
		       COALESCE(st.SITR_IND_GRED,0), COALESCE(st.SITR_IND_GDIF,0),
		       COALESCE(st.SITR_IND_GTRANSFCRED,0), COALESCE(st.SITR_IND_GCREDPRESIBSZFM,0),
		       COALESCE(st.SITR_IND_GAJUSTECOMPET,0),
		       substr(st.SITR_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA, 1, 10), ''), '')
		FROM SITUACAO_TRIBUTARIA st
		JOIN TRIBUTO_SITUACAO_TRIBUTARIA tst ON tst.TRST_SITR_ID = st.SITR_ID
		JOIN TRIBUTO tb ON tb.TBTO_ID = tst.TRST_TBTO_ID
		WHERE st.SITR_CD = ? AND tb.TBTO_ID = ?
		  AND ? BETWEEN substr(tst.TRST_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tst.TRST_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(st.SITR_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(tb.TBTO_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tb.TBTO_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY st.SITR_ID DESC
		LIMIT 1`, cst, tributoID, data, data, data).
		Scan(&st.ID, &st.Codigo, &st.Descricao, &gIBS, &gMono, &gRed, &gDif,
			&gTransf, &gZFM, &gAjuste, &inicio, &fim)
	if errors.Is(err, sql.ErrNoRows) {
		return SituacaoTributaria{}, fmt.Errorf("%w: CST %s (tributo %d) não vigente em %s", ErrNaoEncontrado, cst, tributoID, data)
	}
	if err != nil {
		return SituacaoTributaria{}, erroConsulta("consultar situação tributária regular", err)
	}
	st.IndGIBSCBS = gIBS != 0
	st.IndGIBSCBSMono = gMono != 0
	st.IndGRed = gRed != 0
	st.IndGDif = gDif != 0
	st.IndGTransfCred = gTransf != 0
	st.IndGCredPresIBSZFM = gZFM != 0
	st.IndGAjusteCompet = gAjuste != 0
	st.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return st, nil
}

// RedutorCompraGovernamental devolve o valor do redutor vigente na data.
func (c *Catalogo) RedutorCompraGovernamental(ctx context.Context, data string) (string, error) {
	if err := c.validarPronto(); err != nil {
		return "", err
	}
	if err := validarData(data); err != nil {
		return "", err
	}
	var valor sql.NullString
	err := c.db.QueryRowContext(ctx, `
		SELECT CAST(RCGO_VALOR AS TEXT)
		FROM REDUTOR_COMPRA_GOVERNAMENTAL
		WHERE ? BETWEEN substr(RCGO_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(RCGO_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY RCGO_ID DESC LIMIT 1`, data).Scan(&valor)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("%w: redutor de compra governamental não vigente em %s", ErrNaoEncontrado, data)
	}
	if err != nil {
		return "", erroConsulta("consultar redutor de compra governamental", err)
	}
	if !valor.Valid {
		return "", nil
	}
	return valor.String, nil
}

// PercentualTransferenciaCBS devolve o percentual de transferência da CBS
// vigente na data, quando houver.
func (c *Catalogo) PercentualTransferenciaCBS(ctx context.Context, data string) (*string, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	var valor sql.NullString
	err := c.db.QueryRowContext(ctx, `
		SELECT CAST(TCEG_VALOR AS TEXT)
		FROM TRANSFERENCIA_CBS_ENTE_GOV
		WHERE ? BETWEEN substr(TCEG_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(TCEG_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY TCEG_ID DESC LIMIT 1`, data).Scan(&valor)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, erroConsulta("consultar transferência de CBS", err)
	}
	if !valor.Valid {
		return nil, nil
	}
	v := valor.String
	return &v, nil
}

// ExisteAliquotaAdValoremProduto indica incidência de ad valorem para o NCM,
// mesmo quando o valor ainda não foi definido em lei.
func (c *Catalogo) ExisteAliquotaAdValoremProduto(ctx context.Context, ncm string, tributoID int64, data string) (bool, error) {
	_, err := c.ConsultarAliquotaAdValoremProduto(ctx, ncm, tributoID, data)
	if errors.Is(err, ErrNaoEncontrado) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// ExisteAliquotaAdValoremServico indica incidência de ad valorem para a NBS.
func (c *Catalogo) ExisteAliquotaAdValoremServico(ctx context.Context, nbs string, tributoID int64, data string) (bool, error) {
	_, err := c.ConsultarAliquotaAdValoremServico(ctx, nbs, tributoID, 0, data)
	if errors.Is(err, ErrNaoEncontrado) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
