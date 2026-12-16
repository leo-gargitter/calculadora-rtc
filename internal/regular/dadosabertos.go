package regular

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/versao"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

type ufAberta struct {
	Sigla  string `json:"sigla"`
	Nome   string `json:"nome"`
	Codigo int64  `json:"codigo"`
}

type municipioAberto struct {
	Codigo int64  `json:"codigo"`
	Nome   string `json:"nome"`
}

type situacaoTributariaAberta struct {
	ID        int64  `json:"id"`
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
}

type aliquotaAberta struct {
	AliquotaReferencia NumeroJSON  `json:"aliquotaReferencia"`
	AliquotaPropria    *NumeroJSON `json:"aliquotaPropria,omitempty"`
	FormaAplicacao     *string     `json:"formaAplicacao,omitempty"`
}

type ncmAberto struct {
	TributadoPeloImpostoSeletivo bool        `json:"tributadoPeloImpostoSeletivo"`
	TemAliquotaAdValorem         bool        `json:"temAliquotaAdValorem"`
	TemAliquotaAdRem             bool        `json:"temAliquotaAdRem"`
	AliquotaAdValorem            *NumeroJSON `json:"aliquotaAdValorem,omitempty"`
	AliquotaAdRem                *NumeroJSON `json:"aliquotaAdRem,omitempty"`
	Capitulo                     *string     `json:"capitulo,omitempty"`
	Posicao                      *string     `json:"posicao,omitempty"`
	Subposicao                   *string     `json:"subposicao,omitempty"`
	Item                         *string     `json:"item,omitempty"`
	Subitem                      *string     `json:"subitem,omitempty"`
	Unidade                      *string     `json:"unidade,omitempty"`
}

type ncmVigenciaAberto struct {
	NCM       string `json:"ncm"`
	Descricao string `json:"descricao"`
}

type nbsAberto struct {
	TributadoPeloImpostoSeletivo bool        `json:"tributadoPeloImpostoSeletivo"`
	TemAliquotaAdValorem         bool        `json:"temAliquotaAdValorem"`
	AliquotaAdValorem            *NumeroJSON `json:"aliquotaAdValorem,omitempty"`
	Capitulo                     *string     `json:"capitulo,omitempty"`
	Posicao                      *string     `json:"posicao,omitempty"`
	Subposicao1                  *string     `json:"subposicao1,omitempty"`
	Subposicao2                  *string     `json:"subposicao2,omitempty"`
	Item                         *string     `json:"item,omitempty"`
}

type nbsListaAberto struct {
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
}

type aplicavelAberto struct {
	CClassTrib                string `json:"cClassTrib"`
	NBS                       string `json:"nbs,omitempty"`
	NCM                       string `json:"ncm,omitempty"`
	DataOcorrenciaFatoGerador string `json:"dataOcorrenciaFatoGerador"`
	Valido                    bool   `json:"valido"`
}

type nomenclaturaAberto struct {
	SiglaDFe     string `json:"siglaDfe"`
	CClassTrib   string `json:"cClassTrib"`
	Data         string `json:"data"`
	Nomenclatura string `json:"nomenclatura"`
	Obrigatorio  bool   `json:"obrigatorio"`
	NcmOpcional  bool   `json:"ncmOpcional"`
	NbsOpcional  bool   `json:"nbsOpcional"`
}

type versaoAberto struct {
	VersaoApp          string `json:"versaoApp"`
	DescricaoVersaoApp string `json:"descricaoVersaoApp"`
	VersaoDB           string `json:"versaoDb"`
	DescricaoVersaoDB  string `json:"descricaoVersaoDb"`
	DataVersaoDB       string `json:"dataVersaoDb"`
	Ambiente           string `json:"ambiente"`
}

type transferenciaAberta struct {
	Valor          NumeroJSON `json:"valor"`
	InicioVigencia string     `json:"inicioVigencia"`
	FimVigencia    *string    `json:"fimVigencia,omitempty"`
}

type valorVigenciaAberto struct {
	Valor          NumeroJSON `json:"valor"`
	InicioVigencia string     `json:"inicioVigencia"`
	FimVigencia    *string    `json:"fimVigencia,omitempty"`
}

func avisoSimulado(r regime.Resultado, data string) regime.Resultado {
	if data >= "2027-01-01" {
		if r.Cabecalhos == nil {
			r.Cabecalhos = map[string]string{}
		}
		r.Cabecalhos["x-warning-dados-simulados"] = "1"
	}
	return r
}

func (s *Servico) processarDadosAbertos(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	if s == nil || s.Catalogo == nil {
		return regime.Resultado{}, erroInterno("catálogo indisponível")
	}
	switch req.Operacao {
	case "consultarUfs":
		return s.abertosUFs(ctx)
	case "consultarMunicipiosPorSiglaUf":
		return s.abertosMunicipios(ctx, req)
	case "consultarCstsComClassificacoesCbsIbs":
		return s.abertosCsts(ctx, req, 2, true)
	case "consultarClassificacoesTributariasPorIdSituacaoTributaria":
		return s.abertosClassificacoesPorSituacao(ctx, req)
	case "listarPorCstImpostoSeletivo":
		return s.abertosClassificacoesPorCST(ctx, req, "IS")
	case "listarPorCstCbsIbs":
		return s.abertosClassificacoesPorCST(ctx, req, "CBS")
	case "consultarClassificacaoTributariaCbsIbsPorCodigo":
		return s.abertosClassificacaoPorCodigo(ctx, req, 2)
	case "consultarClassificacaoTributariaIsPorCodigo":
		return s.abertosClassificacaoPorCodigo(ctx, req, 1)
	case "consultarClassificacoesTributariasCbsIbs":
		return s.abertosClassificacoes(ctx, req, "CBS")
	case "consultarClassificacoesTributariasCbsIbsPorAtores":
		return s.abertosClassificacoesPorAtores(ctx, req)
	case "consultarClassificacoesTributariasImpostoSeletivo":
		return s.abertosClassificacoes(ctx, req, "IS")
	case "listarClassificacoesTributariasPorNbs":
		return s.abertosClassificacoesPorNBS(ctx, req)
	case "consultarSituacoesTributariasImpostoSeletivo":
		return s.abertosSituacoesIS(ctx, req)
	case "consultarNcm":
		return s.abertosNCM(ctx, req)
	case "consultarNcmsVigentes":
		return s.abertosNCMsVigentes(ctx, req)
	case "consultarNbs":
		return s.abertosNBS(ctx, req)
	case "listarNbs":
		return s.abertosListarNBS(ctx, req)
	case "listarNbsAplicaveisPorClassificacao":
		return s.abertosNBSAplicaveis(ctx, req)
	case "consultarFundamentacoesLegais":
		return s.abertosFundamentacoes(ctx, req)
	case "consultarAliquotaUniao":
		return s.abertosAliquota(ctx, req, catalogo.TributoCBS)
	case "consultarAliquotaUf":
		return s.abertosAliquota(ctx, req, catalogo.TributoIBSUF)
	case "consultarAliquotaMunicipio":
		return s.abertosAliquota(ctx, req, catalogo.TributoIBSMun)
	case "consultarValidadeDfeClassificacaoTributaria":
		return s.abertosValidadeDFe(ctx, req)
	case "consultarCstsComClassificacoesIs":
		return s.abertosCsts(ctx, req, 1, false)
	case "consultarTiposDfeAgrupados":
		return s.abertosGruposDFe(ctx, req)
	case "consultarVersaoDadosAbertos":
		return s.abertosVersao()
	case "consultarRedutoresCompraGovernamental":
		return s.abertosRedutores(ctx)
	case "consultarTransferenciasCBS":
		return s.abertosTransferenciasCBS(ctx)
	case "consultarTransferenciasIBS":
		return s.abertosTransferenciasIBS()
	case "consultarNomenclatura":
		return s.abertosNomenclatura(ctx, req)
	case "consultarAtoresAgrupados":
		return s.abertosAtores(ctx, req)
	case "validarNbsAplicavel":
		return s.abertosValidarNBS(ctx, req)
	case "validarNcmAplicavel":
		return s.abertosValidarNCM(ctx, req)
	default:
		return regime.Resultado{}, novoErro("REG-090", "", titulosErro["REG-090"])
	}
}

func (s *Servico) agora() time.Time {
	if s != nil && s.Relogio != nil {
		return s.Relogio()
	}
	return time.Now()
}

func paramDataObrigatoria(req regime.Requisicao, nome string) (string, error) {
	data := strings.TrimSpace(req.Parametros[nome])
	if err := validarDataISO(data); err != nil {
		return "", erroCampoInvalido("Parâmetro obrigatório/inválido: " + nome)
	}
	return data, nil
}

func (s *Servico) abertosUFs(ctx context.Context) (regime.Resultado, error) {
	ufs, err := s.Catalogo.ListarUFs(ctx)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar UFs")
	}
	out := make([]ufAberta, 0, len(ufs))
	for _, u := range ufs {
		out = append(out, ufAberta{Sigla: u.Sigla, Nome: u.Nome, Codigo: u.Codigo})
	}
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) abertosMunicipios(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	sigla := strings.TrimSpace(req.Parametros["siglaUf"])
	if sigla == "" {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório: siglaUf")
	}
	municipios, err := s.Catalogo.ListarMunicipiosAbertos(ctx, sigla)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar municípios")
	}
	out := make([]municipioAberto, 0, len(municipios))
	for _, m := range municipios {
		out = append(out, municipioAberto{Codigo: m.Codigo, Nome: m.Nome})
	}
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) abertosCsts(ctx context.Context, req regime.Requisicao, tributoID int64, cbs bool) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	sigla := strings.TrimSpace(req.Parametros["siglaDfe"])
	if !cbs && sigla != "" {
		normalizada := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(sigla, " ", ""), "-", ""), "_", ""))
		if normalizada != "NFE" && normalizada != "NFCE" {
			return resultadoJSON(http.StatusOK, []catalogo.SituacaoAninhadaAberta{})
		}
	}
	itens, err := s.Catalogo.ListarSituacoesComClassificacoes(ctx, data, tributoID, sigla)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar situações tributárias")
	}
	return resultadoJSON(http.StatusOK, itens)
}

func (s *Servico) abertosClassificacoesPorSituacao(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	idTexto := strings.TrimSpace(req.Parametros["idSituacaoTributaria"])
	id, err := strconv.ParseInt(idTexto, 10, 64)
	if err != nil || id <= 0 {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório/inválido: idSituacaoTributaria")
	}
	itens, err := s.Catalogo.ListarClassificacoesAbertas(ctx, data, catalogo.FiltroClassificacaoAberta{SituacaoID: id})
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar classificações")
	}
	return resultadoJSON(http.StatusOK, itens)
}

func (s *Servico) abertosClassificacoesPorCST(ctx context.Context, req regime.Requisicao, tributoSigla string) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	cst := strings.TrimSpace(req.Parametros["cst"])
	if cst == "" {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório: cst")
	}
	itens, err := s.Catalogo.ListarClassificacoesAbertas(ctx, data, catalogo.FiltroClassificacaoAberta{CST: cst, TributoSigla: tributoSigla})
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar classificações")
	}
	return resultadoJSON(http.StatusOK, itens)
}

func (s *Servico) abertosClassificacaoPorCodigo(ctx context.Context, req regime.Requisicao, tributoID int64) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	codigo := strings.TrimSpace(req.Parametros["cClassTrib"])
	if codigo == "" {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório: cClassTrib")
	}
	cl, err := s.Catalogo.ConsultarClassificacaoAbertaPorCodigo(ctx, codigo, tributoID, data)
	if err != nil {
		if errors.Is(err, catalogo.ErrNaoEncontrado) {
			return regime.Resultado{}, novoErro("REG-005", "cClassTrib", fmt.Sprintf("A classificação tributária %s não foi localizada na base vigente para a data.", codigo))
		}
		return regime.Resultado{}, erroInterno("falha ao consultar classificação")
	}
	return resultadoJSON(http.StatusOK, cl)
}

func (s *Servico) abertosClassificacoes(ctx context.Context, req regime.Requisicao, tributoSigla string) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	itens, err := s.Catalogo.ListarClassificacoesAbertas(ctx, data, catalogo.FiltroClassificacaoAberta{TributoSigla: tributoSigla})
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar classificações")
	}
	res, err := resultadoJSON(http.StatusOK, itens)
	if err != nil {
		return regime.Resultado{}, err
	}
	if tributoSigla == "IS" {
		res = avisoSimulado(res, data)
	}
	return res, nil
}

func (s *Servico) abertosClassificacoesPorAtores(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	filtro := catalogo.FiltroClassificacaoAberta{TributoSigla: "CBS", SiglaDFe: strings.TrimSpace(req.Parametros["siglaDfe"])}
	if v := strings.TrimSpace(req.Parametros["fornecedor"]); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id < 0 {
			return regime.Resultado{}, erroCampoInvalido("Parâmetro inválido: fornecedor")
		}
		filtro.Fornecedor = id
	}
	if v := strings.TrimSpace(req.Parametros["adquirente"]); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id < 0 {
			return regime.Resultado{}, erroCampoInvalido("Parâmetro inválido: adquirente")
		}
		filtro.Adquirente = id
	}
	itens, err := s.Catalogo.ListarClassificacoesAbertas(ctx, data, filtro)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar classificações")
	}
	return resultadoJSON(http.StatusOK, itens)
}

func (s *Servico) abertosClassificacoesPorNBS(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	nbs := strings.TrimSpace(req.Parametros["nbs"])
	if nbs == "" {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório: nbs")
	}
	existe, err := s.Catalogo.ExisteNBS(ctx, nbs, data)
	if err != nil {
		if strings.Contains(err.Error(), catalogo.ErrEntradaInvalida.Error()) {
			return regime.Resultado{}, novoErro("REG-003", "nbs", fmt.Sprintf("NBS %s não encontrada.", nbs))
		}
		return regime.Resultado{}, erroInterno("falha ao consultar NBS")
	}
	if !existe {
		return regime.Resultado{}, novoErro("REG-003", "nbs", fmt.Sprintf("NBS %s não encontrada.", nbs))
	}
	vinculados, err := s.Catalogo.ListarClassificacoesVinculadasPorNBS(ctx, nbs, data)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar classificações por NBS")
	}
	semVinculo, err := s.Catalogo.ListarClassificacoesServicoSemVinculoNBS(ctx, data)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar classificações de serviço")
	}
	out := append(append([]string{}, vinculados...), semVinculo...)
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) abertosSituacoesIS(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	itens, err := s.Catalogo.ListarSituacoesTributarias(ctx, catalogo.TributoIS, data)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar situações tributárias")
	}
	out := make([]situacaoTributariaAberta, 0, len(itens))
	for _, i := range itens {
		out = append(out, situacaoTributariaAberta{ID: i.ID, Codigo: i.Codigo, Descricao: i.Descricao})
	}
	return resultadoJSON(http.StatusOK, out)
}

func descricaoOpcional(fn func() (string, error)) *string {
	v, err := fn()
	if err != nil || strings.TrimSpace(v) == "" {
		return nil
	}
	return &v
}

func numeroOpcional(v *string) *NumeroJSON {
	if v == nil || strings.TrimSpace(*v) == "" {
		return nil
	}
	n := NumeroJSON(*v)
	return &n
}

func (s *Servico) abertosNCM(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	ncm := strings.TrimSpace(req.Parametros["ncm"])
	if ncm == "" || !apenasDigitos(ncm) {
		return regime.Resultado{}, erroCampoInvalido("O campo NCM deve conter somente dígitos.")
	}
	existe, err := s.Catalogo.ExisteNCM(ctx, ncm, data)
	if err != nil {
		if strings.Contains(err.Error(), catalogo.ErrEntradaInvalida.Error()) {
			return regime.Resultado{}, erroCampoInvalido("O campo NCM deve conter somente dígitos.")
		}
		return regime.Resultado{}, erroInterno("falha ao consultar NCM")
	}
	if !existe {
		return regime.Resultado{}, novoErro("REG-002", "ncm", fmt.Sprintf("NCM %s não encontrada.", ncm))
	}
	adValorem, erroAdValorem := s.Catalogo.ConsultarAliquotaAdValoremProduto(ctx, ncm, catalogo.TributoIS, data)
	if erroAdValorem != nil && !errors.Is(erroAdValorem, catalogo.ErrNaoEncontrado) {
		return regime.Resultado{}, erroInterno("falha ao consultar alíquota ad valorem")
	}
	adRem, erroAdRem := s.Catalogo.ConsultarAliquotaAdRemProduto(ctx, ncm, catalogo.TributoIS, data)
	if erroAdRem != nil && !errors.Is(erroAdRem, catalogo.ErrNaoEncontrado) {
		return regime.Resultado{}, erroInterno("falha ao consultar alíquota ad rem")
	}
	temAdValorem := erroAdValorem == nil
	temAdRem := erroAdRem == nil
	out := ncmAberto{
		TributadoPeloImpostoSeletivo: temAdValorem || temAdRem,
		TemAliquotaAdValorem:         temAdValorem,
		TemAliquotaAdRem:             temAdRem,
		Capitulo:                     descricaoOpcional(func() (string, error) { return s.Catalogo.DescricaoNCM(ctx, ncm, 2, data) }),
		Posicao:                      descricaoOpcional(func() (string, error) { return s.Catalogo.DescricaoNCM(ctx, ncm, 4, data) }),
		Subposicao:                   descricaoOpcional(func() (string, error) { return s.Catalogo.DescricaoNCM(ctx, ncm, 6, data) }),
		Item:                         descricaoOpcional(func() (string, error) { return s.Catalogo.DescricaoNCM(ctx, ncm, 7, data) }),
		Subitem:                      descricaoOpcional(func() (string, error) { return s.Catalogo.DescricaoNCM(ctx, ncm, 8, data) }),
	}
	if temAdValorem {
		out.AliquotaAdValorem = numeroOpcional(adValorem.Valor)
	}
	if temAdRem {
		out.AliquotaAdRem = numeroOpcional(adRem.Valor)
		u := adRem.UnidadeSigla
		out.Unidade = &u
	}
	res, err := resultadoJSON(http.StatusOK, out)
	if err != nil {
		return regime.Resultado{}, err
	}
	if out.TributadoPeloImpostoSeletivo {
		res = avisoSimulado(res, data)
	}
	return res, nil
}

func (s *Servico) abertosNCMsVigentes(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	itens, err := s.Catalogo.ListarNCM(ctx, data)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar NCMs vigentes")
	}
	out := make([]ncmVigenciaAberto, 0, len(itens))
	for _, n := range itens {
		out = append(out, ncmVigenciaAberto{NCM: n.Codigo, Descricao: n.Descricao})
	}
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) abertosNBS(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	nbs := strings.TrimSpace(req.Parametros["nbs"])
	if nbs == "" || !apenasDigitos(nbs) {
		return regime.Resultado{}, erroCampoInvalido("O campo NBS deve conter somente dígitos.")
	}
	existe, err := s.Catalogo.ExisteNBS(ctx, nbs, data)
	if err != nil {
		if strings.Contains(err.Error(), catalogo.ErrEntradaInvalida.Error()) {
			return regime.Resultado{}, erroCampoInvalido("O campo NBS deve conter somente dígitos.")
		}
		return regime.Resultado{}, erroInterno("falha ao consultar NBS")
	}
	if !existe {
		return regime.Resultado{}, novoErro("REG-003", "nbs", fmt.Sprintf("NBS %s não encontrada.", nbs))
	}
	adValorem, erroAdValorem := s.Catalogo.ConsultarAliquotaAdValoremServico(ctx, nbs, catalogo.TributoIS, 0, data)
	if erroAdValorem != nil && !errors.Is(erroAdValorem, catalogo.ErrNaoEncontrado) {
		return regime.Resultado{}, erroInterno("falha ao consultar alíquota ad valorem")
	}
	temAdValorem := erroAdValorem == nil
	out := nbsAberto{
		TributadoPeloImpostoSeletivo: temAdValorem,
		TemAliquotaAdValorem:         temAdValorem,
		Capitulo:                     descricaoOpcional(func() (string, error) { return s.Catalogo.DescricaoNBSPrefixo(ctx, nbs, 5, data) }),
		Posicao:                      descricaoOpcional(func() (string, error) { return s.Catalogo.DescricaoNBSPrefixo(ctx, nbs, 6, data) }),
		Subposicao1:                  descricaoOpcional(func() (string, error) { return s.Catalogo.DescricaoNBSPrefixo(ctx, nbs, 7, data) }),
		Subposicao2:                  descricaoOpcional(func() (string, error) { return s.Catalogo.DescricaoNBSPrefixo(ctx, nbs, 8, data) }),
		Item:                         descricaoOpcional(func() (string, error) { return s.Catalogo.DescricaoNBSPrefixo(ctx, nbs, 9, data) }),
	}
	if temAdValorem {
		out.AliquotaAdValorem = numeroOpcional(adValorem.Valor)
	}
	res, err := resultadoJSON(http.StatusOK, out)
	if err != nil {
		return regime.Resultado{}, err
	}
	if out.TributadoPeloImpostoSeletivo {
		res = avisoSimulado(res, data)
	}
	return res, nil
}

func (s *Servico) abertosListarNBS(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	itens, err := s.Catalogo.ListarNBS(ctx, data)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar NBS")
	}
	out := make([]nbsListaAberto, 0, len(itens))
	for _, n := range itens {
		out = append(out, nbsListaAberto{Codigo: n.Codigo, Descricao: n.Descricao})
	}
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) abertosNBSAplicaveis(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	codigo := strings.TrimSpace(req.Parametros["cClassTrib"])
	if codigo == "" {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório: cClassTrib")
	}
	cl, err := s.Catalogo.ConsultarClassificacaoAbertaPorCodigo(ctx, codigo, 2, data)
	if err != nil {
		return regime.Resultado{}, novoErro("REG-005", "cClassTrib", fmt.Sprintf("A classificação tributária %s não foi localizada na base vigente para a data.", codigo))
	}
	if !strings.Contains(cl.Nomenclatura, "NBS") {
		return resultadoJSON(http.StatusOK, []nbsListaAberto{})
	}
	temVinculo, err := s.Catalogo.ExisteVinculoNBSClassificacao(ctx, cl.ID)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao consultar vínculo de NBS")
	}
	var itens []catalogo.NBS
	if !temVinculo {
		itens, err = s.Catalogo.ListarNBS(ctx, data)
	} else {
		itens, err = s.Catalogo.ListarNBSAplicaveisClassificacao(ctx, cl.ID, data)
	}
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar NBS aplicáveis")
	}
	out := make([]nbsListaAberto, 0, len(itens))
	for _, n := range itens {
		out = append(out, nbsListaAberto{Codigo: n.Codigo, Descricao: n.Descricao})
	}
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) abertosFundamentacoes(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	itens, err := s.Catalogo.ListarFundamentacoesLegaisAbertas(ctx, data)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar fundamentações legais")
	}
	return resultadoJSON(http.StatusOK, itens)
}

func (s *Servico) abertosAliquota(ctx context.Context, req regime.Requisicao, tributoID int64) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	var uf, mun int64
	switch tributoID {
	case catalogo.TributoIBSUF:
		v := strings.TrimSpace(req.Parametros["codigoUf"])
		uf, err = strconv.ParseInt(v, 10, 64)
		if err != nil || uf <= 0 {
			return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório/inválido: codigoUf")
		}
	case catalogo.TributoIBSMun:
		v := strings.TrimSpace(req.Parametros["codigoMunicipio"])
		mun, err = strconv.ParseInt(v, 10, 64)
		if err != nil || mun <= 0 {
			return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório/inválido: codigoMunicipio")
		}
	}
	a, err := s.Catalogo.ConsultarAliquotaPadrao(ctx, tributoID, uf, mun, data)
	if err != nil {
		if errors.Is(err, catalogo.ErrNaoEncontrado) {
			return regime.Resultado{}, novoErro("REG-023", "", "Alíquota não encontrada para os parâmetros informados.")
		}
		return regime.Resultado{}, erroInterno("falha ao consultar alíquota")
	}
	out := aliquotaAberta{AliquotaReferencia: NumeroJSON(a.ValorReferencia)}
	if a.ValorProprio != nil && strings.TrimSpace(*a.ValorProprio) != "" {
		v := NumeroJSON(*a.ValorProprio)
		out.AliquotaPropria = &v
		if a.FormaAplicacao != "" {
			forma := a.FormaAplicacao
			out.FormaAplicacao = &forma
		}
	}
	res, err := resultadoJSON(http.StatusOK, out)
	if err != nil {
		return regime.Resultado{}, err
	}
	return avisoSimulado(res, data), nil
}

func (s *Servico) abertosValidadeDFe(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	sigla := strings.TrimSpace(req.Parametros["siglaDfe"])
	codigo := strings.TrimSpace(req.Parametros["cClassTrib"])
	if sigla == "" || codigo == "" {
		return regime.Resultado{}, erroCampoInvalido("Parâmetros obrigatórios: siglaDfe e cClassTrib")
	}
	out, err := s.Catalogo.ConsultarValidadeDFeClassificacaoAberta(ctx, sigla, codigo, data)
	if err != nil {
		if errors.Is(err, catalogo.ErrNaoEncontrado) {
			return regime.Resultado{}, novoErro("REG-005", "cClassTrib", fmt.Sprintf("A classificação tributária %s não foi localizada na base vigente para a data.", codigo))
		}
		return regime.Resultado{}, erroInterno("falha ao consultar validade de DF-e")
	}
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) abertosGruposDFe(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data := strings.TrimSpace(req.Parametros["data"])
	if data == "" {
		data = s.agora().Format("2006-01-02")
	}
	if err := validarDataISO(data); err != nil {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro inválido: data")
	}
	itens, err := s.Catalogo.ListarGruposDFeAbertos(ctx, data)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar grupos de DF-e")
	}
	return resultadoJSON(http.StatusOK, itens)
}

func (s *Servico) abertosVersao() (regime.Resultado, error) {
	info := s.Catalogo.Info()
	descricaoApp := versao.Version
	versaoApp := descricaoApp
	if i := strings.Index(descricaoApp, "-SNAPSHOT-"); i >= 0 && i+len("-SNAPSHOT-") < len(descricaoApp) {
		versaoApp = descricaoApp[i+1:]
	}
	data := info.Data
	if len(data) >= 10 {
		data = data[:10]
	}
	ambiente := strings.TrimSpace(os.Getenv("RTC_AMBIENTE"))
	if ambiente == "" {
		ambiente = "online"
	}
	return resultadoJSON(http.StatusOK, versaoAberto{
		VersaoApp:          versaoApp,
		DescricaoVersaoApp: descricaoApp,
		VersaoDB:           info.Versao,
		DescricaoVersaoDB:  info.Descricao,
		DataVersaoDB:       data,
		Ambiente:           ambiente,
	})
}

func (s *Servico) abertosRedutores(ctx context.Context) (regime.Resultado, error) {
	itens, err := s.Catalogo.ListarRedutoresCompraGovernamentalAbertos(ctx)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar redutores de compra governamental")
	}
	out := make([]valorVigenciaAberto, 0, len(itens))
	for _, i := range itens {
		out = append(out, valorVigenciaAberto{Valor: NumeroJSON(i.Valor), InicioVigencia: i.InicioVigencia, FimVigencia: i.FimVigencia})
	}
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) abertosTransferenciasCBS(ctx context.Context) (regime.Resultado, error) {
	itens, err := s.Catalogo.ListarTransferenciasCBSAbertas(ctx)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar transferências de CBS")
	}
	out := make([]transferenciaAberta, 0, len(itens))
	for _, i := range itens {
		out = append(out, transferenciaAberta{Valor: NumeroJSON(i.Valor), InicioVigencia: i.InicioVigencia, FimVigencia: i.FimVigencia})
	}
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) abertosTransferenciasIBS() (regime.Resultado, error) {
	fim := "2026-12-31"
	out := []transferenciaAberta{
		{Valor: NumeroJSON("0"), InicioVigencia: "2026-01-01", FimVigencia: &fim},
		{Valor: NumeroJSON("100"), InicioVigencia: "2027-01-01"},
	}
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) abertosNomenclatura(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	sigla := strings.TrimSpace(req.Parametros["siglaDfe"])
	codigo := strings.TrimSpace(req.Parametros["cClassTrib"])
	if sigla == "" || codigo == "" {
		return regime.Resultado{}, erroCampoInvalido("Parâmetros obrigatórios: siglaDfe e cClassTrib")
	}
	normalizada := strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "_", "").Replace(sigla))
	if !siglaDFeConhecida(normalizada) {
		return regime.Resultado{}, erroCampoInvalido("Sigla de DF-e inválida: " + sigla)
	}
	cl, err := s.Catalogo.ConsultarClassificacaoAbertaPorCodigo(ctx, codigo, 2, data)
	if err != nil {
		if errors.Is(err, catalogo.ErrNaoEncontrado) {
			return regime.Resultado{}, novoErro("REG-005", "cClassTrib", fmt.Sprintf("A classificação tributária %s não foi localizada na base vigente para a data.", codigo))
		}
		return regime.Resultado{}, erroInterno("falha ao consultar classificação")
	}
	compativel := false
	for _, t := range cl.TiposDFeClassificacao {
		if normalizarSigla(t.Sigla) == normalizada {
			compativel = true
			break
		}
	}
	resultado := "SEM"
	if compativel {
		ncmAplicavel, err := s.Catalogo.TemVinculoNCMClassificacao(ctx, cl.ID, data)
		if err != nil {
			return regime.Resultado{}, erroInterno("falha ao verificar vínculo NCM")
		}
		nbsAplicavel, err := s.Catalogo.TemVinculoNBSClassificacao(ctx, cl.ID, data)
		if err != nil {
			return regime.Resultado{}, erroInterno("falha ao verificar vínculo NBS")
		}
		switch {
		case codigo == "200038" || codigo == "515001":
			if normalizada == "NFE" || normalizada == "NFCE" {
				resultado = "EXCECAO_NCM"
			} else if normalizada == "NFSE" {
				resultado = "EXCECAO_NBS"
			}
		case normalizada == "NFE" || normalizada == "NFCE":
			if ncmAplicavel {
				resultado = "NCM"
			}
		case normalizada == "NFSE":
			if ncmAplicavel && nbsAplicavel {
				resultado = "MISTO"
			} else if ncmAplicavel {
				resultado = "NCM"
			} else if nbsAplicavel {
				resultado = "NBS"
			}
		}
	}
	sem := resultado == "SEM"
	out := nomenclaturaAberto{
		SiglaDFe: sigla, CClassTrib: codigo, Data: data,
		Nomenclatura: resultado, Obrigatorio: !sem,
		NcmOpcional: sem && (normalizada == "NFE" || normalizada == "NFCE"),
		NbsOpcional: sem && normalizada == "NFSE",
	}
	return resultadoJSON(http.StatusOK, out)
}

var siglasDFeConhecidas = map[string]bool{
	"NFEABI": true, "NFE": true, "NFCE": true, "CTE": true, "CTEOS": true,
	"CTESIMPLIFICADO": true, "BPE": true, "BPETA": true, "BPETM": true,
	"NF3E": true, "NFSE": true, "NFSEVIA": true, "NFCOM": true, "DERE": true,
	"DIR": true, "DUIMP": true, "NFAG": true, "NFGAS": true,
}

func siglaDFeConhecida(normalizada string) bool { return siglasDFeConhecidas[normalizada] }

func (s *Servico) abertosAtores(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "data")
	if err != nil {
		return regime.Resultado{}, err
	}
	papel := strings.TrimSpace(req.Parametros["papel"])
	if papel != "" {
		switch strings.ToUpper(papel) {
		case "FORNECEDOR":
			papel = "FORNECEDOR"
		case "ADQUIRENTE":
			papel = "ADQUIRENTE"
		default:
			return regime.Resultado{}, erroCampoInvalido("Parâmetro inválido: papel")
		}
	}
	itens, err := s.Catalogo.ListarGruposAtorAbertos(ctx, data, papel)
	if err != nil {
		if strings.Contains(err.Error(), catalogo.ErrEntradaInvalida.Error()) {
			return regime.Resultado{}, erroCampoInvalido("Parâmetro inválido: papel")
		}
		return regime.Resultado{}, erroInterno("falha ao listar atores")
	}
	return resultadoJSON(http.StatusOK, itens)
}

func (s *Servico) abertosValidarNBS(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "dataOcorrenciaFatoGerador")
	if err != nil {
		return regime.Resultado{}, err
	}
	codigo := strings.TrimSpace(req.Parametros["cClassTrib"])
	nbs := strings.TrimSpace(req.Parametros["nbs"])
	if codigo == "" {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório: cClassTrib")
	}
	if !apenasDigitos(nbs) {
		return regime.Resultado{}, erroCampoInvalido("O campo NBS deve conter somente dígitos.")
	}
	if len(nbs) != 9 {
		return regime.Resultado{}, erroCampoInvalido("O campo NBS deve ter exatamente 9 dígitos.")
	}
	cl, err := s.Catalogo.ConsultarClassificacaoAbertaPorCodigo(ctx, codigo, 2, data)
	if err != nil {
		return regime.Resultado{}, novoErro("REG-005", "cClassTrib", fmt.Sprintf("A classificação tributária %s não foi localizada na base vigente para a data.", codigo))
	}
	temAnexo, err := s.Catalogo.TemAnexoNBS(ctx, cl.ID, data)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao validar NBS aplicável")
	}
	valido := true
	if temAnexo {
		valido, err = s.Catalogo.NBSAplicavel(ctx, nbs, cl.ID, data)
		if err != nil {
			if strings.Contains(err.Error(), catalogo.ErrEntradaInvalida.Error()) {
				return regime.Resultado{}, erroCampoInvalido("O campo NBS deve conter somente dígitos.")
			}
			return regime.Resultado{}, erroInterno("falha ao validar NBS aplicável")
		}
	}
	return resultadoJSON(http.StatusOK, aplicavelAberto{CClassTrib: codigo, NBS: nbs, DataOcorrenciaFatoGerador: data, Valido: valido})
}

func (s *Servico) abertosValidarNCM(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	data, err := paramDataObrigatoria(req, "dataOcorrenciaFatoGerador")
	if err != nil {
		return regime.Resultado{}, err
	}
	codigo := strings.TrimSpace(req.Parametros["cClassTrib"])
	ncm := strings.TrimSpace(req.Parametros["ncm"])
	if codigo == "" {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório: cClassTrib")
	}
	if !apenasDigitos(ncm) {
		return regime.Resultado{}, erroCampoInvalido("O campo NCM deve conter somente dígitos.")
	}
	if len(ncm) != 8 {
		return regime.Resultado{}, erroCampoInvalido("O campo NCM deve ter exatamente 8 dígitos.")
	}
	cl, err := s.Catalogo.ConsultarClassificacaoAbertaPorCodigo(ctx, codigo, 2, data)
	if err != nil {
		return regime.Resultado{}, novoErro("REG-005", "cClassTrib", fmt.Sprintf("A classificação tributária %s não foi localizada na base vigente para a data.", codigo))
	}
	temAnexo, err := s.Catalogo.TemAnexoNCM(ctx, cl.ID, data)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao validar NCM aplicável")
	}
	valido := true
	if temAnexo {
		valido, err = s.Catalogo.NCMAplicavel(ctx, ncm, cl.ID, data)
		if err != nil {
			if strings.Contains(err.Error(), catalogo.ErrEntradaInvalida.Error()) {
				return regime.Resultado{}, erroCampoInvalido("O campo NCM deve conter somente dígitos.")
			}
			return regime.Resultado{}, erroInterno("falha ao validar NCM aplicável")
		}
	}
	return resultadoJSON(http.StatusOK, aplicavelAberto{CClassTrib: codigo, NCM: ncm, DataOcorrenciaFatoGerador: data, Valido: valido})
}

func apenasDigitos(s string) bool {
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
