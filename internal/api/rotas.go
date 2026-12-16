package api

const (
	regimeRegular = "regular"
	regimeSimples = "simples"
)

type rota struct {
	Metodo   string
	Caminho  string
	Operacao string
	Regimes  []string
}

var rotasJava = []rota{
	{Metodo: "POST", Caminho: "/api/calculadora/regime-geral", Operacao: "calcularRegimeGeral", Regimes: []string{regimeRegular}},
	{Metodo: "POST", Caminho: "/api/calculadora/pedagio", Operacao: "calcularPedagio", Regimes: []string{regimeRegular}},
	{Metodo: "POST", Caminho: "/api/calculadora/xml/generate", Operacao: "gerarXml", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/xml/generate", Operacao: "listarDocumentosGeracao", Regimes: []string{regimeRegular}},
	{Metodo: "POST", Caminho: "/api/calculadora/xml/validate", Operacao: "validarXml", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/xml/validate", Operacao: "listarDocumentosValidacao", Regimes: []string{regimeRegular}},
	{Metodo: "POST", Caminho: "/api/calculadora/observabilidade/regime-geral", Operacao: "calcularObservabilidadeRegimeGeral", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/observabilidade/erros", Operacao: "consultarErroRegular", Regimes: []string{regimeRegular}},
	{Metodo: "POST", Caminho: "/api/calculadora/base-calculo/base-calculo-unificada", Operacao: "calcularBaseUnificada", Regimes: []string{regimeRegular}},
	{Metodo: "POST", Caminho: "/api/calculadora/base-calculo/is-mercadorias", Operacao: "calcularIsMercadorias", Regimes: []string{regimeRegular}},
	{Metodo: "POST", Caminho: "/api/calculadora/base-calculo/cbs-ibs-mercadorias", Operacao: "calcularCbsIbsMercadorias", Regimes: []string{regimeRegular}},
	{Metodo: "POST", Caminho: "/api/calculadora/base-calculo/base-calculo-unificada-nfse", Operacao: "calcularBaseUnificadaNfse", Regimes: []string{regimeRegular}},
	{Metodo: "POST", Caminho: "/api/calculadora/nfse/base-calculo", Operacao: "calcularBaseCalculoNfse", Regimes: []string{regimeRegular}},
	{Metodo: "POST", Caminho: "/api/calculadora/nfse/indicador-operacao/validate", Operacao: "validarIndicadorOperacao", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/nfse/local-operacao", Operacao: "consultarLocalOperacao", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/nfse/indicador-operacao", Operacao: "consultarIndicadoresOperacao", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/nfse/locais-fornecimento", Operacao: "consultarLocaisFornecimento", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/nfse/locais-incidencia", Operacao: "consultarLocaisIncidencia", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/nfse/situacoes-classificacoes-tributarias", Operacao: "consultarSituacoesClassificacoesPorNbs", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/versao/status", Operacao: "consultarVersaoStatus", Regimes: []string{regimeRegular, regimeSimples}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/ufs", Operacao: "consultarUfs", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/ufs/municipios", Operacao: "consultarMunicipiosPorSiglaUf", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/situacoes-tributarias/cbs-ibs", Operacao: "consultarCstsComClassificacoesCbsIbs", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/{idSituacaoTributaria}", Operacao: "consultarClassificacoesTributariasPorIdSituacaoTributaria", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/imposto-seletivo/{cst}", Operacao: "listarPorCstImpostoSeletivo", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/{cst}", Operacao: "listarPorCstCbsIbs", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/class-trib/{cClassTrib}", Operacao: "consultarClassificacaoTributariaCbsIbsPorCodigo", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/is/class-trib/{cClassTrib}", Operacao: "consultarClassificacaoTributariaIsPorCodigo", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs", Operacao: "consultarClassificacoesTributariasCbsIbs", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/por-atores", Operacao: "consultarClassificacoesTributariasCbsIbsPorAtores", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/imposto-seletivo", Operacao: "consultarClassificacoesTributariasImpostoSeletivo", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/nbs", Operacao: "listarClassificacoesTributariasPorNbs", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/situacoes-tributarias/imposto-seletivo", Operacao: "consultarSituacoesTributariasImpostoSeletivo", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/ncm", Operacao: "consultarNcm", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/ncm/vigentes", Operacao: "consultarNcmsVigentes", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/nbs", Operacao: "consultarNbs", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/nbs/lista", Operacao: "listarNbs", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/nbs-aplicaveis", Operacao: "listarNbsAplicaveisPorClassificacao", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/fundamentacoes-legais", Operacao: "consultarFundamentacoesLegais", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/aliquota-uniao", Operacao: "consultarAliquotaUniao", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/aliquota-uf", Operacao: "consultarAliquotaUf", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/aliquota-municipio", Operacao: "consultarAliquotaMunicipio", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/{siglaDfe}/{cClassTrib}", Operacao: "consultarValidadeDfeClassificacaoTributaria", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/situacoes-tributarias/is", Operacao: "consultarCstsComClassificacoesIs", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/dfe/grupos", Operacao: "consultarTiposDfeAgrupados", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/versao", Operacao: "consultarVersaoDadosAbertos", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/redutores-compra-governamental", Operacao: "consultarRedutoresCompraGovernamental", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/transferencias-cbs", Operacao: "consultarTransferenciasCBS", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/transferencias-ibs", Operacao: "consultarTransferenciasIBS", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/nomenclatura/{siglaDfe}/{cClassTrib}", Operacao: "consultarNomenclatura", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/ator/grupos", Operacao: "consultarAtoresAgrupados", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/nbs-aplicavel", Operacao: "validarNbsAplicavel", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/calculadora/dados-abertos/classificacoes-tributarias/ncm-aplicavel", Operacao: "validarNcmAplicavel", Regimes: []string{regimeRegular}},
	{Metodo: "GET", Caminho: "/api/versao", Operacao: "consultarVersao", Regimes: []string{regimeSimples}},
	{Metodo: "POST", Caminho: "/api/calculadora/observabilidade/simples-nacional", Operacao: "calcularObservabilidadeSimplesNacional", Regimes: []string{regimeSimples}},
	{Metodo: "POST", Caminho: "/api/calculadora/observabilidade/simples-nacional/nao-assistido", Operacao: "calcularObservabilidadeSimplesNacionalNaoAssistido", Regimes: []string{regimeSimples}},
	{Metodo: "GET", Caminho: "/api/calculadora/observabilidade/simples-nacional/erros", Operacao: "consultarErroSimples", Regimes: []string{regimeSimples}},
	{Metodo: "GET", Caminho: "/api/calculadora/simples-nacional/atividades", Operacao: "listarAtividadesSimplesNacional", Regimes: []string{regimeSimples}},
	{Metodo: "GET", Caminho: "/api/calculadora/simples-nacional/atividades/{codigo}", Operacao: "buscarAtividadeSimplesNacional", Regimes: []string{regimeSimples}},
}

func rotas() []rota {
	return rotasJava
}
