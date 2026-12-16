package regular

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

type NfseBaseCalculoInput struct {
	AnoFatoGerador        *int          `json:"anoFatoGerador"`
	ValorServico          *TextoDecimal `json:"valorServico"`
	DescontoIncondicional *TextoDecimal `json:"descontoIncondicional"`
	VCalcReeRepRes        *TextoDecimal `json:"vCalcReeRepRes"`
	VCalcDedRedIBSCBS     *TextoDecimal `json:"vCalcDedRedIBSCBS"`
	ISS                   *TextoDecimal `json:"iss"`
	PIS                   *TextoDecimal `json:"pis"`
	COFINS                *TextoDecimal `json:"cofins"`
}

type NfseValidacaoIndicadorOperacaoInput struct {
	CTribNac                  string `json:"cTribNac"`
	CIndOp                    string `json:"cIndOp"`
	CClassTrib                string `json:"cClassTrib"`
	NBS                       string `json:"nbs"`
	DataOcorrenciaFatoGerador string `json:"dataOcorrenciaFatoGerador"`
}

type NfseBaseCalculoOutput struct {
	BaseCalculo NumeroJSON `json:"baseCalculo"`
}

type NfseValidacaoIndicadorOperacaoOutput struct {
	CTribNac                  *string `json:"cTribNac"`
	CIndOp                    string  `json:"cIndOp"`
	CClassTrib                string  `json:"cClassTrib"`
	NBS                       string  `json:"nbs"`
	DataOcorrenciaFatoGerador string  `json:"dataOcorrenciaFatoGerador"`
	Valido                    bool    `json:"valido"`
}

type NfseLocalOperacaoOutput struct {
	CIndOp                    string  `json:"cIndOp"`
	DataOcorrenciaFatoGerador string  `json:"dataOcorrenciaFatoGerador"`
	CodigoLocalFornecimento   *int    `json:"codigoLocalFornecimento"`
	LocalFornecimento         *string `json:"localFornecimento"`
	CodigoLocalIncidencia     *int    `json:"codigoLocalIncidencia"`
	LocalIncidencia           *string `json:"localIncidencia"`
}

type NfseIndicadorOperacaoOutput struct {
	CIndOp                  string  `json:"cIndOp"`
	TipoOperacao            string  `json:"tipoOperacao"`
	CodigoLocalFornecimento *int    `json:"codigoLocalFornecimento,omitempty"`
	LocalFornecimento       *string `json:"localFornecimento,omitempty"`
	CodigoLocalIncidencia   *int    `json:"codigoLocalIncidencia,omitempty"`
	LocalIncidencia         *string `json:"localIncidencia,omitempty"`
	PrestacaoServicoOnerosa *bool   `json:"prestacaoServicoOnerosa,omitempty"`
	AdquirenteExterior      *bool   `json:"adquirenteExterior,omitempty"`
}

type NfseCodigoDescricaoOutput struct {
	Codigo    int    `json:"codigo"`
	Descricao string `json:"descricao"`
}

var locaisFornecimento = map[int]string{
	1:  "Endereço diverso do fornecedor, adquirente ou destinatário",
	2:  "Local da prestação do serviço diverso do estabelecimento do fornecedor",
	3:  "Endereço do destinatário",
	4:  "Endereço fornecido para entrega do bem",
	5:  "Estabelecimento do fornecedor como local da prestação",
	6:  "Local do porto como local da prestação",
	7:  "Local da prestação correspondente à extensão da via explorada, proporcionalmente ao território dos entes tributantes",
	8:  "Local da retirada do bem",
	9:  "Local de início do transporte",
	10: "Local do domicílio principal do destinatário residente ou domiciliado no País, caso o adquirente não seja residente ou domiciliado no País",
	11: "Local do domicílio principal do adquirente residente ou domiciliado no País. Nas aquisições indicadas no art. 11, §4º, II, considera-se domicílio principal do adquirente o estabelecimento matriz",
	12: "local do domicílio principal do destinatário residente ou domiciliado no País",
	13: "Local do evento a que se refere o serviço",
	14: "Localidade do imóvel",
	15: "Estabelecimento do fornecedor como o local da entrega ou disponibilização do bem ao destinatário",
	16: "Local da realização da operação e sua retirada",
	17: "Endereço do destinatário fornecido para entrega ou disponibilização (assim considerado o destino final indicado pelo adquirente)",
	18: "Local onde se encontra o bem móvel material",
	19: "Local onde se encontra o bem móvel material (Local da retirada)",
	20: "Local do domicílio principal do adquirente (estabelecimento matriz)",
	21: "Domicílio principal do destinatário",
	22: "Local de instalação do terminal",
	23: "Local do domicílio principal do adquirente (assim considerada a matriz), nas aquisições realizadas de forma centralizada por contribuinte sujeito ao regime regular do IBS e da CBS que possui mais de um estabelecimento e que não estejam sujeitas a vedação à apropriação de créditos",
	24: "Local da entrega ou disponibilização",
	25: "Local do estabelecimento principal do adquirente (assim considerada a matriz), conforme §4º do art. 11",
	26: "Local do estabelecimento do agente ou de seus representados que figurem na posição devedora da liquidação financeira apurada pela Câmara de Comercialização de Energia Elétrica",
	27: "Local do estabelecimento principal do fornecedor",
	28: "Local do estabelecimento principal do adquirente",
	29: "Localidade do Imóvel (BICE)",
}

var locaisIncidencia = map[int]string{
	1: "Endereço do Destinatário",
	2: "Endereço do Tomador/Adquirente",
	3: "Estabelecimento do Prestador/Fornecedor",
	4: "Local da Prestação",
	5: "Local do Evento",
	6: "Localidade do Imóvel",
	7: "Localização do Trecho",
}

func (s *Servico) processarBaseCalculoNfse(corpo []byte) (regime.Resultado, error) {
	var in NfseBaseCalculoInput
	if err := decodeJSON(corpo, &in); err != nil {
		return regime.Resultado{}, erroCampoInvalido("corpo da requisição inválido")
	}
	if in.AnoFatoGerador == nil || *in.AnoFatoGerador <= 0 {
		return regime.Resultado{}, erroCampoInvalido("Campo anoFatoGerador inválido")
	}
	if in.ValorServico == nil {
		return regime.Resultado{}, erroCampoInvalido("Campo valorServico é obrigatório")
	}
	valorServico, err := in.ValorServico.Decimal()
	if err != nil {
		return regime.Resultado{}, erroCampoInvalido("Campo valorServico inválido")
	}
	if valorServico.Sinal() <= 0 {
		return regime.Resultado{}, erroCampoInvalido("Campo valorServico deve ser positivo")
	}
	ano := *in.AnoFatoGerador
	if ano < 2026 {
		return regime.Resultado{}, erroCampoInvalido("O ano do fato gerador deve ser 2026 ou superior")
	}
	desconto, err := parseTextoOpcional(in.DescontoIncondicional, "descontoIncondicional")
	if err != nil {
		return regime.Resultado{}, err
	}
	reeRepRes, err := parseTextoOpcional(in.VCalcReeRepRes, "vCalcReeRepRes")
	if err != nil {
		return regime.Resultado{}, err
	}
	dedRed, err := parseTextoOpcional(in.VCalcDedRedIBSCBS, "vCalcDedRedIBSCBS")
	if err != nil {
		return regime.Resultado{}, err
	}
	pis, err := parseTextoOpcional(in.PIS, "pis")
	if err != nil {
		return regime.Resultado{}, err
	}
	cofins, err := parseTextoOpcional(in.COFINS, "cofins")
	if err != nil {
		return regime.Resultado{}, err
	}
	iss, err := parseTextoOpcional(in.ISS, "iss")
	if err != nil {
		return regime.Resultado{}, err
	}
	if err := validarLimiteVigencia(map[string]tributo.Decimal{"PIS": pis, "COFINS": cofins}, ano, 2027); err != nil {
		return regime.Resultado{}, err
	}
	if err := validarLimiteVigencia(map[string]tributo.Decimal{"ISS": iss}, ano, 2033); err != nil {
		return regime.Resultado{}, err
	}
	naoIntegra := desconto.Somar(reeRepRes).Somar(dedRed).Somar(pis).Somar(cofins).Somar(iss)
	base := valorServico.Subtrair(naoIntegra)
	if base.Sinal() < 0 {
		return regime.Resultado{}, erroCampoInvalido("Base de cálculo não pode ser negativa. Valores que não integram a base são maiores que o valor do serviço.")
	}
	return resultadoJSON(http.StatusOK, NfseBaseCalculoOutput{BaseCalculo: NumeroJSON(fmtMoeda(base))})
}

func formatarCTribNac(cTribNac string) (string, error) {
	cTribNac = strings.TrimSpace(cTribNac)
	if cTribNac == "" {
		return "", nil
	}
	if len(cTribNac) != 4 && len(cTribNac) != 6 {
		return "", fmt.Errorf("cTribNac deve conter 4 ou 6 dígitos")
	}
	for _, r := range cTribNac {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("cTribNac deve conter apenas dígitos")
		}
	}
	primeiro, _ := strconv.Atoi(cTribNac[:2])
	if len(cTribNac) == 4 {
		return fmt.Sprintf("%d.%s", primeiro, cTribNac[2:4]), nil
	}
	return fmt.Sprintf("%d.%s.%s", primeiro, cTribNac[2:4], cTribNac[4:6]), nil
}

func (s *Servico) processarValidarIndicadorOperacao(ctx context.Context, corpo []byte) (regime.Resultado, error) {
	if s == nil || s.Catalogo == nil {
		return regime.Resultado{}, erroInterno("catálogo indisponível")
	}
	var in NfseValidacaoIndicadorOperacaoInput
	if err := decodeJSON(corpo, &in); err != nil {
		return regime.Resultado{}, erroCampoInvalido("corpo da requisição inválido")
	}
	in.CIndOp = strings.TrimSpace(in.CIndOp)
	in.CClassTrib = strings.TrimSpace(in.CClassTrib)
	in.NBS = strings.TrimSpace(in.NBS)
	in.DataOcorrenciaFatoGerador = strings.TrimSpace(in.DataOcorrenciaFatoGerador)
	if !digitosTamanho(in.CIndOp, 6) {
		return regime.Resultado{}, erroCampoInvalido("O campo cIndOp deve conter exatamente 6 dígitos numéricos")
	}
	if !digitosTamanho(in.CClassTrib, 6) {
		return regime.Resultado{}, erroCampoInvalido("O campo cClassTrib deve conter exatamente 6 dígitos numéricos")
	}
	if !digitosTamanho(in.NBS, 9) {
		return regime.Resultado{}, erroCampoInvalido("O campo nbs deve conter exatamente 9 dígitos numéricos")
	}
	if err := validarDataISO(in.DataOcorrenciaFatoGerador); err != nil {
		return regime.Resultado{}, erroCampoInvalido("O campo dataOcorrenciaFatoGerador é obrigatório e deve estar no formato YYYY-MM-DD")
	}
	cTribFormatado, err := formatarCTribNac(in.CTribNac)
	if err != nil {
		return regime.Resultado{}, erroCampoInvalido(err.Error())
	}
	valido, err := s.Catalogo.ValidarCombinacaoIndicadorOperacao(ctx, in.NBS, in.CClassTrib, in.CIndOp, cTribFormatado, in.DataOcorrenciaFatoGerador)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao validar indicador de operação")
	}
	var cTrib *string
	if in.CTribNac != "" {
		v := in.CTribNac
		cTrib = &v
	}
	return resultadoJSON(http.StatusOK, NfseValidacaoIndicadorOperacaoOutput{
		CTribNac: cTrib, CIndOp: in.CIndOp, CClassTrib: in.CClassTrib,
		NBS: in.NBS, DataOcorrenciaFatoGerador: in.DataOcorrenciaFatoGerador, Valido: valido,
	})
}

func (s *Servico) consultarLocalOperacao(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	if s == nil || s.Catalogo == nil {
		return regime.Resultado{}, erroInterno("catálogo indisponível")
	}
	cIndOp := strings.TrimSpace(req.Parametros["cIndOp"])
	data := strings.TrimSpace(req.Parametros["dataOcorrenciaFatoGerador"])
	if cIndOp == "" {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório: cIndOp")
	}
	if err := validarDataISO(data); err != nil {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório/inválido: dataOcorrenciaFatoGerador")
	}
	ind, err := s.Catalogo.BuscarIndicadorOperacaoPorCodigo(ctx, cIndOp, data)
	if err != nil {
		return regime.Resultado{}, novoErro("REG-024", "cIndOp", fmt.Sprintf("Indicador de operação %s não encontrado em %s.", cIndOp, data))
	}
	saida := NfseLocalOperacaoOutput{
		CIndOp: cIndOp, DataOcorrenciaFatoGerador: data,
	}
	if ind.CodigoLocalFornecimentoDFE != nil {
		codigo := int(*ind.CodigoLocalFornecimentoDFE)
		if desc, ok := locaisFornecimento[codigo]; ok {
			saida.CodigoLocalFornecimento = &codigo
			saida.LocalFornecimento = &desc
		}
	}
	if ind.CodigoLocalIncidencia != nil {
		codigo := int(*ind.CodigoLocalIncidencia)
		if desc, ok := locaisIncidencia[codigo]; ok {
			saida.CodigoLocalIncidencia = &codigo
			saida.LocalIncidencia = &desc
		}
	}
	return resultadoJSON(http.StatusOK, saida)
}

func (s *Servico) consultarIndicadoresOperacao(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	if s == nil || s.Catalogo == nil {
		return regime.Resultado{}, erroInterno("catálogo indisponível")
	}
	data := strings.TrimSpace(req.Parametros["dataOcorrenciaFatoGerador"])
	if err := validarDataISO(data); err != nil {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório/inválido: dataOcorrenciaFatoGerador")
	}
	nbs := strings.TrimSpace(req.Parametros["nbs"])
	if nbs != "" {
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
	}
	itens, err := s.Catalogo.ListarIndicadoresOperacaoNfse(ctx, data, nbs)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar indicadores de operação")
	}
	if nbs != "" && len(itens) == 0 {
		itens, err = s.Catalogo.ListarIndicadoresOperacaoNfse(ctx, data, "")
		if err != nil {
			return regime.Resultado{}, erroInterno("falha ao listar indicadores de operação")
		}
	}
	saida := make([]NfseIndicadorOperacaoOutput, 0, len(itens))
	for _, ind := range itens {
		item := NfseIndicadorOperacaoOutput{
			CIndOp: ind.Codigo, TipoOperacao: ind.TipoOperacao,
			PrestacaoServicoOnerosa: ind.PrestacaoServicoOnerosa,
			AdquirenteExterior:      ind.AdquirenteExterior,
		}
		if ind.CodigoLocalFornecimentoDFE != nil {
			codigo := int(*ind.CodigoLocalFornecimentoDFE)
			if desc, ok := locaisFornecimento[codigo]; ok {
				item.CodigoLocalFornecimento = &codigo
				item.LocalFornecimento = &desc
			}
		}
		if ind.CodigoLocalIncidencia != nil {
			codigo := int(*ind.CodigoLocalIncidencia)
			if desc, ok := locaisIncidencia[codigo]; ok {
				item.CodigoLocalIncidencia = &codigo
				item.LocalIncidencia = &desc
			}
		}
		saida = append(saida, item)
	}
	return resultadoJSON(http.StatusOK, saida)
}

func (s *Servico) consultarLocaisFornecimento(req regime.Requisicao) (regime.Resultado, error) {
	codigoTexto := strings.TrimSpace(req.Parametros["codigo"])
	if codigoTexto != "" {
		codigo, err := strconv.Atoi(codigoTexto)
		if err != nil {
			return regime.Resultado{}, erroCampoInvalido("Código inválido: " + codigoTexto)
		}
		desc, ok := locaisFornecimento[codigo]
		if !ok {
			return regime.Resultado{}, erroCampoInvalido(fmt.Sprintf("Código inválido: %d", codigo))
		}
		return resultadoJSON(http.StatusOK, []NfseCodigoDescricaoOutput{{Codigo: codigo, Descricao: desc}})
	}
	out := make([]NfseCodigoDescricaoOutput, 0, len(locaisFornecimento))
	for i := 1; i <= len(locaisFornecimento); i++ {
		out = append(out, NfseCodigoDescricaoOutput{Codigo: i, Descricao: locaisFornecimento[i]})
	}
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) consultarLocaisIncidencia(req regime.Requisicao) (regime.Resultado, error) {
	codigoTexto := strings.TrimSpace(req.Parametros["codigo"])
	if codigoTexto != "" {
		codigo, err := strconv.Atoi(codigoTexto)
		if err != nil {
			return regime.Resultado{}, erroCampoInvalido("Código inválido: " + codigoTexto)
		}
		desc, ok := locaisIncidencia[codigo]
		if !ok {
			return regime.Resultado{}, erroCampoInvalido(fmt.Sprintf("Código inválido: %d", codigo))
		}
		return resultadoJSON(http.StatusOK, []NfseCodigoDescricaoOutput{{Codigo: codigo, Descricao: desc}})
	}
	out := make([]NfseCodigoDescricaoOutput, 0, len(locaisIncidencia))
	for i := 1; i <= len(locaisIncidencia); i++ {
		out = append(out, NfseCodigoDescricaoOutput{Codigo: i, Descricao: locaisIncidencia[i]})
	}
	return resultadoJSON(http.StatusOK, out)
}

func (s *Servico) consultarSituacoesClassificacoesPorNbs(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	if s == nil || s.Catalogo == nil {
		return regime.Resultado{}, erroInterno("catálogo indisponível")
	}
	nbs := strings.TrimSpace(req.Parametros["nbs"])
	data := strings.TrimSpace(req.Parametros["data"])
	if nbs == "" {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório: nbs")
	}
	if err := validarDataISO(data); err != nil {
		return regime.Resultado{}, erroCampoInvalido("Parâmetro obrigatório/inválido: data")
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
	itens, err := s.Catalogo.ListarSituacoesClassificacoesPorNBS(ctx, nbs, data)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao listar situações e classificações por NBS")
	}
	return resultadoJSON(http.StatusOK, itens)
}

func digitosTamanho(texto string, tamanho int) bool {
	if len(texto) != tamanho {
		return false
	}
	for _, r := range texto {
		if !unicode.IsDigit(r) || r > '9' {
			return false
		}
	}
	return true
}

func validarDataISO(data string) error {
	if len(data) != 10 {
		return fmt.Errorf("data inválida")
	}
	if _, err := time.Parse("2006-01-02", data); err != nil {
		return err
	}
	return nil
}
