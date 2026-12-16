package catalogo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Constantes dos tributos oficiais do catálogo.
const (
	TributoIS     int64 = 1
	TributoCBS    int64 = 2
	TributoIBSUF  int64 = 3
	TributoIBSMun int64 = 4
)

// Vigencia é um intervalo inclusivo de datas ISO (AAAA-MM-DD).
type Vigencia struct {
	Inicio string `json:"inicio"`
	Fim    string `json:"fim,omitempty"`
}

// NCM é uma posição da Nomenclatura Comum do Mercosul.
type NCM struct {
	Codigo    string   `json:"codigo"`
	Descricao string   `json:"descricao"`
	Vigencia  Vigencia `json:"vigencia"`
}

// NBS é uma posição da Nomenclatura Brasileira de Serviços.
type NBS struct {
	Codigo    string   `json:"codigo"`
	Descricao string   `json:"descricao"`
	LC116     string   `json:"lc116,omitempty"`
	Vigencia  Vigencia `json:"vigencia"`
}

// ClassificacaoTributaria reúne a classificação tributária e o tratamento
// vigente associado.
type ClassificacaoTributaria struct {
	ID                       int64    `json:"id"`
	Codigo                   string   `json:"codigo"`
	Descricao                string   `json:"descricao"`
	MemoriaCalculo           string   `json:"memoriaCalculo"`
	CST                      string   `json:"cst"`
	CSTDescricao             string   `json:"cstDescricao"`
	TipoAliquota             string   `json:"tipoAliquota"`
	Nomenclatura             string   `json:"nomenclatura"`
	Anexo                    string   `json:"anexo,omitempty"`
	DataAtualizacao          string   `json:"dataAtualizacao,omitempty"`
	Vigencia                 Vigencia `json:"vigencia"`
	TratamentoID             int64    `json:"tratamentoId,omitempty"`
	Tratamento               string   `json:"tratamento,omitempty"`
	IncompativelComSuspensao bool     `json:"incompativelComSuspensao"`
	ExigeGrupoDesoneracao    bool     `json:"exigeGrupoDesoneracao"`
	PossuiReducao            bool     `json:"possuiReducao"`
}

// Reducao é um percentual de redução de alíquota por tributo.
type Reducao struct {
	TributoID    int64    `json:"tributoId"`
	TributoSigla string   `json:"tributoSigla"`
	Valor        string   `json:"valor"`
	Vigencia     Vigencia `json:"vigencia"`
}

// AliquotaReferencia é a alíquota de referência de um tributo na data.
type AliquotaReferencia struct {
	TributoID    int64    `json:"tributoId"`
	TributoNome  string   `json:"tributoNome"`
	TributoSigla string   `json:"tributoSigla"`
	Valor        string   `json:"valor"`
	Vigencia     Vigencia `json:"vigencia"`
}

// AliquotaPadrao combina a alíquota de referência com a alíquota padrão
// própria do ente, quando cadastrada.
type AliquotaPadrao struct {
	TributoID       int64    `json:"tributoId"`
	TributoSigla    string   `json:"tributoSigla"`
	ValorReferencia string   `json:"valorReferencia"`
	ValorProprio    *string  `json:"valorProprio,omitempty"`
	FormaAplicacao  string   `json:"formaAplicacao,omitempty"`
	VigenciaPropria Vigencia `json:"vigenciaPropria,omitempty"`
}

// AliquotaAdValorem é uma alíquota ad valorem (valor nil quando ainda não
// definido em lei, mas a incidência já consta do catálogo).
type AliquotaAdValorem struct {
	ID              int64    `json:"id"`
	Valor           *string  `json:"valor,omitempty"`
	TributoID       int64    `json:"tributoId"`
	ClassificacaoID *int64   `json:"classificacaoId,omitempty"`
	Vigencia        Vigencia `json:"vigencia"`
}

// AliquotaAdRem é uma alíquota ad rem por unidade de medida.
type AliquotaAdRem struct {
	ID              int64    `json:"id"`
	Valor           *string  `json:"valor,omitempty"`
	TributoID       int64    `json:"tributoId"`
	UnidadeMedidaID int64    `json:"unidadeMedidaId"`
	UnidadeSigla    string   `json:"unidadeSigla"`
	Vigencia        Vigencia `json:"vigencia"`
}

func validarData(data string) error {
	if data == "" {
		return fmt.Errorf("%w: data de referência é obrigatória (AAAA-MM-DD)", ErrEntradaInvalida)
	}
	d, err := time.Parse("2006-01-02", data)
	if err != nil || d.Format("2006-01-02") != data {
		return fmt.Errorf("%w: data %q deve estar no formato AAAA-MM-DD", ErrEntradaInvalida, data)
	}
	return nil
}

func validarCodigoNumerico(campo, valor string) (string, error) {
	valor = strings.TrimSpace(valor)
	if valor == "" {
		return "", fmt.Errorf("%w: %s é obrigatório", ErrEntradaInvalida, campo)
	}
	for _, r := range valor {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("%w: %s deve conter somente dígitos", ErrEntradaInvalida, campo)
		}
	}
	return valor, nil
}

func validarTributoID(id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: tributo id deve ser positivo", ErrEntradaInvalida)
	}
	return nil
}

func erroConsulta(operacao string, err error) error {
	return fmt.Errorf("%w: %s: %v", ErrBaseIndisponivel, operacao, err)
}

func textoNaoNulo(v sql.NullString) string {
	if v.Valid {
		return v.String
	}
	return ""
}

func textoPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func int64Ptr(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

// ConsultarNCM devolve o NCM exato vigente na data.
func (c *Catalogo) ConsultarNCM(ctx context.Context, codigo, data string) (NCM, error) {
	if err := c.validarPronto(); err != nil {
		return NCM{}, err
	}
	if err := validarData(data); err != nil {
		return NCM{}, err
	}
	codigo, err := validarCodigoNumerico("NCM", codigo)
	if err != nil {
		return NCM{}, err
	}
	var n NCM
	var inicio, fim string
	err = c.db.QueryRowContext(ctx, `
		SELECT NCM_CD, NCM_DESCRICAO, substr(NCM_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(NCM_FIM_VIGENCIA, 1, 10), ''), '')
		FROM NCM
		WHERE NCM_CD = ?
		  AND ? BETWEEN substr(NCM_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(NCM_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY substr(NCM_INICIO_VIGENCIA, 1, 10) DESC
		LIMIT 1`, codigo, data).Scan(&n.Codigo, &n.Descricao, &inicio, &fim)
	if errors.Is(err, sql.ErrNoRows) {
		return NCM{}, fmt.Errorf("%w: NCM %s não vigente em %s", ErrNaoEncontrado, codigo, data)
	}
	if err != nil {
		return NCM{}, erroConsulta("consultar NCM", err)
	}
	n.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return n, nil
}

// ExisteNCM indica se o NCM exato está vigente na data.
func (c *Catalogo) ExisteNCM(ctx context.Context, codigo, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	codigo, err := validarCodigoNumerico("NCM", codigo)
	if err != nil {
		return false, err
	}
	var existe int
	err = c.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM NCM
			WHERE NCM_CD = ?
			  AND ? BETWEEN substr(NCM_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(NCM_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		)`, codigo, data).Scan(&existe)
	if err != nil {
		return false, erroConsulta("verificar NCM", err)
	}
	return existe != 0, nil
}

// ListarNCM devolve todos os NCMs completos (8 dígitos) vigentes na data.
func (c *Catalogo) ListarNCM(ctx context.Context, data string) ([]NCM, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT NCM_CD, NCM_DESCRICAO, substr(NCM_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(NCM_FIM_VIGENCIA, 1, 10), ''), '')
		FROM NCM
		WHERE length(NCM_CD) = 8
		  AND ? BETWEEN substr(NCM_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(NCM_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY NCM_CD`, data)
	if err != nil {
		return nil, erroConsulta("listar NCM", err)
	}
	defer rows.Close()

	out := make([]NCM, 0)
	for rows.Next() {
		var n NCM
		var inicio, fim string
		if err := rows.Scan(&n.Codigo, &n.Descricao, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler NCM", err)
		}
		n.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer NCM", err)
	}
	return out, nil
}

// DescricaoNCM devolve a descrição do prefixo de tamanho limite do código
// informado, conforme a hierarquia oficial (capítulo, posição etc.).
func (c *Catalogo) DescricaoNCM(ctx context.Context, codigo string, limite int, data string) (string, error) {
	if err := c.validarPronto(); err != nil {
		return "", err
	}
	if err := validarData(data); err != nil {
		return "", err
	}
	codigo, err := validarCodigoNumerico("NCM", codigo)
	if err != nil {
		return "", err
	}
	if limite <= 0 || limite > len(codigo) {
		return "", fmt.Errorf("%w: limite deve estar entre 1 e %d", ErrEntradaInvalida, len(codigo))
	}
	var descricao string
	err = c.db.QueryRowContext(ctx, `
		SELECT NCM_DESCRICAO FROM NCM
		WHERE NCM_CD = ?
		  AND ? BETWEEN substr(NCM_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(NCM_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		LIMIT 1`, codigo[:limite], data).Scan(&descricao)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("%w: descrição de NCM %s não encontrada em %s", ErrNaoEncontrado, codigo[:limite], data)
	}
	if err != nil {
		return "", erroConsulta("consultar descrição de NCM", err)
	}
	return strings.Trim(descricao, " -"), nil
}

// ConsultarNBS devolve a NBS exata vigente na data.
func (c *Catalogo) ConsultarNBS(ctx context.Context, codigo, data string) (NBS, error) {
	if err := c.validarPronto(); err != nil {
		return NBS{}, err
	}
	if err := validarData(data); err != nil {
		return NBS{}, err
	}
	codigo, err := validarCodigoNumerico("NBS", codigo)
	if err != nil {
		return NBS{}, err
	}
	var n NBS
	var inicio, fim string
	var lc116 sql.NullString
	err = c.db.QueryRowContext(ctx, `
		SELECT NBS_CD, NBS_DESCRICAO, NBS_LC_116, substr(NBS_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(NBS_FIM_VIGENCIA, 1, 10), ''), '')
		FROM NBS
		WHERE NBS_CD = ?
		  AND ? BETWEEN substr(NBS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(NBS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY substr(NBS_INICIO_VIGENCIA, 1, 10) DESC
		LIMIT 1`, codigo, data).Scan(&n.Codigo, &n.Descricao, &lc116, &inicio, &fim)
	if errors.Is(err, sql.ErrNoRows) {
		return NBS{}, fmt.Errorf("%w: NBS %s não vigente em %s", ErrNaoEncontrado, codigo, data)
	}
	if err != nil {
		return NBS{}, erroConsulta("consultar NBS", err)
	}
	n.LC116 = textoNaoNulo(lc116)
	n.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return n, nil
}

// ExisteNBS indica se a NBS exata está vigente na data.
func (c *Catalogo) ExisteNBS(ctx context.Context, codigo, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	codigo, err := validarCodigoNumerico("NBS", codigo)
	if err != nil {
		return false, err
	}
	var existe int
	err = c.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM NBS
			WHERE NBS_CD = ?
			  AND ? BETWEEN substr(NBS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(NBS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		)`, codigo, data).Scan(&existe)
	if err != nil {
		return false, erroConsulta("verificar NBS", err)
	}
	return existe != 0, nil
}

// ListarNBS devolve todas as NBS completas (9 dígitos) vigentes na data.
func (c *Catalogo) ListarNBS(ctx context.Context, data string) ([]NBS, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT NBS_CD, NBS_DESCRICAO, NBS_LC_116, substr(NBS_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(NBS_FIM_VIGENCIA, 1, 10), ''), '')
		FROM NBS
		WHERE length(NBS_CD) = 9
		  AND ? BETWEEN substr(NBS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(NBS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY NBS_CD`, data)
	if err != nil {
		return nil, erroConsulta("listar NBS", err)
	}
	defer rows.Close()

	out := make([]NBS, 0)
	for rows.Next() {
		var n NBS
		var inicio, fim string
		var lc116 sql.NullString
		if err := rows.Scan(&n.Codigo, &n.Descricao, &lc116, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler NBS", err)
		}
		n.LC116 = textoNaoNulo(lc116)
		n.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer NBS", err)
	}
	return out, nil
}

func (c *Catalogo) existeBooleano(ctx context.Context, operacao, query string, args ...any) (bool, error) {
	var existe int
	if err := c.db.QueryRowContext(ctx, query, args...).Scan(&existe); err != nil {
		return false, erroConsulta(operacao, err)
	}
	return existe != 0, nil
}

// NCMAplicavel valida se o NCM pode ser usado com a classificação na data,
// reproduzindo a tabela-verdade do anexo oficial: vínculo vigente cobrindo o
// NCM, rejeitando quando uma exceção vigente cobre o NCM e não há outro vínculo
// vigente livre de exceção para a mesma classificação.
func (c *Catalogo) NCMAplicavel(ctx context.Context, ncm string, classificacaoID int64, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	var err error
	ncm, err = validarCodigoNumerico("NCM", ncm)
	if err != nil {
		return false, err
	}
	if classificacaoID <= 0 {
		return false, fmt.Errorf("%w: classificação id deve ser positivo", ErrEntradaInvalida)
	}

	temVinculo, err := c.existeBooleano(ctx, "verificar vínculo NCM", `
		SELECT EXISTS (
			SELECT 1 FROM NCM_APLICAVEL n
			WHERE n.NCMA_NCM_CD = substr(?, 1, length(n.NCMA_NCM_CD))
			  AND n.NCMA_CLTR_ID = ?
			  AND ? BETWEEN substr(n.NCMA_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(n.NCMA_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		)`, ncm, classificacaoID, data)
	if err != nil || !temVinculo {
		return false, err
	}

	temExcecao, err := c.existeBooleano(ctx, "verificar exceção NCM", `
		SELECT EXISTS (
			SELECT 1 FROM EXCECAO_NCM_APLICAVEL e
			JOIN NCM_APLICAVEL n ON n.NCMA_ID = e.ENCM_NCMA_ID
			WHERE n.NCMA_NCM_CD = substr(?, 1, length(n.NCMA_NCM_CD))
			  AND e.ENCM_NCM_CD = substr(?, 1, length(e.ENCM_NCM_CD))
			  AND n.NCMA_CLTR_ID = ?
			  AND ? BETWEEN substr(e.ENCM_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.ENCM_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		)`, ncm, ncm, classificacaoID, data)
	if err != nil || !temExcecao {
		return temVinculo, err
	}

	temVinculoLivre, err := c.existeBooleano(ctx, "verificar vínculo NCM livre de exceção", `
		SELECT EXISTS (
			SELECT 1 FROM NCM_APLICAVEL n
			LEFT JOIN EXCECAO_NCM_APLICAVEL e ON e.ENCM_NCMA_ID = n.NCMA_ID
			WHERE n.NCMA_NCM_CD = substr(?, 1, length(n.NCMA_NCM_CD))
			  AND n.NCMA_CLTR_ID = ?
			  AND ? BETWEEN substr(n.NCMA_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(n.NCMA_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
			  AND (e.ENCM_ID IS NULL OR NOT (? BETWEEN substr(e.ENCM_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.ENCM_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')))
		)`, ncm, classificacaoID, data, data)
	if err != nil {
		return false, err
	}
	return temVinculoLivre, nil
}

// NBSAplicavel valida se a NBS pode ser usada com a classificação na data,
// com a mesma tabela-verdade aplicada às exceções de NBS.
func (c *Catalogo) NBSAplicavel(ctx context.Context, nbs string, classificacaoID int64, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	var err error
	nbs, err = validarCodigoNumerico("NBS", nbs)
	if err != nil {
		return false, err
	}
	if classificacaoID <= 0 {
		return false, fmt.Errorf("%w: classificação id deve ser positivo", ErrEntradaInvalida)
	}

	temVinculo, err := c.existeBooleano(ctx, "verificar vínculo NBS", `
		SELECT EXISTS (
			SELECT 1 FROM NBS_APLICAVEL n
			WHERE n.NBSA_NBS_CD = substr(?, 1, length(n.NBSA_NBS_CD))
			  AND n.NBSA_CLTR_ID = ?
			  AND ? BETWEEN substr(n.NBSA_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(n.NBSA_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		)`, nbs, classificacaoID, data)
	if err != nil || !temVinculo {
		return false, err
	}

	temExcecao, err := c.existeBooleano(ctx, "verificar exceção NBS", `
		SELECT EXISTS (
			SELECT 1 FROM EXCECAO_NBS_APLICAVEL e
			JOIN NBS_APLICAVEL n ON n.NBSA_ID = e.ENBS_NBSA_ID
			WHERE n.NBSA_NBS_CD = substr(?, 1, length(n.NBSA_NBS_CD))
			  AND e.ENBS_NBS_CD = substr(?, 1, length(e.ENBS_NBS_CD))
			  AND n.NBSA_CLTR_ID = ?
			  AND ? BETWEEN substr(e.ENBS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.ENBS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		)`, nbs, nbs, classificacaoID, data)
	if err != nil || !temExcecao {
		return temVinculo, err
	}

	temVinculoLivre, err := c.existeBooleano(ctx, "verificar vínculo NBS livre de exceção", `
		SELECT EXISTS (
			SELECT 1 FROM NBS_APLICAVEL n
			LEFT JOIN EXCECAO_NBS_APLICAVEL e ON e.ENBS_NBSA_ID = n.NBSA_ID
			WHERE n.NBSA_NBS_CD = substr(?, 1, length(n.NBSA_NBS_CD))
			  AND n.NBSA_CLTR_ID = ?
			  AND ? BETWEEN substr(n.NBSA_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(n.NBSA_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
			  AND (e.ENBS_ID IS NULL OR NOT (? BETWEEN substr(e.ENBS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.ENBS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')))
		)`, nbs, classificacaoID, data, data)
	if err != nil {
		return false, err
	}
	return temVinculoLivre, nil
}

const selectClassificacao = `
SELECT ct.CLTR_ID, ct.CLTR_CD, ct.CLTR_DESCRICAO, ct.CLTR_MEMORIA_CALCULO,
       st.SITR_CD, st.SITR_DESCRICAO, ct.CLTR_TIPO_ALIQUOTA,
       COALESCE(ct.CLTR_NOMENCLATURA, ''), COALESCE(ct.CLTR_ANEXO, ''),
       COALESCE(ct.CLTR_DATA_ATUALIZACAO, ''), substr(ct.CLTR_INICIO_VIGENCIA, 1, 10),
       COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA, 1, 10), ''), ''),
       COALESCE(tt.TRTR_ID, 0), COALESCE(tt.TRTR_DESCRICAO, ''),
       COALESCE(tt.TRTR_IN_INCOMPATIVEL_COM_SUSPENSAO, 0),
       COALESCE(tt.TRTR_IN_EXIGE_GRUPO_DESONERACAO, 0),
       COALESCE(tt.TRTR_IN_POSSUI_PERCENTUAL_REDUCAO, 0)
FROM CLASSIFICACAO_TRIBUTARIA ct
JOIN SITUACAO_TRIBUTARIA st ON st.SITR_ID = ct.CLTR_SITR_ID
LEFT JOIN TRATAMENTO_TRIBUTARIO tt
       ON tt.TRTR_ID = (
           SELECT tc.TRCL_TRTR_ID
           FROM TRATAMENTO_CLASSIFICACAO tc
           WHERE tc.TRCL_CLTR_ID = ct.CLTR_ID
             AND ? BETWEEN substr(tc.TRCL_INICIO_VIGENCIA, 1, 10)
                       AND COALESCE(NULLIF(substr(tc.TRCL_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
           ORDER BY tc.TRCL_ID DESC
           LIMIT 1
       )
      AND ? BETWEEN substr(tt.TRTR_INICIO_VIGENCIA, 1, 10)
                AND COALESCE(NULLIF(substr(tt.TRTR_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
WHERE ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA, 1, 10)
            AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
  AND ? BETWEEN substr(st.SITR_INICIO_VIGENCIA, 1, 10)
            AND COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
`

const filtroClassificacaoTributo = `
  AND EXISTS (
      SELECT 1
      FROM TRIBUTO_SITUACAO_TRIBUTARIA tst
      JOIN TRIBUTO tb ON tb.TBTO_ID = tst.TRST_TBTO_ID
      WHERE tst.TRST_SITR_ID = st.SITR_ID
        AND tb.TBTO_ID = ?
        AND ? BETWEEN substr(tst.TRST_INICIO_VIGENCIA, 1, 10)
                  AND COALESCE(NULLIF(substr(tst.TRST_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
        AND ? BETWEEN substr(tb.TBTO_INICIO_VIGENCIA, 1, 10)
                  AND COALESCE(NULLIF(substr(tb.TBTO_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
  )`

func (c *Catalogo) consultarClassificacoes(ctx context.Context, data, filtro, ordem string, argsFiltro ...any) ([]ClassificacaoTributaria, error) {
	args := make([]any, 0, 4+len(argsFiltro))
	args = append(args, data, data, data, data)
	args = append(args, argsFiltro...)
	rows, err := c.db.QueryContext(ctx, selectClassificacao+filtro+` ORDER BY `+ordem, args...)
	if err != nil {
		return nil, erroConsulta("consultar classificações", err)
	}
	defer rows.Close()

	out := make([]ClassificacaoTributaria, 0)
	for rows.Next() {
		var cl ClassificacaoTributaria
		var inicio, fim string
		var incompat, exige, possui int
		if err := rows.Scan(
			&cl.ID, &cl.Codigo, &cl.Descricao, &cl.MemoriaCalculo,
			&cl.CST, &cl.CSTDescricao, &cl.TipoAliquota,
			&cl.Nomenclatura, &cl.Anexo, &cl.DataAtualizacao,
			&inicio, &fim,
			&cl.TratamentoID, &cl.Tratamento,
			&incompat, &exige, &possui,
		); err != nil {
			return nil, erroConsulta("ler classificação tributária", err)
		}
		cl.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		cl.IncompativelComSuspensao = incompat != 0
		cl.ExigeGrupoDesoneracao = exige != 0
		cl.PossuiReducao = possui != 0
		out = append(out, cl)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer classificações", err)
	}
	return out, nil
}

// ConsultarClassificacao devolve a classificação pelo código, para o tributo e
// data informados.
func (c *Catalogo) ConsultarClassificacao(ctx context.Context, codigo string, tributoID int64, data string) (ClassificacaoTributaria, error) {
	if err := c.validarPronto(); err != nil {
		return ClassificacaoTributaria{}, err
	}
	if err := validarData(data); err != nil {
		return ClassificacaoTributaria{}, err
	}
	var err error
	codigo, err = validarCodigoNumerico("código da classificação tributária", codigo)
	if err != nil {
		return ClassificacaoTributaria{}, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return ClassificacaoTributaria{}, err
	}
	filtro := ` AND ct.CLTR_CD = ?` + filtroClassificacaoTributo
	itens, err := c.consultarClassificacoes(ctx, data, filtro, `ct.CLTR_ID DESC LIMIT 1`,
		codigo, tributoID, data, data)
	if err != nil {
		return ClassificacaoTributaria{}, err
	}
	if len(itens) == 0 {
		return ClassificacaoTributaria{}, fmt.Errorf("%w: classificação %s (tributo %d) não vigente em %s",
			ErrNaoEncontrado, codigo, tributoID, data)
	}
	return itens[0], nil
}

// ListarClassificacoes devolve todas as classificações vigentes na data.
func (c *Catalogo) ListarClassificacoes(ctx context.Context, data string) ([]ClassificacaoTributaria, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	return c.consultarClassificacoes(ctx, data, "", `ct.CLTR_CD, ct.CLTR_ID`)
}

// ListarClassificacoesPorTributo devolve as classificações vigentes vinculadas
// ao tributo informado na data.
func (c *Catalogo) ListarClassificacoesPorTributo(ctx context.Context, tributoID int64, data string) ([]ClassificacaoTributaria, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return nil, err
	}
	return c.consultarClassificacoes(ctx, data, filtroClassificacaoTributo, `ct.CLTR_CD, ct.CLTR_ID`,
		tributoID, data, data)
}

func (c *Catalogo) classificacoesVinculadas(ctx context.Context, data, queryCandidatos, campo string, argsCandidatos []any) ([]ClassificacaoTributaria, error) {
	rows, err := c.db.QueryContext(ctx, queryCandidatos, argsCandidatos...)
	if err != nil {
		return nil, erroConsulta("listar candidatos de classificação", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, erroConsulta("ler candidato de classificação", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer candidatos de classificação", err)
	}

	out := make([]ClassificacaoTributaria, 0, len(ids))
	for _, id := range ids {
		aplicavel, err := c.validarAplicavel(ctx, campo, id, argsCandidatos[0].(string), data)
		if err != nil {
			return nil, err
		}
		if !aplicavel {
			continue
		}
		itens, err := c.consultarClassificacoes(ctx, data, ` AND ct.CLTR_ID = ?`, `ct.CLTR_ID LIMIT 1`, id)
		if err != nil {
			return nil, err
		}
		if len(itens) > 0 {
			out = append(out, itens[0])
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Codigo != out[j].Codigo {
			return out[i].Codigo < out[j].Codigo
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (c *Catalogo) validarAplicavel(ctx context.Context, campo string, classificacaoID int64, codigo, data string) (bool, error) {
	switch campo {
	case "NCM":
		return c.NCMAplicavel(ctx, codigo, classificacaoID, data)
	case "NBS":
		return c.NBSAplicavel(ctx, codigo, classificacaoID, data)
	default:
		return false, fmt.Errorf("%w: campo de aplicabilidade desconhecido", ErrEntradaInvalida)
	}
}

// ClassificacoesPorNCM lista as classificações vigentes aplicáveis ao NCM na
// data, considerando prefixos de NCM_APLICAVEL e exceções vigentes.
func (c *Catalogo) ClassificacoesPorNCM(ctx context.Context, ncm, data string) ([]ClassificacaoTributaria, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	var err error
	ncm, err = validarCodigoNumerico("NCM", ncm)
	if err != nil {
		return nil, err
	}
	query := `
		SELECT DISTINCT ct.CLTR_ID
		FROM NCM_APLICAVEL n
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON ct.CLTR_ID = n.NCMA_CLTR_ID
		WHERE n.NCMA_NCM_CD = substr(?, 1, length(n.NCMA_NCM_CD))
		  AND ? BETWEEN substr(n.NCMA_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(n.NCMA_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
		ORDER BY ct.CLTR_ID`
	return c.classificacoesVinculadas(ctx, data, query, "NCM", []any{ncm, data, data})
}

// ClassificacoesPorNBS lista as classificações vigentes aplicáveis à NBS na
// data, considerando prefixos de NBS_APLICAVEL e exceções vigentes.
func (c *Catalogo) ClassificacoesPorNBS(ctx context.Context, nbs, data string) ([]ClassificacaoTributaria, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	var err error
	nbs, err = validarCodigoNumerico("NBS", nbs)
	if err != nil {
		return nil, err
	}
	query := `
		SELECT DISTINCT ct.CLTR_ID
		FROM NBS_APLICAVEL n
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON ct.CLTR_ID = n.NBSA_CLTR_ID
		WHERE n.NBSA_NBS_CD = substr(?, 1, length(n.NBSA_NBS_CD))
		  AND ? BETWEEN substr(n.NBSA_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(n.NBSA_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
		ORDER BY ct.CLTR_ID`
	return c.classificacoesVinculadas(ctx, data, query, "NBS", []any{nbs, data, data})
}

// ReducoesClassificacao lista os percentuais de redução vigentes da
// classificação na data.
func (c *Catalogo) ReducoesClassificacao(ctx context.Context, classificacaoID int64, data string) ([]Reducao, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	if classificacaoID <= 0 {
		return nil, fmt.Errorf("%w: classificação id deve ser positivo", ErrEntradaInvalida)
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT p.PERE_TBTO_ID, tb.TBTO_SIGLA, CAST(p.PERE_VALOR AS TEXT),
		       substr(p.PERE_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(p.PERE_FIM_VIGENCIA, 1, 10), ''), '')
		FROM PERCENTUAL_REDUCAO p
		JOIN TRIBUTO tb ON tb.TBTO_ID = p.PERE_TBTO_ID
		WHERE p.PERE_CLTR_ID = ?
		  AND ? BETWEEN substr(p.PERE_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(p.PERE_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(tb.TBTO_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(tb.TBTO_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY tb.TBTO_SIGLA`, classificacaoID, data, data)
	if err != nil {
		return nil, erroConsulta("consultar reduções", err)
	}
	defer rows.Close()

	out := make([]Reducao, 0)
	for rows.Next() {
		var r Reducao
		var inicio, fim string
		if err := rows.Scan(&r.TributoID, &r.TributoSigla, &r.Valor, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler redução", err)
		}
		r.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer reduções", err)
	}
	return out, nil
}

func scanAliquotaReferencia(rows *sql.Rows) ([]AliquotaReferencia, error) {
	out := make([]AliquotaReferencia, 0)
	for rows.Next() {
		var a AliquotaReferencia
		var inicio, fim string
		if err := rows.Scan(&a.TributoID, &a.TributoNome, &a.TributoSigla, &a.Valor, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler alíquota de referência", err)
		}
		a.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer alíquotas de referência", err)
	}
	return out, nil
}

// ConsultarAliquotaReferencia devolve a alíquota de referência vigente do
// tributo na data.
func (c *Catalogo) ConsultarAliquotaReferencia(ctx context.Context, tributoID int64, data string) (AliquotaReferencia, error) {
	if err := c.validarPronto(); err != nil {
		return AliquotaReferencia{}, err
	}
	if err := validarData(data); err != nil {
		return AliquotaReferencia{}, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return AliquotaReferencia{}, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT a.ALRE_TBTO_ID, t.TBTO_NOME, t.TBTO_SIGLA, CAST(a.ALRE_VALOR AS TEXT),
		       substr(a.ALRE_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(a.ALRE_FIM_VIGENCIA, 1, 10), ''), '')
		FROM ALIQUOTA_REFERENCIA a
		JOIN TRIBUTO t ON t.TBTO_ID = a.ALRE_TBTO_ID
		WHERE a.ALRE_TBTO_ID = ?
		  AND ? BETWEEN substr(a.ALRE_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(a.ALRE_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(t.TBTO_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(t.TBTO_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY substr(a.ALRE_INICIO_VIGENCIA, 1, 10) DESC, a.ALRE_ID DESC
		LIMIT 1`, tributoID, data, data)
	if err != nil {
		return AliquotaReferencia{}, erroConsulta("consultar alíquota de referência", err)
	}
	defer rows.Close()
	itens, err := scanAliquotaReferencia(rows)
	if err != nil {
		return AliquotaReferencia{}, err
	}
	if len(itens) == 0 {
		return AliquotaReferencia{}, fmt.Errorf("%w: alíquota de referência do tributo %d não vigente em %s",
			ErrNaoEncontrado, tributoID, data)
	}
	return itens[0], nil
}

// ListarAliquotasReferencia devolve as alíquotas de referência vigentes na
// data.
func (c *Catalogo) ListarAliquotasReferencia(ctx context.Context, data string) ([]AliquotaReferencia, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT a.ALRE_TBTO_ID, t.TBTO_NOME, t.TBTO_SIGLA, CAST(a.ALRE_VALOR AS TEXT),
		       substr(a.ALRE_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(a.ALRE_FIM_VIGENCIA, 1, 10), ''), '')
		FROM ALIQUOTA_REFERENCIA a
		JOIN TRIBUTO t ON t.TBTO_ID = a.ALRE_TBTO_ID
		WHERE ? BETWEEN substr(a.ALRE_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(a.ALRE_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(t.TBTO_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(t.TBTO_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY t.TBTO_SIGLA`, data, data)
	if err != nil {
		return nil, erroConsulta("listar alíquotas de referência", err)
	}
	defer rows.Close()
	return scanAliquotaReferencia(rows)
}

// ConsultarAliquotaPadrao devolve a alíquota de referência e a alíquota padrão
// própria do ente (UF/município; zero significa não informado) na data.
func (c *Catalogo) ConsultarAliquotaPadrao(ctx context.Context, tributoID, ufCodigo, municipioCodigo int64, data string) (AliquotaPadrao, error) {
	if err := c.validarPronto(); err != nil {
		return AliquotaPadrao{}, err
	}
	if err := validarData(data); err != nil {
		return AliquotaPadrao{}, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return AliquotaPadrao{}, err
	}
	if ufCodigo < 0 || municipioCodigo < 0 {
		return AliquotaPadrao{}, fmt.Errorf("%w: códigos de UF/município não podem ser negativos", ErrEntradaInvalida)
	}
	var a AliquotaPadrao
	var valorProprio sql.NullString
	var inicioPropria, fimPropria string
	err := c.db.QueryRowContext(ctx, `
		SELECT t.TBTO_ID, t.TBTO_SIGLA, CAST(r.ALRE_VALOR AS TEXT),
		       CASE WHEN p.ALPA_ID IS NULL THEN NULL ELSE CAST(p.ALPA_VALOR AS TEXT) END,
		       COALESCE(p.ALPA_FORMA_APLICACAO, ''),
		       COALESCE(substr(p.ALPA_INICIO_VIGENCIA, 1, 10), ''),
		       COALESCE(NULLIF(substr(p.ALPA_FIM_VIGENCIA, 1, 10), ''), '')
		FROM ALIQUOTA_REFERENCIA r
		JOIN TRIBUTO t ON t.TBTO_ID = r.ALRE_TBTO_ID
		LEFT JOIN ALIQUOTA_PADRAO p
		       ON p.ALPA_ALRE_ID = r.ALRE_ID
		      AND ((? = 0 AND p.ALPA_UF_CD IS NULL) OR p.ALPA_UF_CD = ?)
		      AND ((? = 0 AND p.ALPA_MUNI_CD IS NULL) OR p.ALPA_MUNI_CD = ?)
		      AND ? BETWEEN substr(p.ALPA_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(p.ALPA_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		WHERE r.ALRE_TBTO_ID = ?
		  AND ? BETWEEN substr(r.ALRE_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(r.ALRE_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(t.TBTO_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(t.TBTO_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY p.ALPA_ID DESC
		LIMIT 1`, ufCodigo, ufCodigo, municipioCodigo, municipioCodigo, data, tributoID, data, data).
		Scan(&a.TributoID, &a.TributoSigla, &a.ValorReferencia, &valorProprio,
			&a.FormaAplicacao, &inicioPropria, &fimPropria)
	if errors.Is(err, sql.ErrNoRows) {
		return AliquotaPadrao{}, fmt.Errorf("%w: alíquota do tributo %d não vigente em %s", ErrNaoEncontrado, tributoID, data)
	}
	if err != nil {
		return AliquotaPadrao{}, erroConsulta("consultar alíquota padrão", err)
	}
	a.ValorProprio = textoPtr(valorProprio)
	if inicioPropria != "" {
		a.VigenciaPropria = Vigencia{Inicio: inicioPropria, Fim: fimPropria}
	}
	return a, nil
}

func scanAliquotaAdValorem(row *sql.Row) (AliquotaAdValorem, error) {
	var a AliquotaAdValorem
	var valor sql.NullString
	var cltrID sql.NullInt64
	var inicio, fim string
	err := row.Scan(&a.ID, &valor, &a.TributoID, &cltrID, &inicio, &fim)
	if err != nil {
		return AliquotaAdValorem{}, err
	}
	a.Valor = textoPtr(valor)
	a.ClassificacaoID = int64Ptr(cltrID)
	a.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return a, nil
}

// ConsultarAliquotaAdValoremProduto devolve a alíquota ad valorem vigente do
// tributo para o NCM, considerando prefixos e exceções oficiais.
func (c *Catalogo) ConsultarAliquotaAdValoremProduto(ctx context.Context, ncm string, tributoID int64, data string) (AliquotaAdValorem, error) {
	if err := c.validarPronto(); err != nil {
		return AliquotaAdValorem{}, err
	}
	if err := validarData(data); err != nil {
		return AliquotaAdValorem{}, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return AliquotaAdValorem{}, err
	}
	var err error
	ncm, err = validarCodigoNumerico("NCM", ncm)
	if err != nil {
		return AliquotaAdValorem{}, err
	}
	row := c.db.QueryRowContext(ctx, `
		SELECT a.AADV_ID,
		       CASE WHEN a.AADV_VALOR IS NULL THEN NULL ELSE CAST(a.AADV_VALOR AS TEXT) END,
		       a.AADV_TBTO_ID, a.AADV_CLTR_ID, substr(a.AADV_INICIO_VIGENCIA, 1, 10),
		       COALESCE(NULLIF(substr(a.AADV_FIM_VIGENCIA, 1, 10), ''), '')
		FROM ALIQUOTA_AD_VALOREM_PRODUTO ap
		JOIN ALIQUOTA_AD_VALOREM a ON a.AADV_ID = ap.AAVP_AADV_ID
		WHERE EXISTS (SELECT 1 FROM NCM n WHERE n.NCM_CD = ?)
		  AND ap.AAVP_NCM_CD = substr(?, 1, length(ap.AAVP_NCM_CD))
		  AND a.AADV_TBTO_ID = ?
		  AND ? BETWEEN substr(ap.AAVP_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(ap.AAVP_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(a.AADV_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(a.AADV_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND NOT EXISTS (
		      SELECT 1 FROM EXCECAO_AD_VALOREM_PRODUTO e
		      WHERE e.EAVP_NCM_CD = substr(?, 1, length(e.EAVP_NCM_CD))
		        AND e.EAVP_AAVP_ID = ap.AAVP_ID
		        AND ? BETWEEN substr(e.EAVP_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.EAVP_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM EXCECAO_AD_VALOREM_PRODUTO e
		      WHERE e.EAVP_NCM_CD = substr(ap.AAVP_NCM_CD, 1, length(e.EAVP_NCM_CD))
		        AND e.EAVP_AAVP_ID = ap.AAVP_ID
		        AND ? BETWEEN substr(e.EAVP_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.EAVP_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  )
		ORDER BY length(ap.AAVP_NCM_CD) DESC
		LIMIT 1`, ncm, ncm, tributoID, data, data, ncm, data, data)
	a, err := scanAliquotaAdValorem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return AliquotaAdValorem{}, fmt.Errorf("%w: alíquota ad valorem de produto para NCM %s não vigente em %s",
			ErrNaoEncontrado, ncm, data)
	}
	if err != nil {
		return AliquotaAdValorem{}, erroConsulta("consultar alíquota ad valorem de produto", err)
	}
	return a, nil
}

// ConsultarAliquotaAdValoremServico devolve a alíquota ad valorem vigente do
// tributo para a NBS; classificacaoID zero não filtra por classificação.
func (c *Catalogo) ConsultarAliquotaAdValoremServico(ctx context.Context, nbs string, tributoID, classificacaoID int64, data string) (AliquotaAdValorem, error) {
	if err := c.validarPronto(); err != nil {
		return AliquotaAdValorem{}, err
	}
	if err := validarData(data); err != nil {
		return AliquotaAdValorem{}, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return AliquotaAdValorem{}, err
	}
	if classificacaoID < 0 {
		return AliquotaAdValorem{}, fmt.Errorf("%w: classificação id não pode ser negativo", ErrEntradaInvalida)
	}
	var err error
	nbs, err = validarCodigoNumerico("NBS", nbs)
	if err != nil {
		return AliquotaAdValorem{}, err
	}
	row := c.db.QueryRowContext(ctx, `
		SELECT a.AADV_ID,
		       CASE WHEN a.AADV_VALOR IS NULL THEN NULL ELSE CAST(a.AADV_VALOR AS TEXT) END,
		       a.AADV_TBTO_ID, a.AADV_CLTR_ID, substr(a.AADV_INICIO_VIGENCIA, 1, 10),
		       COALESCE(NULLIF(substr(a.AADV_FIM_VIGENCIA, 1, 10), ''), '')
		FROM ALIQUOTA_AD_VALOREM_SERVICO asv
		JOIN ALIQUOTA_AD_VALOREM a ON a.AADV_ID = asv.AAVS_AADV_ID
		WHERE EXISTS (SELECT 1 FROM NBS n WHERE n.NBS_CD = ?)
		  AND asv.AAVS_NBS_CD = substr(?, 1, length(asv.AAVS_NBS_CD))
		  AND a.AADV_TBTO_ID = ?
		  AND (? = 0 OR a.AADV_CLTR_ID = ?)
		  AND ? BETWEEN substr(asv.AAVS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(asv.AAVS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(a.AADV_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(a.AADV_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND NOT EXISTS (
		      SELECT 1 FROM EXCECAO_AD_VALOREM_SERVICO e
		      WHERE e.EAVS_NBS_CD = substr(?, 1, length(e.EAVS_NBS_CD))
		        AND e.EAVS_AAVS_ID = asv.AAVS_ID
		        AND ? BETWEEN substr(e.EAVS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.EAVS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM EXCECAO_AD_VALOREM_SERVICO e
		      WHERE e.EAVS_NBS_CD = substr(asv.AAVS_NBS_CD, 1, length(e.EAVS_NBS_CD))
		        AND e.EAVS_AAVS_ID = asv.AAVS_ID
		        AND ? BETWEEN substr(e.EAVS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.EAVS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  )
		ORDER BY length(asv.AAVS_NBS_CD) DESC
		LIMIT 1`, nbs, nbs, tributoID, classificacaoID, classificacaoID, data, data, nbs, data, data)
	a, err := scanAliquotaAdValorem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return AliquotaAdValorem{}, fmt.Errorf("%w: alíquota ad valorem de serviço para NBS %s não vigente em %s",
			ErrNaoEncontrado, nbs, data)
	}
	if err != nil {
		return AliquotaAdValorem{}, erroConsulta("consultar alíquota ad valorem de serviço", err)
	}
	return a, nil
}

// ConsultarAliquotaAdValoremPorClassificacao devolve a alíquota ad valorem
// fixa vinculada diretamente à classificação tributária.
func (c *Catalogo) ConsultarAliquotaAdValoremPorClassificacao(ctx context.Context, tributoID, classificacaoID int64, data string) (AliquotaAdValorem, error) {
	if err := c.validarPronto(); err != nil {
		return AliquotaAdValorem{}, err
	}
	if err := validarData(data); err != nil {
		return AliquotaAdValorem{}, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return AliquotaAdValorem{}, err
	}
	if classificacaoID <= 0 {
		return AliquotaAdValorem{}, fmt.Errorf("%w: classificação id deve ser positivo", ErrEntradaInvalida)
	}
	row := c.db.QueryRowContext(ctx, `
		SELECT AADV_ID,
		       CASE WHEN AADV_VALOR IS NULL THEN NULL ELSE CAST(AADV_VALOR AS TEXT) END,
		       AADV_TBTO_ID, AADV_CLTR_ID, substr(AADV_INICIO_VIGENCIA, 1, 10),
		       COALESCE(NULLIF(substr(AADV_FIM_VIGENCIA, 1, 10), ''), '')
		FROM ALIQUOTA_AD_VALOREM
		WHERE AADV_TBTO_ID = ?
		  AND AADV_CLTR_ID = ?
		  AND ? BETWEEN substr(AADV_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(AADV_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY AADV_ID DESC
		LIMIT 1`, tributoID, classificacaoID, data)
	a, err := scanAliquotaAdValorem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return AliquotaAdValorem{}, fmt.Errorf("%w: alíquota ad valorem da classificação %d (tributo %d) não vigente em %s",
			ErrNaoEncontrado, classificacaoID, tributoID, data)
	}
	if err != nil {
		return AliquotaAdValorem{}, erroConsulta("consultar alíquota ad valorem por classificação", err)
	}
	return a, nil
}

func scanAliquotaAdRem(row *sql.Row) (AliquotaAdRem, error) {
	var a AliquotaAdRem
	var valor sql.NullString
	var inicio, fim string
	if err := row.Scan(&a.ID, &valor, &a.TributoID, &a.UnidadeMedidaID, &a.UnidadeSigla, &inicio, &fim); err != nil {
		return AliquotaAdRem{}, err
	}
	a.Valor = textoPtr(valor)
	a.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return a, nil
}

// ConsultarAliquotaAdRemProduto devolve a alíquota ad rem vigente do tributo
// para o NCM.
func (c *Catalogo) ConsultarAliquotaAdRemProduto(ctx context.Context, ncm string, tributoID int64, data string) (AliquotaAdRem, error) {
	if err := c.validarPronto(); err != nil {
		return AliquotaAdRem{}, err
	}
	if err := validarData(data); err != nil {
		return AliquotaAdRem{}, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return AliquotaAdRem{}, err
	}
	var err error
	ncm, err = validarCodigoNumerico("NCM", ncm)
	if err != nil {
		return AliquotaAdRem{}, err
	}
	row := c.db.QueryRowContext(ctx, `
		SELECT a.AARE_ID,
		       CASE WHEN a.AARE_VALOR IS NULL THEN NULL ELSE CAST(a.AARE_VALOR AS TEXT) END,
		       a.AARE_TBTO_ID, a.AARE_UNMD_ID, u.UNMD_SIGLA,
		       substr(a.AARE_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(a.AARE_FIM_VIGENCIA, 1, 10), ''), '')
		FROM ALIQUOTA_AD_REM_PRODUTO ap
		JOIN ALIQUOTA_AD_REM a ON a.AARE_ID = ap.AARP_AARE_ID
		JOIN UNIDADE_MEDIDA u ON u.UNMD_ID = a.AARE_UNMD_ID
		WHERE EXISTS (SELECT 1 FROM NCM n WHERE n.NCM_CD = ?)
		  AND ap.AARP_NCM_CD = substr(?, 1, length(ap.AARP_NCM_CD))
		  AND a.AARE_TBTO_ID = ?
		  AND ? BETWEEN substr(ap.AARP_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(ap.AARP_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(a.AARE_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(a.AARE_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND NOT EXISTS (
		      SELECT 1 FROM EXCECAO_AD_REM_PRODUTO e
		      WHERE e.EARP_NCM_CD = substr(?, 1, length(e.EARP_NCM_CD))
		        AND e.EARP_AARP_ID = ap.AARP_ID
		        AND ? BETWEEN substr(e.EARP_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.EARP_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM EXCECAO_AD_REM_PRODUTO e
		      WHERE e.EARP_NCM_CD = substr(ap.AARP_NCM_CD, 1, length(e.EARP_NCM_CD))
		        AND e.EARP_AARP_ID = ap.AARP_ID
		        AND ? BETWEEN substr(e.EARP_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.EARP_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  )
		ORDER BY length(ap.AARP_NCM_CD) DESC
		LIMIT 1`, ncm, ncm, tributoID, data, data, ncm, data, data)
	a, err := scanAliquotaAdRem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return AliquotaAdRem{}, fmt.Errorf("%w: alíquota ad rem de produto para NCM %s não vigente em %s",
			ErrNaoEncontrado, ncm, data)
	}
	if err != nil {
		return AliquotaAdRem{}, erroConsulta("consultar alíquota ad rem de produto", err)
	}
	return a, nil
}

// ConsultarAliquotaAdRemServico devolve a alíquota ad rem vigente do tributo
// para a NBS.
func (c *Catalogo) ConsultarAliquotaAdRemServico(ctx context.Context, nbs string, tributoID int64, data string) (AliquotaAdRem, error) {
	if err := c.validarPronto(); err != nil {
		return AliquotaAdRem{}, err
	}
	if err := validarData(data); err != nil {
		return AliquotaAdRem{}, err
	}
	if err := validarTributoID(tributoID); err != nil {
		return AliquotaAdRem{}, err
	}
	var err error
	nbs, err = validarCodigoNumerico("NBS", nbs)
	if err != nil {
		return AliquotaAdRem{}, err
	}
	row := c.db.QueryRowContext(ctx, `
		SELECT a.AARE_ID,
		       CASE WHEN a.AARE_VALOR IS NULL THEN NULL ELSE CAST(a.AARE_VALOR AS TEXT) END,
		       a.AARE_TBTO_ID, a.AARE_UNMD_ID, u.UNMD_SIGLA,
		       substr(a.AARE_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(a.AARE_FIM_VIGENCIA, 1, 10), ''), '')
		FROM ALIQUOTA_AD_REM_SERVICO asv
		JOIN ALIQUOTA_AD_REM a ON a.AARE_ID = asv.AARS_AARE_ID
		JOIN UNIDADE_MEDIDA u ON u.UNMD_ID = a.AARE_UNMD_ID
		WHERE EXISTS (SELECT 1 FROM NBS n WHERE n.NBS_CD = ?)
		  AND asv.AARS_NBS_CD = substr(?, 1, length(asv.AARS_NBS_CD))
		  AND a.AARE_TBTO_ID = ?
		  AND ? BETWEEN substr(asv.AARS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(asv.AARS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND ? BETWEEN substr(a.AARE_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(a.AARE_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  AND NOT EXISTS (
		      SELECT 1 FROM EXCECAO_AD_REM_SERVICO e
		      WHERE e.EARS_NBS_CD = substr(?, 1, length(e.EARS_NBS_CD))
		        AND e.EARS_AARS_ID = asv.AARS_ID
		        AND ? BETWEEN substr(e.EARS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.EARS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM EXCECAO_AD_REM_SERVICO e
		      WHERE e.EARS_NBS_CD = substr(asv.AARS_NBS_CD, 1, length(e.EARS_NBS_CD))
		        AND e.EARS_AARS_ID = asv.AARS_ID
		        AND ? BETWEEN substr(e.EARS_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(e.EARS_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		  )
		ORDER BY length(asv.AARS_NBS_CD) DESC
		LIMIT 1`, nbs, nbs, tributoID, data, data, nbs, data, data)
	a, err := scanAliquotaAdRem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return AliquotaAdRem{}, fmt.Errorf("%w: alíquota ad rem de serviço para NBS %s não vigente em %s",
			ErrNaoEncontrado, nbs, data)
	}
	if err != nil {
		return AliquotaAdRem{}, erroConsulta("consultar alíquota ad rem de serviço", err)
	}
	return a, nil
}
