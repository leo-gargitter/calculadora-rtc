package catalogo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// TipoDFeCalculoSimples reúne o documento habilitado ao cálculo do Simples
// Nacional e os parâmetros de cálculo vigentes para a data do fato gerador.
type TipoDFeCalculoSimples struct {
	ID             int64
	TipoDFeID      int64
	TipoDFe        int64
	Sigla          string
	PermiteNCMZero bool
	Vocabulario    string
	CasasAliquota  *int
	MaximoItens    *int
	AdmiteIS       bool
	Vigencia       Vigencia
}

// TipoReceitaBrutaSimples descreve o efeito de um tpRBSN vigente.
type TipoReceitaBrutaSimples struct {
	ID                  int64
	Codigo              int
	Descricao           string
	CompoeReceita       bool
	ISCompoeReceita     bool
	FatorReceita        string
	PendenteSuspenso    bool
	ExigeAliquota       bool
	VedadoNaoTributavel bool
	Vocabulario         string
	Vigencia            Vigencia
}

// DestinoValorSimples é o destino de um valor calculado na matriz de regime.
type DestinoValorSimples string

const (
	DestinoDevido           DestinoValorSimples = "DEVIDO"
	DestinoPendenteSuspenso DestinoValorSimples = "PENDENTE_SUSPENSO"
	DestinoZero             DestinoValorSimples = "ZERO"
)

// RegimeApuracaoSimples é a linha da matriz de apuração do IBS/CBS no Simples.
type RegimeApuracaoSimples struct {
	ID                      int64
	Codigo                  string
	Descricao               string
	CalculaTributos         bool
	GeraIBS                 bool
	DestinoDevido           DestinoValorSimples
	DestinoPendenteSuspenso DestinoValorSimples
	Vigencia                Vigencia
}

// EnquadramentoRegimeSimples combina o enquadramento dos campos de regime do
// documento com o regime de apuração correspondente.
type EnquadramentoRegimeSimples struct {
	ID             int64
	Vocabulario    string
	CRT            *int
	TpRegimeIBSCBS *int
	OpSimpNac      *int
	RegApIBSCBSSN  *int
	Regime         RegimeApuracaoSimples
	Vigencia       Vigencia
}

// TransicaoAliquotaCompraGovSimples é o fator de transição de alíquotas de
// compra governamental vigente na data.
type TransicaoAliquotaCompraGovSimples struct {
	ID       int64
	Fator    string
	Vigencia Vigencia
}

// SituacaoISSParAliquotaSimples é uma regra de situação do ISS que escolhe o
// par de alíquotas sem redistribuição.
type SituacaoISSParAliquotaSimples struct {
	ID           int64
	Campo        string
	Valor        int
	Regra        string
	TipoAliquota string
	Ordem        int
	Vigencia     Vigencia
}

// ClassificacaoTributariaSimples é a projeção da classificação CBS/IBS usada
// pelo cálculo do Simples Nacional.
type ClassificacaoTributariaSimples struct {
	ID           int64
	Codigo       string
	Descricao    string
	TpRBSN       int
	Nomenclatura string
	Vigencia     Vigencia
}

// BuscarTipoDFeCalculoSimples resolve o documento habilitado ao cálculo do
// Simples Nacional para o tpDoc na data.
func (c *Catalogo) BuscarTipoDFeCalculoSimples(ctx context.Context, tpDoc int64, data string) (TipoDFeCalculoSimples, error) {
	if err := c.validarPronto(); err != nil {
		return TipoDFeCalculoSimples{}, err
	}
	if err := validarData(data); err != nil {
		return TipoDFeCalculoSimples{}, err
	}
	var t TipoDFeCalculoSimples
	var casas, maxItens sql.NullInt64
	var inicio, fim string
	err := c.db.QueryRowContext(ctx, `
		SELECT c.TDCS_ID, td.TPDF_ID, td.TPDF_TIPO, td.TPDF_SIGLA, td.TPDF_B_PERMITE_NCM_ZERO,
		       COALESCE(c.TDCS_VOCABULARIO_REGIME, ''), c.TDCS_CASAS_ALIQUOTA_CALCULO,
		       c.TDCS_MAXIMO_ITENS, COALESCE(c.TDCS_IN_ADMITE_IS, 0),
		       substr(c.TDCS_INICIO_VIGENCIA, 1, 10),
		       COALESCE(NULLIF(substr(c.TDCS_FIM_VIGENCIA, 1, 10), ''), '')
		FROM TIPO_DFE_CALCULO_SIMPLES_NACIONAL c
		JOIN TIPO_DFE td ON td.TPDF_ID = c.TDCS_TPDF_ID
		WHERE td.TPDF_TIPO = ?
		  AND ? BETWEEN substr(c.TDCS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(c.TDCS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(td.TPDF_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(td.TPDF_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY substr(c.TDCS_INICIO_VIGENCIA, 1, 10) DESC
		LIMIT 1`, tpDoc, data, data).Scan(&t.ID, &t.TipoDFeID, &t.TipoDFe, &t.Sigla, &t.PermiteNCMZero,
		&t.Vocabulario, &casas, &maxItens, &t.AdmiteIS, &inicio, &fim)
	if errors.Is(err, sql.ErrNoRows) {
		return TipoDFeCalculoSimples{}, fmt.Errorf("%w: tpDoc %d não habilitado no Simples em %s", ErrNaoEncontrado, tpDoc, data)
	}
	if err != nil {
		return TipoDFeCalculoSimples{}, erroConsulta("buscar tipo de DF-e do Simples", err)
	}
	if casas.Valid {
		v := int(casas.Int64)
		t.CasasAliquota = &v
	}
	if maxItens.Valid {
		v := int(maxItens.Int64)
		t.MaximoItens = &v
	}
	t.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return t, nil
}

// TipoDFeSemTratamentoCalculadora indica documento conhecido ainda sem
// tratamento implementado na Calculadora na data.
func (c *Catalogo) TipoDFeSemTratamentoCalculadora(ctx context.Context, tpDoc int64, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	var total int
	err := c.db.QueryRowContext(ctx, `
		SELECT COUNT(1) FROM TIPO_DFE td
		WHERE td.TPDF_TIPO = ?
		  AND td.TPDF_B_POSSUI_TRATAMENTO_CALCULADORA = 0
		  AND ? BETWEEN substr(td.TPDF_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(td.TPDF_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')`,
		tpDoc, data).Scan(&total)
	if err != nil {
		return false, erroConsulta("verificar tratamento do tpDoc", err)
	}
	return total > 0, nil
}

// BuscarTipoReceitaBrutaSimples resolve o efeito do tpRBSN vigente para o
// vocabulário informado (vazio = linha padrão do endpoint clássico).
func (c *Catalogo) BuscarTipoReceitaBrutaSimples(ctx context.Context, codigo int, vocabulario, data string) (TipoReceitaBrutaSimples, error) {
	if err := c.validarPronto(); err != nil {
		return TipoReceitaBrutaSimples{}, err
	}
	if err := validarData(data); err != nil {
		return TipoReceitaBrutaSimples{}, err
	}
	query := `
		SELECT TRBS_ID, TRBS_CD, TRBS_DESCRICAO, TRBS_IN_COMPOE_RECEITA, TRBS_IN_IS_COMPOE_RECEITA,
		       TRBS_FATOR_RECEITA, TRBS_IN_PENDENTE_SUSPENSO, TRBS_IN_EXIGE_ALIQUOTA,
		       TRBS_IN_VEDADO_NAO_TRIBUTAVEL, COALESCE(TRBS_VOCABULARIO_REGIME, ''),
		       substr(TRBS_INICIO_VIGENCIA, 1, 10),
		       COALESCE(NULLIF(substr(TRBS_FIM_VIGENCIA, 1, 10), ''), '')
		FROM TIPO_RECEITA_BRUTA_SIMPLES_NACIONAL
		WHERE TRBS_CD = ?`
	args := []any{codigo}
	if vocabulario == "" {
		query += ` AND TRBS_VOCABULARIO_REGIME IS NULL`
	} else {
		query += ` AND (TRBS_VOCABULARIO_REGIME = ? OR TRBS_VOCABULARIO_REGIME IS NULL)`
		args = append(args, vocabulario)
	}
	query += ` AND ? BETWEEN substr(TRBS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(TRBS_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')`
	query += ` ORDER BY CASE WHEN TRBS_VOCABULARIO_REGIME IS NULL THEN 1 ELSE 0 END, substr(TRBS_INICIO_VIGENCIA, 1, 10) DESC LIMIT 1`
	args = append(args, data)
	var t TipoReceitaBrutaSimples
	var compoe, isCompoe, pend, exige, vedado int
	var fator string
	var inicio, fim string
	err := c.db.QueryRowContext(ctx, query, args...).Scan(&t.ID, &t.Codigo, &t.Descricao, &compoe, &isCompoe,
		&fator, &pend, &exige, &vedado, &t.Vocabulario, &inicio, &fim)
	if errors.Is(err, sql.ErrNoRows) {
		return TipoReceitaBrutaSimples{}, fmt.Errorf("%w: tpRBSN %d sem efeito vigente em %s", ErrNaoEncontrado, codigo, data)
	}
	if err != nil {
		return TipoReceitaBrutaSimples{}, erroConsulta("buscar tipo de receita bruta do Simples", err)
	}
	t.CompoeReceita = compoe != 0
	t.ISCompoeReceita = isCompoe != 0
	t.FatorReceita = fator
	t.PendenteSuspenso = pend != 0
	t.ExigeAliquota = exige != 0
	t.VedadoNaoTributavel = vedado != 0
	t.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return t, nil
}

// BuscarEnquadramentoRegimeSimples resolve o regime de apuração vigente para
// o vocabulário e os campos de regime informados (nil casa com coluna nula).
func (c *Catalogo) BuscarEnquadramentoRegimeSimples(ctx context.Context, vocabulario string, crt, tpRegimeIBSCBS, opSimpNac, regApIBSCBSSN *int, data string) (EnquadramentoRegimeSimples, error) {
	if err := c.validarPronto(); err != nil {
		return EnquadramentoRegimeSimples{}, err
	}
	if err := validarData(data); err != nil {
		return EnquadramentoRegimeSimples{}, err
	}
	query := `
		SELECT e.ERSN_ID, e.ERSN_VOCABULARIO_REGIME, e.ERSN_CRT, e.ERSN_TPREGIMEIBSCBS,
		       e.ERSN_OPSIMPNAC, e.ERSN_REGAPIBSCBSSN,
		       r.RASN_ID, r.RASN_CD, r.RASN_DESCRICAO, COALESCE(r.RASN_IN_CALCULA_TRIBUTOS, 0),
		       COALESCE(r.RASN_IN_GERA_IBS, 0), COALESCE(r.RASN_DESTINO_DEVIDO, ''), COALESCE(r.RASN_DESTINO_PENDENTE_SUSPENSO, ''),
		       substr(e.ERSN_INICIO_VIGENCIA, 1, 10),
		       COALESCE(NULLIF(substr(e.ERSN_FIM_VIGENCIA, 1, 10), ''), ''),
		       substr(r.RASN_INICIO_VIGENCIA, 1, 10),
		       COALESCE(NULLIF(substr(r.RASN_FIM_VIGENCIA, 1, 10), ''), '')
		FROM ENQUADRAMENTO_REGIME_SIMPLES_NACIONAL e
		JOIN REGIME_APURACAO_SIMPLES_NACIONAL r ON r.RASN_ID = e.ERSN_RASN_ID
		WHERE e.ERSN_VOCABULARIO_REGIME = ?
		  AND ((? IS NULL AND e.ERSN_CRT IS NULL) OR e.ERSN_CRT = ?)
		  AND ((? IS NULL AND e.ERSN_TPREGIMEIBSCBS IS NULL) OR e.ERSN_TPREGIMEIBSCBS = ?)
		  AND ((? IS NULL AND e.ERSN_OPSIMPNAC IS NULL) OR e.ERSN_OPSIMPNAC = ?)
		  AND ((? IS NULL AND e.ERSN_REGAPIBSCBSSN IS NULL) OR e.ERSN_REGAPIBSCBSSN = ?)
		  AND ? BETWEEN substr(e.ERSN_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.ERSN_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
		  AND ? BETWEEN substr(r.RASN_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(r.RASN_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
		ORDER BY substr(e.ERSN_INICIO_VIGENCIA, 1, 10) DESC, substr(r.RASN_INICIO_VIGENCIA, 1, 10) DESC
		LIMIT 1`
	args := []any{vocabulario}
	for _, v := range []*int{crt, tpRegimeIBSCBS, opSimpNac, regApIBSCBSSN} {
		args = append(args, nullableInt(v), nullableInt(v))
	}
	args = append(args, data, data)

	var e EnquadramentoRegimeSimples
	var crtV, tpV, opV, ragV sql.NullInt64
	var calc, gera int
	var regimeInicio, regimeFim string
	err := c.db.QueryRowContext(ctx, query, args...).Scan(
		&e.ID, &e.Vocabulario, &crtV, &tpV, &opV, &ragV,
		&e.Regime.ID, &e.Regime.Codigo, &e.Regime.Descricao, &calc,
		&gera, &e.Regime.DestinoDevido, &e.Regime.DestinoPendenteSuspenso,
		&e.Vigencia.Inicio, &e.Vigencia.Fim, &regimeInicio, &regimeFim)
	if errors.Is(err, sql.ErrNoRows) {
		return EnquadramentoRegimeSimples{}, ErrNaoEncontrado
	}
	if err != nil {
		return EnquadramentoRegimeSimples{}, erroConsulta("buscar enquadramento do Simples", err)
	}
	e.CRT = nullIntPtr(crtV)
	e.TpRegimeIBSCBS = nullIntPtr(tpV)
	e.OpSimpNac = nullIntPtr(opV)
	e.RegApIBSCBSSN = nullIntPtr(ragV)
	e.Regime.CalculaTributos = calc != 0
	e.Regime.GeraIBS = gera != 0
	e.Regime.Vigencia = Vigencia{Inicio: regimeInicio, Fim: regimeFim}
	return e, nil
}

func nullableInt(v *int) any {
	if v == nil {
		return nil
	}
	return *v
}

func nullIntPtr(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int64)
	return &n
}

// BuscarFatorTransicaoCompraGovSimples devolve o fator de transição vigente.
func (c *Catalogo) BuscarFatorTransicaoCompraGovSimples(ctx context.Context, data string) (TransicaoAliquotaCompraGovSimples, error) {
	if err := c.validarPronto(); err != nil {
		return TransicaoAliquotaCompraGovSimples{}, err
	}
	if err := validarData(data); err != nil {
		return TransicaoAliquotaCompraGovSimples{}, err
	}
	var t TransicaoAliquotaCompraGovSimples
	var inicio, fim string
	err := c.db.QueryRowContext(ctx, `
		SELECT TACG_ID, TACG_FATOR, substr(TACG_INICIO_VIGENCIA, 1, 10),
		       COALESCE(NULLIF(substr(TACG_FIM_VIGENCIA, 1, 10), ''), '')
		FROM TRANSICAO_ALIQUOTA_COMPRA_GOV_SIMPLES_NACIONAL
		WHERE ? BETWEEN substr(TACG_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(TACG_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY substr(TACG_INICIO_VIGENCIA, 1, 10) DESC
		LIMIT 1`, data).Scan(&t.ID, &t.Fator, &inicio, &fim)
	if errors.Is(err, sql.ErrNoRows) {
		return TransicaoAliquotaCompraGovSimples{}, ErrNaoEncontrado
	}
	if err != nil {
		return TransicaoAliquotaCompraGovSimples{}, erroConsulta("buscar fator de compra governamental", err)
	}
	t.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return t, nil
}

// ListarSituacoesISSParAliquotaSimples devolve as regras vigentes na data.
func (c *Catalogo) ListarSituacoesISSParAliquotaSimples(ctx context.Context, data string) ([]SituacaoISSParAliquotaSimples, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT SIPA_ID, SIPA_CAMPO, SIPA_VALOR, SIPA_REGRA, SIPA_TIPO_ALIQUOTA, SIPA_ORDEM,
		       substr(SIPA_INICIO_VIGENCIA, 1, 10),
		       COALESCE(NULLIF(substr(SIPA_FIM_VIGENCIA, 1, 10), ''), '')
		FROM SITUACAO_ISS_PAR_ALIQUOTA_SIMPLES_NACIONAL
		WHERE ? BETWEEN substr(SIPA_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(SIPA_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY SIPA_ORDEM ASC, SIPA_ID ASC`, data)
	if err != nil {
		return nil, erroConsulta("listar situações do ISS", err)
	}
	defer rows.Close()
	out := make([]SituacaoISSParAliquotaSimples, 0)
	for rows.Next() {
		var s SituacaoISSParAliquotaSimples
		var inicio, fim string
		if err := rows.Scan(&s.ID, &s.Campo, &s.Valor, &s.Regra, &s.TipoAliquota, &s.Ordem, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler situação do ISS", err)
		}
		s.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer situações do ISS", err)
	}
	return out, nil
}

// ConsultarAtividadeSimplesNacional busca a atividade pelo cAtivSN vigente.
func (c *Catalogo) ConsultarAtividadeSimplesNacional(ctx context.Context, cativSN, data string) (AtividadeSimplesNacional, error) {
	if err := c.validarPronto(); err != nil {
		return AtividadeSimplesNacional{}, err
	}
	if err := validarData(data); err != nil {
		return AtividadeSimplesNacional{}, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT ATSN_ID, ATSN_ORDEM, ATSN_DESCRICAO, ATSN_ANEXO_SEM_FATOR_R,
		       ATSN_ANEXO_COM_FATOR_R, ATSN_ROTULO, ATSN_ROTULO_CURTO, ATSN_CATIVSN,
		       ATSN_IN_NAO_TRIBUTAVEL, ATSN_IN_ISS_NO_SIMPLES,
		       ATSN_IN_ADMITE_BENEFICIO_MUNICIPAL,
		       substr(ATSN_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(ATSN_FIM_VIGENCIA, 1, 10), ''), '')
		FROM ATIVIDADE_SIMPLES_NACIONAL
		WHERE ATSN_CATIVSN = ?
		  AND ? BETWEEN substr(ATSN_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(ATSN_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY substr(ATSN_INICIO_VIGENCIA, 1, 10) DESC
		LIMIT 1`, cativSN, data)
	if err != nil {
		return AtividadeSimplesNacional{}, erroConsulta("consultar atividade do Simples", err)
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return AtividadeSimplesNacional{}, erroConsulta("consultar atividade do Simples", err)
		}
		return AtividadeSimplesNacional{}, ErrNaoEncontrado
	}
	var a AtividadeSimplesNacional
	var anexoSem, anexoCom, cativ sql.NullString
	var nao, iss, beneficio int
	var inicio, fim string
	if err := rows.Scan(&a.ID, &a.Ordem, &a.Descricao, &anexoSem, &anexoCom,
		&a.Rotulo, &a.RotuloCurto, &cativ, &nao, &iss, &beneficio, &inicio, &fim); err != nil {
		return AtividadeSimplesNacional{}, erroConsulta("ler atividade do Simples", err)
	}
	a.AnexoSemFatorR = textoNaoNulo(anexoSem)
	a.AnexoComFatorR = textoNaoNulo(anexoCom)
	a.CativSN = textoNaoNulo(cativ)
	a.NaoTributavel = nao != 0
	a.ISSNoSimples = iss != 0
	a.AdmiteBeneficioMunicipal = beneficio != 0
	a.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return a, nil
}

// AtividadeSimplesVinculadaAoTipoDFe indica vínculo vigente da atividade com o
// tpDoc na data (whitelist por atividade).
func (c *Catalogo) AtividadeSimplesVinculadaAoTipoDFe(ctx context.Context, atividadeID, tpDoc int64, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	var total int
	err := c.db.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM TIPO_DFE_ATIVIDADE_SIMPLES_NACIONAL t
		JOIN TIPO_DFE td ON td.TPDF_ID = t.TDAS_TPDF_ID
		WHERE t.TDAS_ATSN_ID = ?
		  AND td.TPDF_TIPO = ?
		  AND ? BETWEEN substr(t.TDAS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(t.TDAS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(td.TPDF_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(td.TPDF_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')`,
		atividadeID, tpDoc, data, data).Scan(&total)
	if err != nil {
		return false, erroConsulta("verificar vínculo da atividade com tpDoc", err)
	}
	return total > 0, nil
}

// ConsultarClassificacaoTributariaSimples busca a classificação tributária do
// grupo CBS vigente na data.
func (c *Catalogo) ConsultarClassificacaoTributariaSimples(ctx context.Context, codigo, data string) (ClassificacaoTributariaSimples, error) {
	if err := c.validarPronto(); err != nil {
		return ClassificacaoTributariaSimples{}, err
	}
	if err := validarData(data); err != nil {
		return ClassificacaoTributariaSimples{}, err
	}
	var t ClassificacaoTributariaSimples
	var inicio, fim string
	err := c.db.QueryRowContext(ctx, `
		SELECT ct.CLTR_ID, ct.CLTR_CD, ct.CLTR_DESCRICAO, COALESCE(ct.CLTR_TPRBSN, 0),
		       COALESCE(ct.CLTR_NOMENCLATURA, ''), substr(ct.CLTR_INICIO_VIGENCIA, 1, 10),
		       COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA, 1, 10), ''), '')
		FROM CLASSIFICACAO_TRIBUTARIA ct
		WHERE ct.CLTR_CD = ?
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ct.CLTR_SITR_ID IN (
		      SELECT tst.TRST_SITR_ID FROM TRIBUTO_SITUACAO_TRIBUTARIA tst WHERE tst.TRST_TBTO_ID = 2
		  )
		ORDER BY substr(ct.CLTR_INICIO_VIGENCIA, 1, 10) DESC
		LIMIT 1`, codigo, data).Scan(&t.ID, &t.Codigo, &t.Descricao, &t.TpRBSN, &t.Nomenclatura, &inicio, &fim)
	if errors.Is(err, sql.ErrNoRows) {
		return ClassificacaoTributariaSimples{}, ErrNaoEncontrado
	}
	if err != nil {
		return ClassificacaoTributariaSimples{}, erroConsulta("consultar classificação tributária do Simples", err)
	}
	t.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return t, nil
}

// ClassificacaoTributariaSimplesVinculadaAoTipoDFe indica vínculo vigente
// entre a classificação CBS e o tpDoc na data.
func (c *Catalogo) ClassificacaoTributariaSimplesVinculadaAoTipoDFe(ctx context.Context, codigo string, tpDoc int64, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	var total int
	err := c.db.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM TIPO_DFE_CLASSIFICACAO tdcl
		JOIN TIPO_DFE td ON td.TPDF_ID = tdcl.TDCL_TPDF_ID
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON ct.CLTR_ID = tdcl.TDCL_CLTR_ID
		WHERE ct.CLTR_CD = ?
		  AND td.TPDF_TIPO = ?
		  AND ct.CLTR_SITR_ID IN (
		      SELECT tst.TRST_SITR_ID FROM TRIBUTO_SITUACAO_TRIBUTARIA tst WHERE tst.TRST_TBTO_ID = 2
		  )
		  AND ? BETWEEN substr(tdcl.TDCL_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tdcl.TDCL_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(td.TPDF_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(td.TPDF_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')`,
		codigo, tpDoc, data, data).Scan(&total)
	if err != nil {
		return false, erroConsulta("verificar vínculo da classificação com tpDoc", err)
	}
	return total > 0, nil
}

// ClassificacaoTributariaSimplesNaoImplementada indica tratamento tributário
// vigente marcado como ainda não implementado na Calculadora.
func (c *Catalogo) ClassificacaoTributariaSimplesNaoImplementada(ctx context.Context, codigo, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	var total int
	err := c.db.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM TRATAMENTO_CLASSIFICACAO tc
		JOIN TRATAMENTO_TRIBUTARIO tt ON tt.TRTR_ID = tc.TRCL_TRTR_ID
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON ct.CLTR_ID = tc.TRCL_CLTR_ID
		WHERE ct.CLTR_CD = ?
		  AND tt.TRTR_IN_POSSUI_AJUSTE = 1
		  AND ct.CLTR_SITR_ID IN (
		      SELECT tst.TRST_SITR_ID FROM TRIBUTO_SITUACAO_TRIBUTARIA tst WHERE tst.TRST_TBTO_ID = 2
		  )
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(tc.TRCL_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tc.TRCL_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(tt.TRTR_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tt.TRTR_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')`,
		codigo, data, data, data).Scan(&total)
	if err != nil {
		return false, erroConsulta("verificar tratamento não implementado da classificação", err)
	}
	return total > 0, nil
}

// VinculoTpDocAtividade é um vínculo vigente entre atividade e tipo de
// documento fiscal.
type VinculoTpDocAtividade struct {
	AtividadeID int64
	TpDoc       int
}

// ListarVinculosTpDocVigentes devolve os vínculos vigentes na data entre
// atividades e tipos de documento fiscal.
func (c *Catalogo) ListarVinculosTpDocVigentes(ctx context.Context, data string) ([]VinculoTpDocAtividade, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT t.TDAS_ATSN_ID, td.TPDF_TIPO
		FROM TIPO_DFE_ATIVIDADE_SIMPLES_NACIONAL t
		JOIN TIPO_DFE td ON td.TPDF_ID = t.TDAS_TPDF_ID
		  AND ? BETWEEN substr(td.TPDF_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(td.TPDF_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		WHERE ? BETWEEN substr(t.TDAS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(t.TDAS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY t.TDAS_ATSN_ID ASC, td.TPDF_TIPO ASC`, data, data)
	if err != nil {
		return nil, erroConsulta("listar vínculos de atividades com tipos de DF-e", err)
	}
	defer rows.Close()
	out := make([]VinculoTpDocAtividade, 0)
	for rows.Next() {
		var v VinculoTpDocAtividade
		if err := rows.Scan(&v.AtividadeID, &v.TpDoc); err != nil {
			return nil, erroConsulta("ler vínculo de atividade com tipo de DF-e", err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer vínculos de atividades com tipos de DF-e", err)
	}
	return out, nil
}

// ContarTiposDfePorTipo conta linhas de TIPO_DFE com o TPDF_TIPO informado.
func (c *Catalogo) ContarTiposDfePorTipo(ctx context.Context, tipo int) (int, error) {
	if err := c.validarPronto(); err != nil {
		return 0, err
	}
	var total int
	if err := c.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM TIPO_DFE WHERE TPDF_TIPO = ?`, tipo).Scan(&total); err != nil {
		return 0, erroConsulta("contar tipos de DF-e por tipo", err)
	}
	return total, nil
}
