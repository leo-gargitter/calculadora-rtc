package catalogo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// TipoDFeClassificacaoAberta é o vínculo resumido de uma classificação com um
// tipo de documento fiscal eletrônico.
type TipoDFeClassificacaoAberta struct {
	Tipo      int64  `json:"tipo"`
	Sigla     string `json:"sigla"`
	Descricao string `json:"descricao"`
}

// ClassificacaoAberta reúne os dados públicos de classificação tributária
// usados pelos endpoints de dados abertos.
type ClassificacaoAberta struct {
	ID                               int64                        `json:"-"`
	Codigo                           string                       `json:"codigo"`
	Descricao                        string                       `json:"descricao"`
	TipoAliquota                     string                       `json:"tipoAliquota"`
	Nomenclatura                     string                       `json:"nomenclatura"`
	DescricaoTratamentoTributario    string                       `json:"descricaoTratamentoTributario"`
	IncompativelComSuspensao         bool                         `json:"incompativelComSuspensao"`
	ExigeGrupoDesoneracao            bool                         `json:"exigeGrupoDesoneracao"`
	PossuiPercentualReducao          bool                         `json:"possuiPercentualReducao"`
	IndicaApropriacaoCreditoAdqCBS   bool                         `json:"indicaApropriacaoCreditoAdquirenteCbs"`
	IndicaApropriacaoCreditoAdqIBS   bool                         `json:"indicaApropriacaoCreditoAdquirenteIbs"`
	IndicaCreditoPresumidoFornecedor bool                         `json:"indicaCreditoPresumidoFornecedor"`
	IndicaCreditoPresumidoAdquirente bool                         `json:"indicaCreditoPresumidoAdquirente"`
	CreditoOperacaoAntecedente       *string                      `json:"creditoOperacaoAntecedente,omitempty"`
	PercentualReducaoCBS             *NumeroAberto                `json:"percentualReducaoCbs,omitempty"`
	PercentualReducaoIBSUF           *NumeroAberto                `json:"percentualReducaoIbsUf,omitempty"`
	PercentualReducaoIBSMun          *NumeroAberto                `json:"percentualReducaoIbsMun,omitempty"`
	TipoReceitaBrutaSimplesNacional  *int                         `json:"tipoReceitaBrutaSimplesNacional,omitempty"`
	TiposDFeClassificacao            []TipoDFeClassificacaoAberta `json:"tiposDfeClassificacao"`
	DataAtualizacao                  *string                      `json:"dataAtualizacao,omitempty"`
}

// NumeroAberto publica um decimal do catálogo como número JSON.
type NumeroAberto string

func (n NumeroAberto) MarshalJSON() ([]byte, error) {
	v := strings.TrimSpace(string(n))
	if v == "" {
		return []byte("null"), nil
	}
	return []byte(v), nil
}

// FiltroClassificacaoAberta restringe a listagem de classificações públicas.
type FiltroClassificacaoAberta struct {
	Codigo       string
	CST          string
	SituacaoID   int64
	TributoSigla string
	Fornecedor   int64
	Adquirente   int64
	SiglaDFe     string
}

func normalizarSiglaDFe(sigla string) string {
	sigla = strings.ToUpper(strings.TrimSpace(sigla))
	replacer := strings.NewReplacer(" ", "", "-", "", "_", "")
	return replacer.Replace(sigla)
}

// ListarClassificacoesAbertas lista as classificações tributárias públicas
// vigentes na data, reproduzindo as consultas e os formatos do serviço Java.
func (c *Catalogo) ListarClassificacoesAbertas(ctx context.Context, data string, filtro FiltroClassificacaoAberta) ([]ClassificacaoAberta, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	var (
		itens []ClassificacaoAberta
		err   error
	)
	switch {
	case filtro.SituacaoID > 0:
		itens, err = c.listarClassificacoesPorSituacaoAberta(ctx, filtro.SituacaoID, data)
	case strings.TrimSpace(filtro.CST) != "":
		itens, err = c.listarClassificacoesPorCSTAberta(ctx, data, strings.TrimSpace(filtro.CST), siglasTributoAberto(filtro.TributoSigla))
	case ehTributoISAberto(filtro.TributoSigla):
		itens, err = c.listarClassificacoesISAbertas(ctx, data)
	default:
		itens, err = c.listarClassificacoesCbsIbsAbertas(ctx, data)
	}
	if err != nil {
		return nil, err
	}
	if filtro.Codigo != "" {
		codigo := strings.TrimSpace(filtro.Codigo)
		filtrados := make([]ClassificacaoAberta, 0, 1)
		for _, a := range itens {
			if a.Codigo == codigo {
				filtrados = append(filtrados, a)
			}
		}
		itens = filtrados
	}
	if filtro.Fornecedor > 0 || filtro.Adquirente > 0 || strings.TrimSpace(filtro.SiglaDFe) != "" {
		permitidos, err := c.codigosClassificacoesPorAtores(ctx, data, filtro.Fornecedor, filtro.Adquirente, filtro.SiglaDFe)
		if err != nil {
			return nil, err
		}
		filtradas := make([]ClassificacaoAberta, 0, len(itens))
		for _, a := range itens {
			if permitidos[a.Codigo] {
				filtradas = append(filtradas, a)
			}
		}
		return filtradas, nil
	}
	return itens, nil
}

func ehTributoISAberto(sigla string) bool {
	return strings.EqualFold(strings.TrimSpace(sigla), "IS")
}

func siglasTributoAberto(sigla string) []string {
	if ehTributoISAberto(sigla) {
		return []string{"IS"}
	}
	return []string{"CBS", "IBSUF", "IBSMun"}
}

func dataAtualizPtr(v sql.NullString) *string {
	if !v.Valid || strings.TrimSpace(v.String) == "" {
		return nil
	}
	s := v.String
	if len(s) >= 10 {
		s = s[:10]
	}
	return &s
}

func (c *Catalogo) tiposDFePorClassificacao(ctx context.Context, data string) (map[int64][]TipoDFeClassificacaoAberta, error) {
	rows, err := c.db.QueryContext(ctx, `
		SELECT tdcl.TDCL_CLTR_ID, td.TPDF_TIPO, td.TPDF_SIGLA, td.TPDF_DESCRICAO
		FROM TIPO_DFE_CLASSIFICACAO tdcl
		JOIN TIPO_DFE td ON td.TPDF_ID = tdcl.TDCL_TPDF_ID
		WHERE ? BETWEEN substr(tdcl.TDCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tdcl.TDCL_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		ORDER BY tdcl.TDCL_ID`, data)
	if err != nil {
		return nil, erroConsulta("listar tipos de DF-e da classificação", err)
	}
	defer rows.Close()
	out := map[int64][]TipoDFeClassificacaoAberta{}
	for rows.Next() {
		var id, tipo int64
		var sigla, descricao string
		if err := rows.Scan(&id, &tipo, &sigla, &descricao); err != nil {
			return nil, erroConsulta("ler tipo de DF-e da classificação", err)
		}
		out[id] = append(out[id], TipoDFeClassificacaoAberta{Tipo: tipo, Sigla: sigla, Descricao: descricao})
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer tipos de DF-e da classificação", err)
	}
	return out, nil
}

func (c *Catalogo) codigosClassificacoesPorAtores(ctx context.Context, data string, fornecedor, adquirente int64, siglaDfe string) (map[string]bool, error) {
	args := []any{data}
	query := `
		SELECT ct.CLTR_CD
		FROM CLASSIFICACAO_TRIBUTARIA ct
		WHERE ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	`
	if fornecedor > 0 {
		query += ` AND (NOT EXISTS (SELECT 1 FROM ATOR_CLASSIFICACAO ac WHERE ac.ATCL_CLTR_ID = ct.CLTR_ID AND ac.ATCL_IN_PAPEL = 'Fornecedor' AND ? BETWEEN substr(ac.ATCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ac.ATCL_FIM_VIGENCIA,1,10),''), '` + fimAberto + `'))
		  OR EXISTS (SELECT 1 FROM ATOR_CLASSIFICACAO ac WHERE ac.ATCL_CLTR_ID = ct.CLTR_ID AND ac.ATCL_IN_PAPEL = 'Fornecedor' AND ac.ATCL_ATOR_ID = ? AND ? BETWEEN substr(ac.ATCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ac.ATCL_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')))`
		args = append(args, data, fornecedor, data)
	}
	if adquirente > 0 {
		query += ` AND (NOT EXISTS (SELECT 1 FROM ATOR_CLASSIFICACAO ac WHERE ac.ATCL_CLTR_ID = ct.CLTR_ID AND ac.ATCL_IN_PAPEL = 'Adquirente' AND ? BETWEEN substr(ac.ATCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ac.ATCL_FIM_VIGENCIA,1,10),''), '` + fimAberto + `'))
		  OR EXISTS (SELECT 1 FROM ATOR_CLASSIFICACAO ac WHERE ac.ATCL_CLTR_ID = ct.CLTR_ID AND ac.ATCL_IN_PAPEL = 'Adquirente' AND ac.ATCL_ATOR_ID = ? AND ? BETWEEN substr(ac.ATCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ac.ATCL_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')))`
		args = append(args, data, adquirente, data)
	}
	if strings.TrimSpace(siglaDfe) != "" {
		query += ` AND EXISTS (SELECT 1 FROM TIPO_DFE_CLASSIFICACAO tdcl JOIN TIPO_DFE td ON td.TPDF_ID = tdcl.TDCL_TPDF_ID
			WHERE tdcl.TDCL_CLTR_ID = ct.CLTR_ID
			  AND UPPER(REPLACE(REPLACE(REPLACE(td.TPDF_SIGLA,' ',''),'-',''),'_','')) = ?
			  AND ? BETWEEN substr(tdcl.TDCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tdcl.TDCL_FIM_VIGENCIA,1,10),''), '` + fimAberto + `'))`
		args = append(args, normalizarSiglaDFe(siglaDfe), data)
	}
	rows, err := c.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, erroConsulta("listar classificações por atores", err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var codigo string
		if err := rows.Scan(&codigo); err != nil {
			return nil, erroConsulta("ler classificação por atores", err)
		}
		out[codigo] = true
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer classificações por atores", err)
	}
	return out, nil
}

// ListarClassificacoesVinculadasPorNBS devolve os códigos de classificação
// vinculados à NBS sem exceção vigente.
func (c *Catalogo) ListarClassificacoesVinculadasPorNBS(ctx context.Context, nbs, data string) ([]string, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	nbs, err := validarCodigoNumerico("NBS", nbs)
	if err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT ct.CLTR_CD
		FROM NBS_APLICAVEL n
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON ct.CLTR_ID = n.NBSA_CLTR_ID
		LEFT JOIN EXCECAO_NBS_APLICAVEL e ON e.ENBS_NBSA_ID = n.NBSA_ID
		  AND ? BETWEEN substr(e.ENBS_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(e.ENBS_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		WHERE n.NBSA_NBS_CD = ?
		  AND ? BETWEEN substr(n.NBSA_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(n.NBSA_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND e.ENBS_ID IS NULL`, data, nbs, data, data)
	if err != nil {
		return nil, erroConsulta("listar classificações vinculadas à NBS", err)
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var codigo string
		if err := rows.Scan(&codigo); err != nil {
			return nil, erroConsulta("ler classificação vinculada à NBS", err)
		}
		out = append(out, codigo)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer classificações vinculadas à NBS", err)
	}
	return out, nil
}

// ListarClassificacoesServicoSemVinculoNBS devolve os códigos de classificação
// de serviço que não possuem vínculo vigente de NBS.
func (c *Catalogo) ListarClassificacoesServicoSemVinculoNBS(ctx context.Context, data string) ([]string, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT ct.CLTR_CD
		FROM CLASSIFICACAO_TRIBUTARIA ct
		WHERE ct.CLTR_NOMENCLATURA LIKE '%NBS%'
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ct.CLTR_ID NOT IN (
		      SELECT n.NBSA_CLTR_ID FROM NBS_APLICAVEL n
		      WHERE ? BETWEEN substr(n.NBSA_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(n.NBSA_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  )`, data, data)
	if err != nil {
		return nil, erroConsulta("listar classificações de serviço sem NBS", err)
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var codigo string
		if err := rows.Scan(&codigo); err != nil {
			return nil, erroConsulta("ler classificação de serviço sem NBS", err)
		}
		out = append(out, codigo)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer classificações de serviço sem NBS", err)
	}
	return out, nil
}

// ListarNBSAplicaveisClassificacao devolve as NBS completas aplicáveis a uma
// classificação tributária, descontadas as exceções vigentes.
func (c *Catalogo) ListarNBSAplicaveisClassificacao(ctx context.Context, classificacaoID int64, data string) ([]NBS, error) {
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
		SELECT DISTINCT nbs.NBS_CD, nbs.NBS_DESCRICAO, COALESCE(nbs.NBS_LC_116, ''),
		       substr(nbs.NBS_INICIO_VIGENCIA,1,10), COALESCE(NULLIF(substr(nbs.NBS_FIM_VIGENCIA,1,10),''), '')
		FROM NBS_APLICAVEL n
		JOIN NBS nbs ON nbs.NBS_CD = n.NBSA_NBS_CD
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON ct.CLTR_ID = n.NBSA_CLTR_ID
		LEFT JOIN EXCECAO_NBS_APLICAVEL e ON e.ENBS_NBSA_ID = n.NBSA_ID
		  AND ? BETWEEN substr(e.ENBS_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(e.ENBS_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		WHERE n.NBSA_CLTR_ID = ?
		  AND ? BETWEEN substr(n.NBSA_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(n.NBSA_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ? BETWEEN substr(nbs.NBS_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(nbs.NBS_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND e.ENBS_ID IS NULL
		  AND length(nbs.NBS_CD) = 9
		ORDER BY nbs.NBS_CD`, data, classificacaoID, data, data, data)
	if err != nil {
		return nil, erroConsulta("listar NBS aplicáveis à classificação", err)
	}
	defer rows.Close()
	out := make([]NBS, 0)
	for rows.Next() {
		var n NBS
		var inicio, fim string
		if err := rows.Scan(&n.Codigo, &n.Descricao, &n.LC116, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler NBS aplicável", err)
		}
		n.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer NBS aplicáveis", err)
	}
	return out, nil
}

// ConsultarClassificacaoAbertaPorCodigo devolve uma classificação pública pelo
// código e tributo (1 IS, 2 CBS/IBS), ou ErrNaoEncontrado.
func (c *Catalogo) ConsultarClassificacaoAbertaPorCodigo(ctx context.Context, codigo string, tributoID int64, data string) (ClassificacaoAberta, error) {
	if err := c.validarPronto(); err != nil {
		return ClassificacaoAberta{}, err
	}
	if err := validarData(data); err != nil {
		return ClassificacaoAberta{}, err
	}
	codigo = strings.TrimSpace(codigo)
	if codigo == "" {
		return ClassificacaoAberta{}, fmt.Errorf("%w: código da classificação é obrigatório", ErrEntradaInvalida)
	}
	var (
		itens []ClassificacaoAberta
		err   error
	)
	if tributoID == 1 {
		itens, err = c.listarClassificacoesISAbertasPorCodigo(ctx, data, codigo)
	} else {
		itens, err = c.listarClassificacoesCbsIbsAbertasPorCodigo(ctx, data, codigo)
	}
	if err != nil {
		return ClassificacaoAberta{}, err
	}
	if len(itens) == 0 {
		return ClassificacaoAberta{}, fmt.Errorf("%w: classificação %s não vigente em %s", ErrNaoEncontrado, codigo, data)
	}
	return itens[0], nil
}

// FundamentacaoAberta é uma fundamentação legal vinculada a classificação.
type FundamentacaoAberta struct {
	CodigoClassificacao    string `json:"codigoClassificacaoTributaria"`
	DescricaoClassificacao string `json:"descricaoClassificacaoTributaria"`
	CodigoSituacao         string `json:"codigoSituacaoTributaria"`
	DescricaoSituacao      string `json:"descricaoSituacaoTributaria"`
	ConjuntoTributo        string `json:"conjuntoTributo"`
	Texto                  string `json:"texto"`
	TextoCurto             string `json:"textoCurto"`
	ReferenciaNormativa    string `json:"referenciaNormativa"`
}

// ListarFundamentacoesLegaisAbertas lista as fundamentações legais das
// classificações CBS/IBS vigentes na data.
func (c *Catalogo) ListarFundamentacoesLegaisAbertas(ctx context.Context, data string) ([]FundamentacaoAberta, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT ct.CLTR_CD, ct.CLTR_DESCRICAO, st.SITR_CD, st.SITR_DESCRICAO,
		       fl.FDLG_TEXTO, fl.FDLG_TEXTO_CURTO, fl.FDLG_REFERENCIA_NORMATIVA
		FROM FUNDAMENTACAO_CLASSIFICACAO fc
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON ct.CLTR_ID = fc.FDCL_CLTR_ID
		JOIN SITUACAO_TRIBUTARIA st ON st.SITR_ID = ct.CLTR_SITR_ID
		JOIN FUNDAMENTACAO_LEGAL fl ON fl.FDLG_ID = fc.FDCL_FDLG_ID
		WHERE ? BETWEEN substr(fc.FDCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(fc.FDCL_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ? BETWEEN substr(st.SITR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND NOT EXISTS (
		      SELECT 1 FROM TRIBUTO_SITUACAO_TRIBUTARIA tst
		      WHERE tst.TRST_SITR_ID = st.SITR_ID AND tst.TRST_TBTO_ID = 1
		        AND ? BETWEEN substr(tst.TRST_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tst.TRST_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  )
		ORDER BY ct.CLTR_CD, fc.FDCL_ID`, data, data, data, data)
	if err != nil {
		return nil, erroConsulta("listar fundamentações legais", err)
	}
	defer rows.Close()
	out := make([]FundamentacaoAberta, 0)
	for rows.Next() {
		var f FundamentacaoAberta
		if err := rows.Scan(&f.CodigoClassificacao, &f.DescricaoClassificacao,
			&f.CodigoSituacao, &f.DescricaoSituacao, &f.Texto, &f.TextoCurto,
			&f.ReferenciaNormativa); err != nil {
			return nil, erroConsulta("ler fundamentação legal", err)
		}
		f.ConjuntoTributo = "CBS e IBS"
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer fundamentações legais", err)
	}
	return out, nil
}

// ClassificacaoResumidaAberta é o par código/descrição usado em situações.
type ClassificacaoResumidaAberta struct {
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
}

// SituacaoAninhadaAberta agrupa classificações por situação tributária.
type SituacaoAninhadaAberta struct {
	ID                        int64                         `json:"id"`
	Codigo                    string                        `json:"codigo"`
	Descricao                 string                        `json:"descricao"`
	ClassificacoesTributarias []ClassificacaoResumidaAberta `json:"classificacoesTributarias"`
}

// ListarSituacoesComClassificacoes lista situações tributárias com as
// classificações CBS/IBS (tributoID=2) ou IS (tributoID=1), opcionalmente
// filtradas por sigla de DF-e.
func (c *Catalogo) ListarSituacoesComClassificacoes(ctx context.Context, data string, tributoID int64, siglaDfe string) ([]SituacaoAninhadaAberta, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	if tributoID <= 0 {
		return nil, fmt.Errorf("%w: tributo id deve ser positivo", ErrEntradaInvalida)
	}
	return c.listarSituacoesComClassificacoesAbertas(ctx, data, tributoID, siglaDfe)
}

// ValidadeDFeClassificacaoAberta descreve se a classificação é válida para o
// DF-e informado e quais grupos exige.
type ValidadeDFeClassificacaoAberta struct {
	SiglaDFeInformado             string `json:"siglaDfeInformado"`
	ValidoParaSiglaDFeInformado   bool   `json:"validoParaSiglaDfeInformado"`
	Nomenclatura                  string `json:"nomenclatura"`
	ExigeGrupoTributacaoRegular   bool   `json:"exigeGrupoTributacaoRegular"`
	PermiteDiferimento            bool   `json:"permiteDiferimento"`
	PossibilidadeCreditoPresumido bool   `json:"possibilidadeCreditoPresumido"`
	ExigeGrupoIbsCbs              bool   `json:"exigeGrupoIbsCbs"`
}

// ConsultarValidadeDFeClassificacaoAberta calcula a validade de uma
// classificação para a sigla de DF-e.
func (c *Catalogo) ConsultarValidadeDFeClassificacaoAberta(ctx context.Context, siglaDfe, cClassTrib, data string) (ValidadeDFeClassificacaoAberta, error) {
	if err := c.validarPronto(); err != nil {
		return ValidadeDFeClassificacaoAberta{}, err
	}
	if err := validarData(data); err != nil {
		return ValidadeDFeClassificacaoAberta{}, err
	}
	var out ValidadeDFeClassificacaoAberta
	var cltrID int64
	var nomenclatura sql.NullString
	var exige, dif, cred, gibs, gred int
	err := c.db.QueryRowContext(ctx, `
		SELECT ct.CLTR_ID, ct.CLTR_NOMENCLATURA, tt.TRTR_IN_EXIGE_GRUPO_DESONERACAO,
		       st.SITR_IND_GDIF, COALESCE(ct.CLTR_IND_GCREDPRESOPER,0), st.SITR_IND_GIBSCBS,
		       COALESCE(st.SITR_IND_GRED,0)
		FROM TRATAMENTO_CLASSIFICACAO tc
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON tc.TRCL_CLTR_ID = ct.CLTR_ID
		JOIN SITUACAO_TRIBUTARIA st ON st.SITR_ID = ct.CLTR_SITR_ID
		JOIN TRATAMENTO_TRIBUTARIO tt ON tt.TRTR_ID = tc.TRCL_TRTR_ID
		WHERE ct.CLTR_CD = ?
		  AND ? BETWEEN substr(tc.TRCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tc.TRCL_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ? BETWEEN substr(st.SITR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ? BETWEEN substr(tt.TRTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(tt.TRTR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		ORDER BY tc.TRCL_ID DESC LIMIT 1`, cClassTrib, data, data, data, data).
		Scan(&cltrID, &nomenclatura, &exige, &dif, &cred, &gibs, &gred)
	if errors.Is(err, sql.ErrNoRows) {
		return ValidadeDFeClassificacaoAberta{}, fmt.Errorf("%w: classificação %s não vigente em %s", ErrNaoEncontrado, cClassTrib, data)
	}
	if err != nil {
		return ValidadeDFeClassificacaoAberta{}, erroConsulta("consultar validade DF-e da classificação", err)
	}
	tipos, err := c.tiposDFePorClassificacao(ctx, data)
	if err != nil {
		return ValidadeDFeClassificacaoAberta{}, err
	}
	alvo := normalizarSiglaDFe(siglaDfe)
	for _, t := range tipos[cltrID] {
		if normalizarSiglaDFe(t.Sigla) == alvo {
			out.ValidoParaSiglaDFeInformado = true
			break
		}
	}
	out.SiglaDFeInformado = siglaDfe
	out.Nomenclatura = textoNaoNulo(nomenclatura)
	out.ExigeGrupoTributacaoRegular = exige != 0
	out.PermiteDiferimento = dif != 0
	out.PossibilidadeCreditoPresumido = cred != 0
	out.ExigeGrupoIbsCbs = gibs != 0
	return out, nil
}

// GrupoDFeAberto agrupa tipos de DF-e por grupo oficial.
type GrupoDFeAberto struct {
	ID     string          `json:"id"`
	Titulo string          `json:"titulo"`
	Ordem  int             `json:"ordem"`
	Tipos  []TipoDFeAberto `json:"tipos"`
}

// TipoDFeAberto é um tipo de DF-e na resposta de dados abertos.
type TipoDFeAberto struct {
	Codigo         string `json:"codigo"`
	Titulo         string `json:"titulo"`
	Modelo         string `json:"modelo"`
	Ordem          int    `json:"ordem"`
	Suportado      bool   `json:"suportado"`
	PermiteNcmZero bool   `json:"permiteNcmZero"`
}

// ListarGruposDFeAbertos devolve os tipos de DF-e vigentes agrupados.
func (c *Catalogo) ListarGruposDFeAbertos(ctx context.Context, data string) ([]GrupoDFeAberto, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT g.GRDF_ID, g.GRDF_DESCRICAO, t.TPDF_SIGLA, t.TPDF_DESCRICAO,
		       t.TPDF_TIPO, t.TPDF_B_POSSUI_TRATAMENTO_CALCULADORA, t.TPDF_B_PERMITE_NCM_ZERO
		FROM TIPO_DFE t
		JOIN GRUPO_DFE g ON t.TPDF_GRDF_ID = g.GRDF_ID
		WHERE ? BETWEEN substr(t.TPDF_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(t.TPDF_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ? BETWEEN substr(g.GRDF_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(g.GRDF_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		ORDER BY g.GRDF_ID, t.TPDF_ID`, data, data)
	if err != nil {
		return nil, erroConsulta("listar grupos de DF-e", err)
	}
	defer rows.Close()
	porID := map[int64]*GrupoDFeAberto{}
	ordem := make([]int64, 0)
	for rows.Next() {
		var gid, tipo int64
		var gtitulo, sigla, titulo string
		var suportado, permiteNcmZero int
		if err := rows.Scan(&gid, &gtitulo, &sigla, &titulo, &tipo, &suportado, &permiteNcmZero); err != nil {
			return nil, erroConsulta("ler tipo de DF-e agrupado", err)
		}
		g, ok := porID[gid]
		if !ok {
			g = &GrupoDFeAberto{ID: fmt.Sprintf("%d", gid), Titulo: gtitulo, Tipos: []TipoDFeAberto{}}
			porID[gid] = g
			ordem = append(ordem, gid)
		}
		g.Tipos = append(g.Tipos, TipoDFeAberto{
			Codigo: normalizarSiglaDFe(sigla), Titulo: titulo, Modelo: fmt.Sprintf("%d", tipo),
			Ordem: len(g.Tipos) + 1, Suportado: suportado != 0, PermiteNcmZero: permiteNcmZero != 0,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer grupos de DF-e", err)
	}
	out := make([]GrupoDFeAberto, 0, len(ordem))
	for i, gid := range ordem {
		g := porID[gid]
		g.Ordem = i + 1
		out = append(out, *g)
	}
	return out, nil
}

// AtorAberto é um ator econômico na resposta de dados abertos.
type AtorAberto struct {
	ID        int64  `json:"id"`
	Descricao string `json:"descricao"`
	Ordem     int    `json:"ordem"`
}

// GrupoAtorAberto agrupa atores por grupo oficial.
type GrupoAtorAberto struct {
	ID        int64        `json:"id"`
	Descricao string       `json:"descricao"`
	Ordem     int          `json:"ordem"`
	Atores    []AtorAberto `json:"atores"`
}

// ListarGruposAtorAbertos devolve atores vigentes agrupados, opcionalmente
// filtrados por papel (Fornecedor/Adquirente).
func (c *Catalogo) ListarGruposAtorAbertos(ctx context.Context, data, papel string) ([]GrupoAtorAberto, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	papel = strings.TrimSpace(papel)
	if papel != "" && !strings.EqualFold(papel, "Fornecedor") && !strings.EqualFold(papel, "Adquirente") {
		return nil, fmt.Errorf("%w: papel de ator inválido", ErrEntradaInvalida)
	}
	if strings.EqualFold(papel, "Fornecedor") {
		papel = "Fornecedor"
	} else if strings.EqualFold(papel, "Adquirente") {
		papel = "Adquirente"
	}
	query := `
		SELECT g.GRAT_ID, g.GRAT_DESCRICAO, g.GRAT_ORDEM, a.ATOR_ID, a.ATOR_DESCRICAO, a.ATOR_ORDEM
		FROM ATOR a
		JOIN GRUPO_ATOR g ON a.ATOR_GRAT_ID = g.GRAT_ID
		WHERE ? BETWEEN substr(a.ATOR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(a.ATOR_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		  AND ? BETWEEN substr(g.GRAT_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(g.GRAT_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
	`
	args := []any{data, data}
	if papel != "" {
		query += ` AND EXISTS (
			SELECT 1 FROM ATOR_CLASSIFICACAO ac
			WHERE ac.ATCL_ATOR_ID = a.ATOR_ID AND ac.ATCL_IN_PAPEL = ?
			  AND ? BETWEEN substr(ac.ATCL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ac.ATCL_FIM_VIGENCIA,1,10),''), '` + fimAberto + `')
		)`
		args = append(args, papel, data)
	}
	query += ` ORDER BY g.GRAT_ORDEM, a.ATOR_ORDEM`
	rows, err := c.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, erroConsulta("listar grupos de ator", err)
	}
	defer rows.Close()
	porID := map[int64]*GrupoAtorAberto{}
	ordem := make([]int64, 0)
	for rows.Next() {
		var gid int64
		var gdesc string
		var gordem int
		var a AtorAberto
		if err := rows.Scan(&gid, &gdesc, &gordem, &a.ID, &a.Descricao, &a.Ordem); err != nil {
			return nil, erroConsulta("ler ator agrupado", err)
		}
		g, ok := porID[gid]
		if !ok {
			g = &GrupoAtorAberto{ID: gid, Descricao: gdesc, Ordem: gordem, Atores: []AtorAberto{}}
			porID[gid] = g
			ordem = append(ordem, gid)
		}
		g.Atores = append(g.Atores, a)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer grupos de ator", err)
	}
	out := make([]GrupoAtorAberto, 0, len(ordem))
	for _, gid := range ordem {
		out = append(out, *porID[gid])
	}
	return out, nil
}

// VigenciaValorAberto é um valor percentual com vigência.
type VigenciaValorAberto struct {
	Valor          string  `json:"valor"`
	InicioVigencia string  `json:"inicioVigencia"`
	FimVigencia    *string `json:"fimVigencia"`
}

// ListarRedutoresCompraGovernamentalAbertos devolve os redutores cadastrados.
func (c *Catalogo) ListarRedutoresCompraGovernamentalAbertos(ctx context.Context) ([]VigenciaValorAberto, error) {
	return c.listarVigenciaValor(ctx, "SELECT CAST(RCGO_VALOR AS TEXT), substr(RCGO_INICIO_VIGENCIA,1,10), RCGO_FIM_VIGENCIA FROM REDUTOR_COMPRA_GOVERNAMENTAL ORDER BY substr(RCGO_INICIO_VIGENCIA,1,10)", "redutores de compra governamental")
}

// ListarTransferenciasCBSAbertas devolve as transferências de CBS cadastradas.
func (c *Catalogo) ListarTransferenciasCBSAbertas(ctx context.Context) ([]VigenciaValorAberto, error) {
	return c.listarVigenciaValor(ctx, "SELECT CAST(TCEG_VALOR AS TEXT), substr(TCEG_INICIO_VIGENCIA,1,10), TCEG_FIM_VIGENCIA FROM TRANSFERENCIA_CBS_ENTE_GOV ORDER BY substr(TCEG_INICIO_VIGENCIA,1,10)", "transferências de CBS")
}

func (c *Catalogo) listarVigenciaValor(ctx context.Context, query, operacao string) ([]VigenciaValorAberto, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, query)
	if err != nil {
		return nil, erroConsulta(operacao, err)
	}
	defer rows.Close()
	out := make([]VigenciaValorAberto, 0)
	for rows.Next() {
		var v VigenciaValorAberto
		var fim sql.NullString
		if err := rows.Scan(&v.Valor, &v.InicioVigencia, &fim); err != nil {
			return nil, erroConsulta("ler "+operacao, err)
		}
		v.FimVigencia = textoPtr(fim)
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer "+operacao, err)
	}
	return out, nil
}

// DescricaoNBSPrefixo devolve a descrição do prefixo de tamanho limite da NBS.
func (c *Catalogo) DescricaoNBSPrefixo(ctx context.Context, codigo string, limite int, data string) (string, error) {
	if err := c.validarPronto(); err != nil {
		return "", err
	}
	if err := validarData(data); err != nil {
		return "", err
	}
	codigo, err := validarCodigoNumerico("NBS", codigo)
	if err != nil {
		return "", err
	}
	if limite <= 0 || limite > len(codigo) {
		return "", fmt.Errorf("%w: limite deve estar entre 1 e %d", ErrEntradaInvalida, len(codigo))
	}
	var descricao string
	err = c.db.QueryRowContext(ctx, `
		SELECT NBS_DESCRICAO FROM NBS
		WHERE NBS_CD = ?
		  AND ? BETWEEN substr(NBS_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(NBS_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		LIMIT 1`, codigo[:limite], data).Scan(&descricao)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("%w: descrição de NBS %s não encontrada em %s", ErrNaoEncontrado, codigo[:limite], data)
	}
	if err != nil {
		return "", erroConsulta("consultar descrição de NBS", err)
	}
	return strings.Trim(descricao, " -"), nil
}

// IndicadorOperacaoNfse reúne o indicador e os flags de prestação/adquirente.
type IndicadorOperacaoNfse struct {
	IndicadorOperacao
	PrestacaoServicoOnerosa *bool
	AdquirenteExterior      *bool
}

// BuscarIndicadorOperacaoPorCodigo devolve o indicador vigente pelo código.
func (c *Catalogo) BuscarIndicadorOperacaoPorCodigo(ctx context.Context, codigo, data string) (IndicadorOperacao, error) {
	if err := c.validarPronto(); err != nil {
		return IndicadorOperacao{}, err
	}
	if err := validarData(data); err != nil {
		return IndicadorOperacao{}, err
	}
	codigo = strings.TrimSpace(codigo)
	if codigo == "" {
		return IndicadorOperacao{}, fmt.Errorf("%w: código do indicador é obrigatório", ErrEntradaInvalida)
	}
	var i IndicadorOperacao
	var tipo sql.NullString
	var localInc, localForn sql.NullInt64
	var inicio, fim string
	err := c.db.QueryRowContext(ctx, `
		SELECT IOIC_ID, IOIC_CD, IOIC_LOCAL_INCIDENCIA, IOIC_TIPO_OPERACAO,
		       IOIC_CD_LOCAL_INCIDENCIA, IOIC_CD_LOCAL_FORNECIMENTO_DFE,
		       substr(IOIC_INICIO_VIGENCIA,1,10), COALESCE(NULLIF(substr(IOIC_FIM_VIGENCIA,1,10),''), '')
		FROM INDICADOR_OPERACAO_IBS_CBS
		WHERE IOIC_CD = ?
		  AND ? BETWEEN substr(IOIC_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(IOIC_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		ORDER BY IOIC_ID DESC LIMIT 1`, codigo, data).
		Scan(&i.ID, &i.Codigo, &i.LocalIncidencia, &tipo, &localInc, &localForn, &inicio, &fim)
	if errors.Is(err, sql.ErrNoRows) {
		return IndicadorOperacao{}, fmt.Errorf("%w: indicador de operação %s não vigente em %s", ErrNaoEncontrado, codigo, data)
	}
	if err != nil {
		return IndicadorOperacao{}, erroConsulta("consultar indicador de operação", err)
	}
	i.TipoOperacao = textoNaoNulo(tipo)
	i.CodigoLocalIncidencia = int64Ptr(localInc)
	i.CodigoLocalFornecimentoDFE = int64Ptr(localForn)
	i.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
	return i, nil
}

// ListarIndicadoresOperacaoNfse devolve os indicadores com tipo de operação
// vigentes (e flags extras quando filtrado por NBS).
func (c *Catalogo) ListarIndicadoresOperacaoNfse(ctx context.Context, data, nbs string) ([]IndicadorOperacaoNfse, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	var rows *sql.Rows
	var err error
	if strings.TrimSpace(nbs) != "" {
		rows, err = c.db.QueryContext(ctx, `
			SELECT DISTINCT io.IOIC_ID, io.IOIC_CD, io.IOIC_LOCAL_INCIDENCIA, io.IOIC_TIPO_OPERACAO,
			       io.IOIC_CD_LOCAL_INCIDENCIA, io.IOIC_CD_LOCAL_FORNECIMENTO_DFE,
			       substr(io.IOIC_INICIO_VIGENCIA,1,10), COALESCE(NULLIF(substr(io.IOIC_FIM_VIGENCIA,1,10),''), ''),
			       c.CNIL_IN_PS_ONEROSA, c.CNIL_IN_ADQ_EXTERIOR
			FROM INDICADOR_OPERACAO_IBS_CBS io
			JOIN CLASSIF_NBS_INDOP_LC c ON io.IOIC_ID = c.CNIL_IOIC_ID
			WHERE c.CNIL_NBS_CD = ?
			  AND ? BETWEEN substr(io.IOIC_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(io.IOIC_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
			  AND ? BETWEEN substr(c.CNIL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(c.CNIL_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
			  AND io.IOIC_TIPO_OPERACAO IS NOT NULL
			ORDER BY io.IOIC_CD`, strings.TrimSpace(nbs), data, data)
	} else {
		rows, err = c.db.QueryContext(ctx, `
			SELECT io.IOIC_ID, io.IOIC_CD, io.IOIC_LOCAL_INCIDENCIA, io.IOIC_TIPO_OPERACAO,
			       io.IOIC_CD_LOCAL_INCIDENCIA, io.IOIC_CD_LOCAL_FORNECIMENTO_DFE,
			       substr(io.IOIC_INICIO_VIGENCIA,1,10), COALESCE(NULLIF(substr(io.IOIC_FIM_VIGENCIA,1,10),''), ''),
			       NULL, NULL
			FROM INDICADOR_OPERACAO_IBS_CBS io
			WHERE io.IOIC_TIPO_OPERACAO IS NOT NULL
			  AND ? BETWEEN substr(io.IOIC_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(io.IOIC_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
			ORDER BY io.IOIC_CD`, data)
	}
	if err != nil {
		return nil, erroConsulta("listar indicadores de operação NFS-e", err)
	}
	defer rows.Close()
	out := make([]IndicadorOperacaoNfse, 0)
	for rows.Next() {
		var i IndicadorOperacaoNfse
		var tipo, inicio, fim string
		var localInc, localForn sql.NullInt64
		var psOn, adqExt sql.NullInt64
		if err := rows.Scan(&i.ID, &i.Codigo, &i.LocalIncidencia, &tipo, &localInc, &localForn,
			&inicio, &fim, &psOn, &adqExt); err != nil {
			return nil, erroConsulta("ler indicador de operação NFS-e", err)
		}
		i.TipoOperacao = tipo
		i.CodigoLocalIncidencia = int64Ptr(localInc)
		i.CodigoLocalFornecimentoDFE = int64Ptr(localForn)
		i.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		if psOn.Valid {
			v := psOn.Int64 != 0
			i.PrestacaoServicoOnerosa = &v
		}
		if adqExt.Valid {
			v := adqExt.Int64 != 0
			i.AdquirenteExterior = &v
		}
		out = append(out, i)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer indicadores de operação NFS-e", err)
	}
	return out, nil
}

// ValidarCombinacaoIndicadorOperacao verifica se NBS, classificação, indicador
// e cTribNac formam combinação vigente na data.
func (c *Catalogo) ValidarCombinacaoIndicadorOperacao(ctx context.Context, nbs, cClassTrib, cIndOp, cTribNac, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	cTribNac = strings.TrimSpace(cTribNac)
	var existe int
	err := c.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM CLASSIF_NBS_INDOP_LC c
			JOIN CLASSIFICACAO_TRIBUTARIA ct ON c.CNIL_CLTR_ID = ct.CLTR_ID
			JOIN INDICADOR_OPERACAO_IBS_CBS io ON c.CNIL_IOIC_ID = io.IOIC_ID
			WHERE c.CNIL_NBS_CD = ?
			  AND ct.CLTR_CD = ?
			  AND io.IOIC_CD = ?
			  AND (? = '' OR c.CNIL_LSLC_CD = ?)
			  AND ? BETWEEN substr(c.CNIL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(c.CNIL_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		)`, strings.TrimSpace(nbs), strings.TrimSpace(cClassTrib), strings.TrimSpace(cIndOp),
		cTribNac, cTribNac, data).Scan(&existe)
	if err != nil {
		return false, erroConsulta("validar combinação de indicador de operação", err)
	}
	return existe != 0, nil
}

// SituacaoClassificacaoNfse é o par situação/classificação retornado para NBS.
type SituacaoClassificacaoNfse struct {
	CodigoSituacaoTributaria         string `json:"codigoSituacaoTributaria"`
	DescricaoSituacaoTributaria      string `json:"descricaoSituacaoTributaria"`
	CodigoClassificacaoTributaria    string `json:"codigoClassificacaoTributaria"`
	DescricaoClassificacaoTributaria string `json:"descricaoClassificacaoTributaria"`
}

// ListarSituacoesClassificacoesPorNBS devolve as situações/classificações
// vigentes vinculadas à NBS, aplicando o fallback 000001 quando vazio.
func (c *Catalogo) ListarSituacoesClassificacoesPorNBS(ctx context.Context, nbs, data string) ([]SituacaoClassificacaoNfse, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT DISTINCT st.SITR_CD, st.SITR_DESCRICAO, ct.CLTR_CD, ct.CLTR_DESCRICAO
		FROM CLASSIF_NBS_INDOP_LC c
		JOIN CLASSIFICACAO_TRIBUTARIA ct ON c.CNIL_CLTR_ID = ct.CLTR_ID
		JOIN SITUACAO_TRIBUTARIA st ON ct.CLTR_SITR_ID = st.SITR_ID
		WHERE c.CNIL_NBS_CD = ?
		  AND ? BETWEEN substr(c.CNIL_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(c.CNIL_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		  AND ? BETWEEN substr(st.SITR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		ORDER BY ct.CLTR_CD, st.SITR_CD`, strings.TrimSpace(nbs), data, data, data)
	if err != nil {
		return nil, erroConsulta("listar situações e classificações por NBS", err)
	}
	defer rows.Close()
	out := make([]SituacaoClassificacaoNfse, 0)
	for rows.Next() {
		var s SituacaoClassificacaoNfse
		if err := rows.Scan(&s.CodigoSituacaoTributaria, &s.DescricaoSituacaoTributaria,
			&s.CodigoClassificacaoTributaria, &s.DescricaoClassificacaoTributaria); err != nil {
			return nil, erroConsulta("ler situação e classificação por NBS", err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer situações e classificações por NBS", err)
	}
	if len(out) == 0 {
		var s SituacaoClassificacaoNfse
		err := c.db.QueryRowContext(ctx, `
			SELECT st.SITR_CD, st.SITR_DESCRICAO, ct.CLTR_CD, ct.CLTR_DESCRICAO
			FROM CLASSIFICACAO_TRIBUTARIA ct
			JOIN SITUACAO_TRIBUTARIA st ON ct.CLTR_SITR_ID = st.SITR_ID
			WHERE ct.CLTR_CD = '000001'
			  AND ? BETWEEN substr(ct.CLTR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(ct.CLTR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
			  AND ? BETWEEN substr(st.SITR_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(st.SITR_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
			LIMIT 1`, data, data).
			Scan(&s.CodigoSituacaoTributaria, &s.DescricaoSituacaoTributaria,
				&s.CodigoClassificacaoTributaria, &s.DescricaoClassificacaoTributaria)
		if errors.Is(err, sql.ErrNoRows) {
			return []SituacaoClassificacaoNfse{}, nil
		}
		if err != nil {
			return nil, erroConsulta("consultar classificação fallback NFS-e", err)
		}
		out = append(out, s)
	}
	return out, nil
}

// ClassificacaoDTOBasica devolve id, código e nomenclatura vigentes da
// classificação CBS/IBS.
func (c *Catalogo) ClassificacaoDTOBasica(ctx context.Context, codigo, data string) (int64, string, string, error) {
	cl, err := c.ConsultarClassificacaoAbertaPorCodigo(ctx, codigo, 2, data)
	if err != nil {
		return 0, "", "", err
	}
	return cl.ID, cl.Codigo, cl.Nomenclatura, nil
}

// OrdenarStrings devolve uma cópia ordenada.
func OrdenarStrings(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

// TemVinculoNCMClassificacao indica se a classificação possui vínculo vigente
// de NCM na data, independentemente do código.
func (c *Catalogo) TemVinculoNCMClassificacao(ctx context.Context, classificacaoID int64, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	if classificacaoID <= 0 {
		return false, fmt.Errorf("%w: classificação id deve ser positivo", ErrEntradaInvalida)
	}
	return c.existeBooleano(ctx, "verificar vínculo NCM da classificação", `
		SELECT EXISTS (
			SELECT 1 FROM NCM_APLICAVEL n
			WHERE n.NCMA_CLTR_ID = ?
			  AND ? BETWEEN substr(n.NCMA_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(n.NCMA_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		)`, classificacaoID, data)
}

// TemVinculoNBSClassificacao indica se a classificação possui vínculo vigente
// de NBS na data, independentemente do código.
func (c *Catalogo) TemVinculoNBSClassificacao(ctx context.Context, classificacaoID int64, data string) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if err := validarData(data); err != nil {
		return false, err
	}
	if classificacaoID <= 0 {
		return false, fmt.Errorf("%w: classificação id deve ser positivo", ErrEntradaInvalida)
	}
	return c.existeBooleano(ctx, "verificar vínculo NBS da classificação", `
		SELECT EXISTS (
			SELECT 1 FROM NBS_APLICAVEL n
			WHERE n.NBSA_CLTR_ID = ?
			  AND ? BETWEEN substr(n.NBSA_INICIO_VIGENCIA,1,10) AND COALESCE(NULLIF(substr(n.NBSA_FIM_VIGENCIA,1,10),''), '`+fimAberto+`')
		)`, classificacaoID, data)
}

// ExisteVinculoNBSClassificacao indica se há qualquer vínculo cadastrado de
// NBS para a classificação (sem filtro de vigência).
func (c *Catalogo) ExisteVinculoNBSClassificacao(ctx context.Context, classificacaoID int64) (bool, error) {
	if err := c.validarPronto(); err != nil {
		return false, err
	}
	if classificacaoID <= 0 {
		return false, fmt.Errorf("%w: classificação id deve ser positivo", ErrEntradaInvalida)
	}
	return c.existeBooleano(ctx, "verificar existência de vínculo NBS", `
		SELECT EXISTS (SELECT 1 FROM NBS_APLICAVEL n WHERE n.NBSA_CLTR_ID = ?)`, classificacaoID)
}
