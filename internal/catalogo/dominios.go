package catalogo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// UF é uma unidade federativa do catálogo.
type UF struct {
	Codigo int64  `json:"codigo"`
	Nome   string `json:"nome"`
	Sigla  string `json:"sigla"`
}

// Municipio é um município do catálogo.
type Municipio struct {
	Codigo   int64    `json:"codigo"`
	UFCodigo int64    `json:"ufCodigo"`
	Nome     string   `json:"nome"`
	Vigencia Vigencia `json:"vigencia"`
}

// Tributo é um tributo do catálogo (IS, CBS, IBSUF, IBSMun).
type Tributo struct {
	ID             int64    `json:"id"`
	Nome           string   `json:"nome"`
	Sigla          string   `json:"sigla"`
	EnteFederativo string   `json:"enteFederativo"`
	Vigencia       Vigencia `json:"vigencia"`
}

// TipoDFe é um tipo de documento fiscal eletrônico.
type TipoDFe struct {
	ID                          int64    `json:"id"`
	Sigla                       string   `json:"sigla"`
	Descricao                   string   `json:"descricao"`
	GrupoID                     int64    `json:"grupoId"`
	Tipo                        int64    `json:"tipo"`
	PermiteNCMZero              bool     `json:"permiteNcmZero"`
	PossuiTratamentoCalculadora bool     `json:"possuiTratamentoCalculadora"`
	Vigencia                    Vigencia `json:"vigencia"`
}

// UnidadeMedida é uma unidade de medida para alíquotas ad rem.
type UnidadeMedida struct {
	ID        int64    `json:"id"`
	Sigla     string   `json:"sigla"`
	Nome      string   `json:"nome"`
	Descricao string   `json:"descricao"`
	Vigencia  Vigencia `json:"vigencia"`
}

// IndicadorOperacao é um indicador de operação IBS/CBS.
type IndicadorOperacao struct {
	ID                         int64    `json:"id"`
	Codigo                     string   `json:"codigo"`
	LocalIncidencia            string   `json:"localIncidencia"`
	TipoOperacao               string   `json:"tipoOperacao,omitempty"`
	CodigoLocalIncidencia      *int64   `json:"codigoLocalIncidencia,omitempty"`
	CodigoLocalFornecimentoDFE *int64   `json:"codigoLocalFornecimentoDfe,omitempty"`
	Vigencia                   Vigencia `json:"vigencia"`
}

// ServicoLC116 é um item da lista de serviços da LC 116/2003.
type ServicoLC116 struct {
	Codigo    string   `json:"codigo"`
	Descricao string   `json:"descricao"`
	Vigencia  Vigencia `json:"vigencia"`
}

// AtividadeSimplesNacional é uma atividade do catálogo do Simples Nacional.
type AtividadeSimplesNacional struct {
	ID                       int64    `json:"id"`
	Ordem                    int64    `json:"ordem"`
	Descricao                string   `json:"descricao"`
	AnexoSemFatorR           string   `json:"anexoSemFatorR,omitempty"`
	AnexoComFatorR           string   `json:"anexoComFatorR,omitempty"`
	Rotulo                   string   `json:"rotulo"`
	RotuloCurto              string   `json:"rotuloCurto"`
	CativSN                  string   `json:"cativSn,omitempty"`
	NaoTributavel            bool     `json:"naoTributavel"`
	ISSNoSimples             bool     `json:"issNoSimples"`
	AdmiteBeneficioMunicipal bool     `json:"admiteBeneficioMunicipal"`
	Vigencia                 Vigencia `json:"vigencia"`
}

// SituacaoTributaria é uma situação tributária (CST) do catálogo.
type SituacaoTributaria struct {
	ID                 int64    `json:"id"`
	Codigo             string   `json:"codigo"`
	Descricao          string   `json:"descricao"`
	IndGIBSCBS         bool     `json:"indGibsCbs"`
	IndGIBSCBSMono     bool     `json:"indGibsCbsMono"`
	IndGRed            bool     `json:"indGRed"`
	IndGDif            bool     `json:"indGDif"`
	IndGTransfCred     bool     `json:"indGTransfCred"`
	IndGCredPresIBSZFM bool     `json:"indGCredPresIbsZfm"`
	IndGAjusteCompet   bool     `json:"indGAjusteCompet"`
	Vigencia           Vigencia `json:"vigencia"`
}

// ListarUFs devolve todas as unidades federativas em ordem de código.
func (c *Catalogo) ListarUFs(ctx context.Context) ([]UF, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `SELECT UF_CD, UF_NOME, UF_SIGLA FROM UF ORDER BY UF_CD`)
	if err != nil {
		return nil, erroConsulta("listar UFs", err)
	}
	defer rows.Close()
	out := make([]UF, 0, 28)
	for rows.Next() {
		var u UF
		if err := rows.Scan(&u.Codigo, &u.Nome, &u.Sigla); err != nil {
			return nil, erroConsulta("ler UF", err)
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer UFs", err)
	}
	return out, nil
}

// ConsultarUF devolve a UF pela sigla (sem diferenciar maiúsculas/minúsculas)
// ou pelo código IBGE numérico.
func (c *Catalogo) ConsultarUF(ctx context.Context, siglaOuCodigo string) (UF, error) {
	if err := c.validarPronto(); err != nil {
		return UF{}, err
	}
	valor := strings.TrimSpace(siglaOuCodigo)
	if valor == "" {
		return UF{}, fmt.Errorf("%w: UF é obrigatória", ErrEntradaInvalida)
	}
	var u UF
	var err error
	if todosDigitos(valor) {
		err = c.db.QueryRowContext(ctx,
			`SELECT UF_CD, UF_NOME, UF_SIGLA FROM UF WHERE UF_CD = CAST(? AS INTEGER)`, valor).
			Scan(&u.Codigo, &u.Nome, &u.Sigla)
	} else {
		err = c.db.QueryRowContext(ctx,
			`SELECT UF_CD, UF_NOME, UF_SIGLA FROM UF WHERE upper(UF_SIGLA) = upper(?)`, valor).
			Scan(&u.Codigo, &u.Nome, &u.Sigla)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return UF{}, fmt.Errorf("%w: UF %s não encontrada", ErrNaoEncontrado, valor)
	}
	if err != nil {
		return UF{}, erroConsulta("consultar UF", err)
	}
	return u, nil
}

func todosDigitos(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ListarMunicipios devolve os municípios vigentes na data para a sigla de UF.
func (c *Catalogo) ListarMunicipios(ctx context.Context, siglaUF, data string) ([]Municipio, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	siglaUF = strings.TrimSpace(siglaUF)
	if siglaUF == "" {
		return nil, fmt.Errorf("%w: sigla da UF é obrigatória", ErrEntradaInvalida)
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT m.MUNI_CD, m.MUNI_UF_CD, m.MUNI_NOME,
		       substr(m.MUNI_INICIO_VIGENCIA, 1, 10),
		       COALESCE(NULLIF(substr(m.MUNI_FIM_VIGENCIA, 1, 10), ''), '')
		FROM MUNICIPIO m
		JOIN UF u ON u.UF_CD = m.MUNI_UF_CD
		WHERE upper(u.UF_SIGLA) = upper(?)
		  AND ? BETWEEN substr(m.MUNI_INICIO_VIGENCIA, 1, 10)
		            AND COALESCE(NULLIF(substr(m.MUNI_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY m.MUNI_NOME`, siglaUF, data)
	if err != nil {
		return nil, erroConsulta("listar municípios", err)
	}
	defer rows.Close()
	out := make([]Municipio, 0)
	for rows.Next() {
		var m Municipio
		var inicio, fim string
		if err := rows.Scan(&m.Codigo, &m.UFCodigo, &m.Nome, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler município", err)
		}
		m.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer municípios", err)
	}
	return out, nil
}

// ListarTributos devolve os tributos vigentes na data.
func (c *Catalogo) ListarTributos(ctx context.Context, data string) ([]Tributo, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT TBTO_ID, TBTO_NOME, TBTO_SIGLA, TBTO_ENTE_FEDERATIVO,
		       substr(TBTO_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(TBTO_FIM_VIGENCIA, 1, 10), ''), '')
		FROM TRIBUTO
		WHERE ? BETWEEN substr(TBTO_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(TBTO_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY TBTO_SIGLA`, data)
	if err != nil {
		return nil, erroConsulta("listar tributos", err)
	}
	defer rows.Close()
	out := make([]Tributo, 0)
	for rows.Next() {
		var t Tributo
		var inicio, fim string
		if err := rows.Scan(&t.ID, &t.Nome, &t.Sigla, &t.EnteFederativo, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler tributo", err)
		}
		t.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer tributos", err)
	}
	return out, nil
}

// ListarTiposDFe devolve os tipos de DF-e vigentes na data.
func (c *Catalogo) ListarTiposDFe(ctx context.Context, data string) ([]TipoDFe, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT TPDF_ID, TPDF_SIGLA, TPDF_DESCRICAO, TPDF_GRDF_ID, TPDF_TIPO,
		       TPDF_B_PERMITE_NCM_ZERO, TPDF_B_POSSUI_TRATAMENTO_CALCULADORA,
		       substr(TPDF_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(TPDF_FIM_VIGENCIA, 1, 10), ''), '')
		FROM TIPO_DFE
		WHERE ? BETWEEN substr(TPDF_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(TPDF_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY TPDF_SIGLA`, data)
	if err != nil {
		return nil, erroConsulta("listar tipos de DF-e", err)
	}
	defer rows.Close()
	out := make([]TipoDFe, 0)
	for rows.Next() {
		var t TipoDFe
		var permite, possui int
		var inicio, fim string
		if err := rows.Scan(&t.ID, &t.Sigla, &t.Descricao, &t.GrupoID, &t.Tipo,
			&permite, &possui, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler tipo de DF-e", err)
		}
		t.PermiteNCMZero = permite != 0
		t.PossuiTratamentoCalculadora = possui != 0
		t.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer tipos de DF-e", err)
	}
	return out, nil
}

// ListarUnidadesMedida devolve as unidades de medida vigentes na data.
func (c *Catalogo) ListarUnidadesMedida(ctx context.Context, data string) ([]UnidadeMedida, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT UNMD_ID, UNMD_SIGLA, UNMD_NOME, UNMD_DESCRICAO,
		       substr(UNMD_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(UNMD_FIM_VIGENCIA, 1, 10), ''), '')
		FROM UNIDADE_MEDIDA
		WHERE ? BETWEEN substr(UNMD_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(UNMD_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY UNMD_SIGLA`, data)
	if err != nil {
		return nil, erroConsulta("listar unidades de medida", err)
	}
	defer rows.Close()
	out := make([]UnidadeMedida, 0)
	for rows.Next() {
		var u UnidadeMedida
		var inicio, fim string
		if err := rows.Scan(&u.ID, &u.Sigla, &u.Nome, &u.Descricao, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler unidade de medida", err)
		}
		u.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer unidades de medida", err)
	}
	return out, nil
}

// ListarIndicadoresOperacao devolve os indicadores de operação IBS/CBS
// vigentes na data.
func (c *Catalogo) ListarIndicadoresOperacao(ctx context.Context, data string) ([]IndicadorOperacao, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT IOIC_ID, IOIC_CD, IOIC_LOCAL_INCIDENCIA, IOIC_TIPO_OPERACAO,
		       IOIC_CD_LOCAL_INCIDENCIA, IOIC_CD_LOCAL_FORNECIMENTO_DFE,
		       substr(IOIC_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(IOIC_FIM_VIGENCIA, 1, 10), ''), '')
		FROM INDICADOR_OPERACAO_IBS_CBS
		WHERE ? BETWEEN substr(IOIC_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(IOIC_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY IOIC_CD`, data)
	if err != nil {
		return nil, erroConsulta("listar indicadores de operação", err)
	}
	defer rows.Close()
	out := make([]IndicadorOperacao, 0)
	for rows.Next() {
		var i IndicadorOperacao
		var tipo sql.NullString
		var localIncidencia, localFornecimento sql.NullInt64
		var inicio, fim string
		if err := rows.Scan(&i.ID, &i.Codigo, &i.LocalIncidencia, &tipo,
			&localIncidencia, &localFornecimento, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler indicador de operação", err)
		}
		i.TipoOperacao = textoNaoNulo(tipo)
		i.CodigoLocalIncidencia = int64Ptr(localIncidencia)
		i.CodigoLocalFornecimentoDFE = int64Ptr(localFornecimento)
		i.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, i)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer indicadores de operação", err)
	}
	return out, nil
}

// ListarServicosLC116 devolve os itens da LC 116/2003 vigentes na data.
func (c *Catalogo) ListarServicosLC116(ctx context.Context, data string) ([]ServicoLC116, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT LSLC_CD, LSLC_DESCRICAO, substr(LSLC_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(LSLC_FIM_VIGENCIA, 1, 10), ''), '')
		FROM LISTA_SERVICOS_LC_116
		WHERE ? BETWEEN substr(LSLC_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(LSLC_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY LSLC_CD`, data)
	if err != nil {
		return nil, erroConsulta("listar serviços da LC 116", err)
	}
	defer rows.Close()
	out := make([]ServicoLC116, 0)
	for rows.Next() {
		var s ServicoLC116
		var inicio, fim string
		if err := rows.Scan(&s.Codigo, &s.Descricao, &inicio, &fim); err != nil {
			return nil, erroConsulta("ler serviço da LC 116", err)
		}
		s.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer serviços da LC 116", err)
	}
	return out, nil
}

// ListarAtividadesSimplesNacional devolve as atividades do Simples Nacional
// vigentes na data.
func (c *Catalogo) ListarAtividadesSimplesNacional(ctx context.Context, data string) ([]AtividadeSimplesNacional, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT ATSN_ID, ATSN_ORDEM, ATSN_DESCRICAO, ATSN_ANEXO_SEM_FATOR_R,
		       ATSN_ANEXO_COM_FATOR_R, ATSN_ROTULO, ATSN_ROTULO_CURTO, ATSN_CATIVSN,
		       ATSN_IN_NAO_TRIBUTAVEL, ATSN_IN_ISS_NO_SIMPLES,
		       ATSN_IN_ADMITE_BENEFICIO_MUNICIPAL,
		       substr(ATSN_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(ATSN_FIM_VIGENCIA, 1, 10), ''), '')
		FROM ATIVIDADE_SIMPLES_NACIONAL
		WHERE ? BETWEEN substr(ATSN_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(ATSN_FIM_VIGENCIA, 1, 10), ''), '`+fimAberto+`')
		ORDER BY ATSN_ORDEM, ATSN_ID`, data)
	if err != nil {
		return nil, erroConsulta("listar atividades do Simples Nacional", err)
	}
	defer rows.Close()
	out := make([]AtividadeSimplesNacional, 0)
	for rows.Next() {
		var a AtividadeSimplesNacional
		var anexoSem, anexoCom, cativ sql.NullString
		var nao, iss, beneficio int
		var inicio, fim string
		if err := rows.Scan(&a.ID, &a.Ordem, &a.Descricao, &anexoSem, &anexoCom,
			&a.Rotulo, &a.RotuloCurto, &cativ, &nao, &iss, &beneficio,
			&inicio, &fim); err != nil {
			return nil, erroConsulta("ler atividade do Simples Nacional", err)
		}
		a.AnexoSemFatorR = textoNaoNulo(anexoSem)
		a.AnexoComFatorR = textoNaoNulo(anexoCom)
		a.CativSN = textoNaoNulo(cativ)
		a.NaoTributavel = nao != 0
		a.ISSNoSimples = iss != 0
		a.AdmiteBeneficioMunicipal = beneficio != 0
		a.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer atividades do Simples Nacional", err)
	}
	return out, nil
}

// ListarSituacoesTributarias devolve as situações tributárias vigentes na
// data. tributoID zero lista todas; positivo filtra pelo tributo vinculado.
func (c *Catalogo) ListarSituacoesTributarias(ctx context.Context, tributoID int64, data string) ([]SituacaoTributaria, error) {
	if err := c.validarPronto(); err != nil {
		return nil, err
	}
	if err := validarData(data); err != nil {
		return nil, err
	}
	if tributoID < 0 {
		return nil, fmt.Errorf("%w: tributo id não pode ser negativo", ErrEntradaInvalida)
	}
	query := `
		SELECT s.SITR_ID, s.SITR_CD, s.SITR_DESCRICAO,
		       s.SITR_IND_GIBSCBS, s.SITR_IND_GIBSCBSMONO, s.SITR_IND_GRED,
		       s.SITR_IND_GDIF, s.SITR_IND_GTRANSFCRED, s.SITR_IND_GCREDPRESIBSZFM,
		       s.SITR_IND_GAJUSTECOMPET,
		       substr(s.SITR_INICIO_VIGENCIA, 1, 10), COALESCE(NULLIF(substr(s.SITR_FIM_VIGENCIA, 1, 10), ''), '')
		FROM SITUACAO_TRIBUTARIA s
		WHERE ? BETWEEN substr(s.SITR_INICIO_VIGENCIA, 1, 10) AND COALESCE(NULLIF(substr(s.SITR_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')`
	args := []any{data}
	if tributoID > 0 {
		query += `
		  AND EXISTS (
		      SELECT 1
		      FROM TRIBUTO_SITUACAO_TRIBUTARIA tst
		      JOIN TRIBUTO tb ON tb.TBTO_ID = tst.TRST_TBTO_ID
		      WHERE tst.TRST_SITR_ID = s.SITR_ID
		        AND tb.TBTO_ID = ?
		        AND ? BETWEEN substr(tst.TRST_INICIO_VIGENCIA, 1, 10)
		                  AND COALESCE(NULLIF(substr(tst.TRST_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
		        AND ? BETWEEN substr(tb.TBTO_INICIO_VIGENCIA, 1, 10)
		                  AND COALESCE(NULLIF(substr(tb.TBTO_FIM_VIGENCIA, 1, 10), ''), '` + fimAberto + `')
		  )`
		args = append(args, tributoID, data, data)
	}
	query += ` ORDER BY s.SITR_CD`

	rows, err := c.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, erroConsulta("listar situações tributárias", err)
	}
	defer rows.Close()
	out := make([]SituacaoTributaria, 0)
	for rows.Next() {
		var s SituacaoTributaria
		var gIbs, gMono, gRed, gDif, gTransf, gCred, gAjuste int
		var inicio, fim string
		if err := rows.Scan(&s.ID, &s.Codigo, &s.Descricao,
			&gIbs, &gMono, &gRed, &gDif, &gTransf, &gCred, &gAjuste,
			&inicio, &fim); err != nil {
			return nil, erroConsulta("ler situação tributária", err)
		}
		s.IndGIBSCBS = gIbs != 0
		s.IndGIBSCBSMono = gMono != 0
		s.IndGRed = gRed != 0
		s.IndGDif = gDif != 0
		s.IndGTransfCred = gTransf != 0
		s.IndGCredPresIBSZFM = gCred != 0
		s.IndGAjusteCompet = gAjuste != 0
		s.Vigencia = Vigencia{Inicio: inicio, Fim: fim}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, erroConsulta("percorrer situações tributárias", err)
	}
	return out, nil
}
