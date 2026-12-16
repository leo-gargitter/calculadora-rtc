package api

type Acao uint8

const (
	AcaoNaoImplementada Acao = iota
	AcaoCalcular
	AcaoCatalogoErrosRegular
	AcaoCatalogoErrosSimples
	AcaoVersao
)

type Rota struct {
	Metodo   string
	Caminho  string
	Operacao string
	Regime   string
	Acao     Acao
}

var rotasRegular = []Rota{
	{Metodo: "POST", Caminho: "/calculadora/base-calculo/base-calculo-unificada", Operacao: "calcularBaseUnificada", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "POST", Caminho: "/calculadora/base-calculo/base-calculo-unificada-nfse", Operacao: "calcularBaseUnificadaNfse", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "POST", Caminho: "/calculadora/base-calculo/cbs-ibs-mercadorias", Operacao: "calcularCibs", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "POST", Caminho: "/calculadora/base-calculo/is-mercadorias", Operacao: "calcularISMercadorias", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/aliquota-municipio", Operacao: "consultarAliquotaMunicipio", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/aliquota-uf", Operacao: "consultarAliquotaUf", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/aliquota-uniao", Operacao: "consultarAliquotaUniao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/ator/grupos", Operacao: "consultarAtoresAgrupados", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs", Operacao: "consultarClassificacoesTributariasCbsIbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/class-trib/{cClassTrib}", Operacao: "consultarClassificacaoTributariaCbsIbsPorCodigo", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/por-atores", Operacao: "consultarClassificacoesTributariasCbsIbsPorAtores", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/{cst}", Operacao: "listarPorCstCbsIbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/{siglaDfe}/{cClassTrib}", Operacao: "consultarValidadeDfeClassificacaoTributaria", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/imposto-seletivo", Operacao: "consultarClassificacoesTributariasImpostoSeletivo", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/imposto-seletivo/{cst}", Operacao: "listarPorCstImpostoSeletivo", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/is/class-trib/{cClassTrib}", Operacao: "consultarClassificacaoTributariaIsPorCodigo", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/nbs", Operacao: "listarClassificacoesTributariasPorNbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/nbs-aplicavel", Operacao: "validarNbsAplicavel", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/ncm-aplicavel", Operacao: "validarNcmAplicavel", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/{idSituacaoTributaria}", Operacao: "consultarClassificacoesTributariasPorIdSituacaoTributaria", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/dfe/grupos", Operacao: "consultarTiposDfeAgrupados", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/fundamentacoes-legais", Operacao: "consultarFundamentacoesLegais", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/nbs", Operacao: "consultarNbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/nbs-aplicaveis", Operacao: "listarNbsAplicaveisPorClassificacao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/nbs/lista", Operacao: "listarNbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/ncm", Operacao: "consultarNcm", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/ncm/vigentes", Operacao: "consultarNcmsVigentes", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/nomenclatura/{siglaDfe}/{cClassTrib}", Operacao: "consultarNomenclatura", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/redutores-compra-governamental", Operacao: "consultarRedutoresCompraGovernamental", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/situacoes-tributarias/cbs-ibs", Operacao: "consultarCstsComClassificacoesCbsIbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/situacoes-tributarias/imposto-seletivo", Operacao: "consultarSituacoesTributariasImpostoSeletivo", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/situacoes-tributarias/is", Operacao: "consultarCstsComClassificacoesIs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/transferencias-cbs", Operacao: "consultarTransferenciasCBS", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/transferencias-ibs", Operacao: "consultarTransferenciasIBS", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/ufs", Operacao: "consultarUfs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/ufs/municipios", Operacao: "consultarMunicipiosPorSiglaUf", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/versao", Operacao: "consultarVersao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/download/url", Operacao: "getDownloadUrl", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "POST", Caminho: "/calculadora/nfse/base-calculo", Operacao: "calcularBaseCalculo", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/nfse/indicador-operacao", Operacao: "consultarIndicadoresOperacao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "POST", Caminho: "/calculadora/nfse/indicador-operacao/validate", Operacao: "validarIndicadorOperacao", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/nfse/locais-fornecimento", Operacao: "consultarLocaisFornecimento", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/nfse/locais-incidencia", Operacao: "consultarLocaisIncidencia", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/nfse/local-operacao", Operacao: "consultarLocalOperacao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/nfse/situacoes-classificacoes-tributarias", Operacao: "consultarSituacoesClassificacoesPorNbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/observabilidade/erros", Operacao: "buscarErro", Regime: "regular", Acao: AcaoCatalogoErrosRegular},
	{Metodo: "POST", Caminho: "/calculadora/observabilidade/regime-geral", Operacao: "calcularTributosObservabilidade", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "POST", Caminho: "/calculadora/pedagio", Operacao: "calcularTributo", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "POST", Caminho: "/calculadora/regime-geral", Operacao: "calcularTributos", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/xml/generate", Operacao: "getDocumentosGeracao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "POST", Caminho: "/calculadora/xml/generate", Operacao: "generate", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/xml/validate", Operacao: "getDocumentosValidacao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "POST", Caminho: "/calculadora/xml/validate", Operacao: "validate", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/versao/status", Operacao: "getVersaoStatus", Regime: "", Acao: AcaoVersao},
}

var rotasSimples = []Rota{
	{Metodo: "POST", Caminho: "/calculadora/observabilidade/simples-nacional", Operacao: "calcularTributosSimplesNacional", Regime: "simples", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/observabilidade/simples-nacional/erros", Operacao: "buscarErroSimplesNacional", Regime: "simples", Acao: AcaoCatalogoErrosSimples},
	{Metodo: "POST", Caminho: "/calculadora/observabilidade/simples-nacional/nao-assistido", Operacao: "calcularTributosSimplesNacionalNaoAssistido", Regime: "simples", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/simples-nacional/atividades", Operacao: "listarAtividades", Regime: "simples", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/simples-nacional/atividades/{codigo}", Operacao: "buscarAtividade", Regime: "simples", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/versao", Operacao: "getVersao", Regime: "simples", Acao: AcaoVersao},
	{Metodo: "GET", Caminho: "/versao/status", Operacao: "getVersaoStatus", Regime: "", Acao: AcaoVersao},
}

var rotasTodas = []Rota{
	{Metodo: "POST", Caminho: "/calculadora/base-calculo/base-calculo-unificada", Operacao: "calcularBaseUnificada", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "POST", Caminho: "/calculadora/base-calculo/base-calculo-unificada-nfse", Operacao: "calcularBaseUnificadaNfse", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "POST", Caminho: "/calculadora/base-calculo/cbs-ibs-mercadorias", Operacao: "calcularCibs", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "POST", Caminho: "/calculadora/base-calculo/is-mercadorias", Operacao: "calcularISMercadorias", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/aliquota-municipio", Operacao: "consultarAliquotaMunicipio", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/aliquota-uf", Operacao: "consultarAliquotaUf", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/aliquota-uniao", Operacao: "consultarAliquotaUniao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/ator/grupos", Operacao: "consultarAtoresAgrupados", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs", Operacao: "consultarClassificacoesTributariasCbsIbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/class-trib/{cClassTrib}", Operacao: "consultarClassificacaoTributariaCbsIbsPorCodigo", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/por-atores", Operacao: "consultarClassificacoesTributariasCbsIbsPorAtores", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/{cst}", Operacao: "listarPorCstCbsIbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/{siglaDfe}/{cClassTrib}", Operacao: "consultarValidadeDfeClassificacaoTributaria", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/imposto-seletivo", Operacao: "consultarClassificacoesTributariasImpostoSeletivo", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/imposto-seletivo/{cst}", Operacao: "listarPorCstImpostoSeletivo", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/is/class-trib/{cClassTrib}", Operacao: "consultarClassificacaoTributariaIsPorCodigo", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/nbs", Operacao: "listarClassificacoesTributariasPorNbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/nbs-aplicavel", Operacao: "validarNbsAplicavel", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/ncm-aplicavel", Operacao: "validarNcmAplicavel", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/classificacoes-tributarias/{idSituacaoTributaria}", Operacao: "consultarClassificacoesTributariasPorIdSituacaoTributaria", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/dfe/grupos", Operacao: "consultarTiposDfeAgrupados", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/fundamentacoes-legais", Operacao: "consultarFundamentacoesLegais", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/nbs", Operacao: "consultarNbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/nbs-aplicaveis", Operacao: "listarNbsAplicaveisPorClassificacao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/nbs/lista", Operacao: "listarNbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/ncm", Operacao: "consultarNcm", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/ncm/vigentes", Operacao: "consultarNcmsVigentes", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/nomenclatura/{siglaDfe}/{cClassTrib}", Operacao: "consultarNomenclatura", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/redutores-compra-governamental", Operacao: "consultarRedutoresCompraGovernamental", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/situacoes-tributarias/cbs-ibs", Operacao: "consultarCstsComClassificacoesCbsIbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/situacoes-tributarias/imposto-seletivo", Operacao: "consultarSituacoesTributariasImpostoSeletivo", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/situacoes-tributarias/is", Operacao: "consultarCstsComClassificacoesIs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/transferencias-cbs", Operacao: "consultarTransferenciasCBS", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/transferencias-ibs", Operacao: "consultarTransferenciasIBS", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/ufs", Operacao: "consultarUfs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/ufs/municipios", Operacao: "consultarMunicipiosPorSiglaUf", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/dados-abertos/versao", Operacao: "consultarVersao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/download/url", Operacao: "getDownloadUrl", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "POST", Caminho: "/calculadora/nfse/base-calculo", Operacao: "calcularBaseCalculo", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/nfse/indicador-operacao", Operacao: "consultarIndicadoresOperacao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "POST", Caminho: "/calculadora/nfse/indicador-operacao/validate", Operacao: "validarIndicadorOperacao", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/nfse/locais-fornecimento", Operacao: "consultarLocaisFornecimento", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/nfse/locais-incidencia", Operacao: "consultarLocaisIncidencia", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/nfse/local-operacao", Operacao: "consultarLocalOperacao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/nfse/situacoes-classificacoes-tributarias", Operacao: "consultarSituacoesClassificacoesPorNbs", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/observabilidade/erros", Operacao: "buscarErro", Regime: "regular", Acao: AcaoCatalogoErrosRegular},
	{Metodo: "POST", Caminho: "/calculadora/observabilidade/regime-geral", Operacao: "calcularTributosObservabilidade", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "POST", Caminho: "/calculadora/observabilidade/simples-nacional", Operacao: "calcularTributosSimplesNacional", Regime: "simples", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/observabilidade/simples-nacional/erros", Operacao: "buscarErroSimplesNacional", Regime: "simples", Acao: AcaoCatalogoErrosSimples},
	{Metodo: "POST", Caminho: "/calculadora/observabilidade/simples-nacional/nao-assistido", Operacao: "calcularTributosSimplesNacionalNaoAssistido", Regime: "simples", Acao: AcaoCalcular},
	{Metodo: "POST", Caminho: "/calculadora/pedagio", Operacao: "calcularTributo", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "POST", Caminho: "/calculadora/regime-geral", Operacao: "calcularTributos", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/simples-nacional/atividades", Operacao: "listarAtividades", Regime: "simples", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/simples-nacional/atividades/{codigo}", Operacao: "buscarAtividade", Regime: "simples", Acao: AcaoNaoImplementada},
	{Metodo: "GET", Caminho: "/calculadora/xml/generate", Operacao: "getDocumentosGeracao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "POST", Caminho: "/calculadora/xml/generate", Operacao: "generate", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/calculadora/xml/validate", Operacao: "getDocumentosValidacao", Regime: "regular", Acao: AcaoNaoImplementada},
	{Metodo: "POST", Caminho: "/calculadora/xml/validate", Operacao: "validate", Regime: "regular", Acao: AcaoCalcular},
	{Metodo: "GET", Caminho: "/versao", Operacao: "getVersao", Regime: "simples", Acao: AcaoVersao},
	{Metodo: "GET", Caminho: "/versao/status", Operacao: "getVersaoStatus", Regime: "", Acao: AcaoVersao},
}

func RotasRegular() []Rota { return append([]Rota(nil), rotasRegular...) }

func RotasSimples() []Rota { return append([]Rota(nil), rotasSimples...) }

func RotasTodas() []Rota { return append([]Rota(nil), rotasTodas...) }
