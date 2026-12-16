package regular

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

const baseURLPadrao = "http://localhost"

// Servico implementa regime.Regime para o regime regular.
type Servico struct {
	Catalogo *catalogo.Catalogo
	BaseURL  string
}

func NovoServico(cat *catalogo.Catalogo) *Servico {
	return &Servico{Catalogo: cat, BaseURL: baseURLPadrao}
}

func (s *Servico) Calcular(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	switch req.Operacao {
	case "calcularRegimeGeral":
		return s.processarRegular(ctx, req.Corpo)
	case "calcularObservabilidadeRegimeGeral":
		return s.processarObservabilidade(ctx, req.Corpo)
	default:
		return regime.Resultado{}, &Erro{
			Codigo:     "REG-090",
			Mensagem:   titulosErro["REG-090"],
			StatusCode: http.StatusNotImplemented,
		}
	}
}

func (s *Servico) processarRegular(ctx context.Context, corpo []byte) (regime.Resultado, error) {
	if s == nil || s.Catalogo == nil {
		return regime.Resultado{}, erroInterno("catálogo indisponível")
	}
	op, err := decodificarOperacao(corpo)
	if err != nil {
		return regime.Resultado{}, err
	}
	if vs := validarBeanOperacao(&op, true); len(vs) > 0 {
		return regime.Resultado{}, erroValidacaoRegime(vs)
	}
	ctxOp, err := s.prepararOperacao(ctx, &op)
	if err != nil {
		return regime.Resultado{}, err
	}

	objetos := make([]ObjetoRegularSaida, 0, len(op.Itens))
	for i := range op.Itens {
		item := &op.Itens[i]
		tributos, err := s.processarItem(ctx, &op, item, i, ctxOp)
		if err != nil {
			return regime.Resultado{}, err
		}
		numero := 0
		if item.Numero != nil {
			numero = *item.Numero
		}
		objetos = append(objetos, ObjetoRegularSaida{
			NObj:            numero,
			TribCalc:        tributos,
			CalculoSimulado: item.AliquotasNominais != nil,
		})
	}
	sort.SliceStable(objetos, func(i, j int) bool { return objetos[i].NObj < objetos[j].NObj })

	saida := ROCSaida{
		Oper:    s.operacaoSaida(ctx, &op, ctxOp),
		Objetos: objetos,
		Total:   totalizar(objetos),
	}
	return resultadoJSON(http.StatusOK, saida)
}

func (s *Servico) processarObservabilidade(ctx context.Context, corpo []byte) (regime.Resultado, error) {
	if s == nil || s.Catalogo == nil {
		return regime.Resultado{}, erroInterno("catálogo indisponível")
	}
	op, err := decodificarOperacao(corpo)
	if err != nil {
		return regime.Resultado{}, err
	}
	if vs := validarBeanOperacao(&op, false); len(vs) > 0 {
		return respostaErrosGlobaisObservabilidade(s.BaseURL, detalhesValidacaoGlobais(s.BaseURL, vs))
	}
	ctxOp, err := s.prepararOperacao(ctx, &op)
	if err != nil {
		var e *Erro
		if !errors.As(err, &e) {
			e = erroInterno(err.Error())
		}
		return respostaErrosGlobaisObservabilidade(s.BaseURL, []ErroDetalheSaida{detalheErroGlobal(s.BaseURL, e)})
	}

	objetos := make([]ObjetoObservabilidade, 0, len(op.Itens))
	calculados := make([]ObjetoRegularSaida, 0, len(op.Itens))
	for i := range op.Itens {
		item := &op.Itens[i]
		numero := i + 1
		if item.Numero != nil {
			numero = *item.Numero
		}
		var vsItem []violacaoValidacao
		validarItemBean(item, &vsItem)
		if len(vsItem) > 0 {
			objetos = append(objetos, objetoComErrosValidacao(s, i, numero, vsItem))
			continue
		}
		if errVal := validarItemBasico(item); errVal != nil {
			objetos = append(objetos, objetoComErro(s, i, numero, errVal))
			continue
		}
		tributos, errItem := s.processarItem(ctx, &op, item, i, ctxOp)
		if errItem != nil {
			var e *Erro
			if !errors.As(errItem, &e) {
				e = erroInterno(errItem.Error())
			}
			objetos = append(objetos, objetoComErro(s, i, numero, e))
			continue
		}
		estado := "CALCULADO"
		if item.AliquotasNominais != nil {
			estado = "CALCULO_SIMULADO"
		}
		objetos = append(objetos, ObjetoObservabilidade{
			NObj:       numero,
			EstadoItem: estado,
			TribCalc:   tributos,
		})
		calculados = append(calculados, ObjetoRegularSaida{
			NObj:            numero,
			TribCalc:        tributos,
			CalculoSimulado: item.AliquotasNominais != nil,
		})
	}
	sort.SliceStable(objetos, func(i, j int) bool { return objetos[i].NObj < objetos[j].NObj })
	sort.SliceStable(calculados, func(i, j int) bool { return calculados[i].NObj < calculados[j].NObj })

	saida := ObservabilidadeROCSaida{
		Oper:    s.operacaoSaida(ctx, &op, ctxOp),
		Objetos: objetos,
		Total:   totalizar(calculados),
	}
	return resultadoJSON(http.StatusOK, saida)
}

func decodificarOperacao(corpo []byte) (OperacaoEntrada, error) {
	if len(strings.TrimSpace(string(corpo))) == 0 {
		return OperacaoEntrada{}, &Erro{Codigo: "HTTP-400", Mensagem: "corpo da requisição inválido", StatusCode: http.StatusBadRequest}
	}
	var op OperacaoEntrada
	if err := json.Unmarshal(corpo, &op); err != nil {
		return OperacaoEntrada{}, &Erro{Codigo: "HTTP-400", Mensagem: "corpo da requisição inválido", StatusCode: http.StatusBadRequest}
	}
	if op.GCompraGov != nil {
		if op.GCompraGov.TpEnteGov != nil && (*op.GCompraGov.TpEnteGov < 1 || *op.GCompraGov.TpEnteGov > 6) {
			return OperacaoEntrada{}, &Erro{Codigo: "HTTP-400", Mensagem: "corpo da requisição inválido", StatusCode: http.StatusBadRequest}
		}
		if op.GCompraGov.TpOperGov != nil && (*op.GCompraGov.TpOperGov < 1 || *op.GCompraGov.TpOperGov > 5) {
			return OperacaoEntrada{}, &Erro{Codigo: "HTTP-400", Mensagem: "corpo da requisição inválido", StatusCode: http.StatusBadRequest}
		}
	}
	return op, nil
}

type contextoOperacao struct {
	Data      string
	Ano       int
	UFCodigo  int64
	UFSigla   string
	Municipio int64
	TpDFe     *catalogo.TipoDFe
	PRedutor  tributo.Decimal
	TpEnteGov *int
}

func (s *Servico) prepararOperacao(ctx context.Context, op *OperacaoEntrada) (*contextoOperacao, error) {
	if strings.TrimSpace(op.ID) == "" || strings.TrimSpace(op.Versao) == "" {
		return nil, novoErro("REG-023", "id", "Os campos id e versao são obrigatórios.")
	}
	data := primeiraData(op.DhFatoGerador, op.DataHoraEmissao)
	if data == "" {
		return nil, novoErro("REG-021", "", "A data do fato gerador não foi informada.")
	}
	if len(data) != 10 {
		return nil, novoErro("REG-021", "", "Data do fato gerador inválida.")
	}
	d, err := time.Parse("2006-01-02", data)
	if err != nil {
		return nil, novoErro("REG-021", "", "Data do fato gerador inválida.")
	}
	if op.Municipio == nil {
		return nil, novoErro("REG-019", "", "Município não informado")
	}
	if *op.Municipio < 0 || *op.Municipio > 9999999 {
		return nil, novoErro("REG-019", "", fmt.Sprintf("Município de código %d não encontrado", *op.Municipio))
	}
	municipio, err := s.Catalogo.ConsultarMunicipioRegular(ctx, *op.Municipio)
	if err != nil {
		return nil, novoErro("REG-019", "", fmt.Sprintf("Município de código %d não encontrado", *op.Municipio))
	}
	ufSigla := strings.TrimSpace(op.UF)
	var ufCodigo int64
	if ufSigla == "" {
		ufSigla = municipio.UFSigla
		ufCodigo = municipio.UFCodigo
	} else {
		uf, errUF := s.Catalogo.ConsultarUF(ctx, ufSigla)
		if errUF != nil {
			return nil, novoErro("REG-020", "", fmt.Sprintf("UF de sigla %s não encontrada", ufSigla))
		}
		if !strings.EqualFold(uf.Sigla, municipio.UFSigla) {
			return nil, novoErro("REG-018", "", fmt.Sprintf("Município de código %d não pertence à UF de sigla %s", municipio.Codigo, uf.Sigla))
		}
		ufSigla = uf.Sigla
		ufCodigo = uf.Codigo
	}
	var tipoDFe *catalogo.TipoDFe
	if op.TpDoc != nil {
		td, errTD := s.Catalogo.ConsultarTipoDFePorTipo(ctx, int64(*op.TpDoc), data)
		if errTD != nil {
			return nil, novoErro("REG-028", "tpDoc", fmt.Sprintf("Tipo de documento fiscal (tpDoc) de código %d não encontrado ou fora de vigência na data %s", *op.TpDoc, data))
		}
		if !td.PossuiTratamentoCalculadora {
			return nil, novoErro("REG-038", "tpDoc", fmt.Sprintf("Tipo de documento fiscal (tpDoc) de código %d (%s) não possui tratamento implementado na calculadora", *op.TpDoc, td.Sigla))
		}
		tipoDFe = &td
	}
	if len(op.Itens) == 0 {
		return nil, novoErro("REG-023", "itens", "A lista de itens é obrigatória e não pode estar vazia.")
	}
	var pRedutor tributo.Decimal
	var tpEnteGov *int
	if op.GCompraGov != nil {
		tpEnteGov = op.GCompraGov.TpEnteGov
		if tpEnteGov != nil && (*tpEnteGov < 1 || *tpEnteGov > 6) {
			e := novoErro("REG-024", "gCompraGov.tpEnteGov", "Tipo de ente governamental inválido.")
			e.StatusCode = http.StatusBadRequest
			return nil, e
		}
		if op.GCompraGov.TpOperGov != nil && (*op.GCompraGov.TpOperGov < 1 || *op.GCompraGov.TpOperGov > 5) {
			e := novoErro("REG-024", "gCompraGov.tpOperGov", "Tipo de operação governamental inválido.")
			e.StatusCode = http.StatusBadRequest
			return nil, e
		}
		if tpEnteGov != nil {
			texto, errR := s.Catalogo.RedutorCompraGovernamental(ctx, data)
			if errR != nil {
				return nil, novoErro("REG-023", "gCompraGov", "Redutor de compra governamental não encontrado para a data.")
			}
			if strings.TrimSpace(texto) == "" {
				pRedutor = decZero()
			} else {
				pRedutor, errR = decTexto(texto)
				if errR != nil {
					return nil, erroInterno("redutor de compra governamental inválido no catálogo")
				}
			}
		}
	}
	return &contextoOperacao{
		Data:      data,
		Ano:       d.Year(),
		UFCodigo:  ufCodigo,
		UFSigla:   ufSigla,
		Municipio: municipio.Codigo,
		TpDFe:     tipoDFe,
		PRedutor:  pRedutor,
		TpEnteGov: tpEnteGov,
	}, nil
}

func primeiraData(a, b string) string {
	valor := strings.TrimSpace(a)
	if valor == "" {
		valor = strings.TrimSpace(b)
	}
	if len(valor) >= 10 {
		return valor[:10]
	}
	return valor
}

func validarItemBasico(item *ItemEntrada) *Erro {
	if item.Numero == nil || *item.Numero < 1 || *item.Numero > 9999999 {
		return novoErro("REG-024", "numero", "O número do item é obrigatório e deve estar entre 1 e 9999999.")
	}
	return nil
}

func objetoComErrosValidacao(s *Servico, index, numero int, vs []violacaoValidacao) ObjetoObservabilidade {
	base := strings.TrimRight(s.BaseURL, "/")
	detalhes := make([]ErroDetalheSaida, 0, len(vs))
	for _, v := range vs {
		detalhes = append(detalhes, ErroDetalheSaida{
			Type:    fmt.Sprintf("%s/api/calculadora/observabilidade/erros?codigo=%s", base, v.codigo),
			Title:   v.titulo,
			Code:    v.codigo,
			Pointer: "#/itens/" + strconv.Itoa(index) + "/" + v.campo,
			Detail:  v.detalhe,
		})
	}
	return ObjetoObservabilidade{
		NObj:       numero,
		EstadoItem: "INCONSISTENCIA_ENTRADA",
		Erros:      detalhes,
	}
}

func objetoComErro(s *Servico, index, numero int, e *Erro) ObjetoObservabilidade {
	base := strings.TrimRight(s.BaseURL, "/")
	codigo := e.Codigo
	titulo := e.Mensagem
	if titulo == "" {
		titulo = titulosErro[codigo]
	}
	pointer := "#/itens/" + strconv.Itoa(index)
	campo, definido := camposPadrao[e.Codigo]
	if !definido {
		campo = e.Campo
	}
	if campo != "" {
		pointer += "/" + campo
	}
	detalhe := strings.Join(e.Detalhes, "; ")
	if detalhe == "" {
		detalhe = e.Mensagem
	}
	estado := e.Estado
	if estado == "" {
		estado = "INCONSISTENCIA_ENTRADA"
	}
	return ObjetoObservabilidade{
		NObj:       numero,
		EstadoItem: estado,
		Erros: []ErroDetalheSaida{{
			Type:    fmt.Sprintf("%s/api/calculadora/observabilidade/erros?codigo=%s", base, codigo),
			Title:   titulo,
			Code:    codigo,
			Pointer: pointer,
			Detail:  detalhe,
		}},
	}
}

func resultadoJSON(status int, corpo any) (regime.Resultado, error) {
	dados, err := json.Marshal(corpo)
	if err != nil {
		return regime.Resultado{}, erroInterno("falha ao serializar resposta")
	}
	return regime.Resultado{Status: status, Corpo: dados, TipoConteudo: "application/json"}, nil
}

func (s *Servico) operacaoSaida(ctx context.Context, op *OperacaoEntrada, ctxOp *contextoOperacao) *OperacaoConsumoSaida {
	if op.GCompraGov == nil {
		return nil
	}
	compra := &CompraGovernamentalSaida{
		TpEnteGov: op.GCompraGov.TpEnteGov,
		TpOperGov: op.GCompraGov.TpOperGov,
	}
	if ctxOp.TpEnteGov != nil {
		valor := fmtAliquota(round4(ctxOp.PRedutor))
		compra.PRedutor = &valor
	}
	return &OperacaoConsumoSaida{GCompraGov: compra}
}

// processarItem executa validações e o cálculo de um item.
func (s *Servico) processarItem(ctx context.Context, op *OperacaoEntrada, item *ItemEntrada, index int, ctxOp *contextoOperacao) (*TributosOut, error) {
	if err := validarItemBasico(item); err != nil {
		return nil, err
	}
	if item.Quantidade == nil {
		q := TextoDecimal("1")
		item.Quantidade = &q
	}
	if strings.TrimSpace(item.Unidade) == "" {
		item.Unidade = "UN"
	}
	item.NCM = strings.TrimSpace(item.NCM)
	item.NBS = strings.TrimSpace(item.NBS)
	item.CST = strings.TrimSpace(item.CST)
	item.CClassTrib = strings.TrimSpace(item.CClassTrib)
	data := ctxOp.Data
	if ctxOp.TpDFe != nil && ctxOp.TpDFe.PermiteNCMZero && (item.NCM == "00" || item.NCM == "00000000") {
		item.NCM = ""
	}

	if item.NCM != "" && item.NBS != "" {
		return nil, novoErro("REG-001", "", "Não é permitido informar NCM e NBS simultaneamente para um item")
	}
	if item.NCM != "" {
		ok, err := s.Catalogo.ExisteNCM(ctx, item.NCM, data)
		if err != nil {
			return nil, novoErro("REG-024", "ncm", "NCM inválido.")
		}
		if !ok {
			return nil, novoErro("REG-002", "ncm", fmt.Sprintf("NCM de código %s não encontrada para a data %s", item.NCM, data))
		}
	}
	if item.NBS != "" {
		ok, err := s.Catalogo.ExisteNBS(ctx, item.NBS, data)
		if err != nil {
			return nil, novoErro("REG-024", "nbs", "NBS inválida.")
		}
		if !ok {
			return nil, novoErro("REG-003", "nbs", fmt.Sprintf("NBS de código %s não encontrada para a data %s", item.NBS, data))
		}
	}
	if !textoTresDigitos(item.CST) {
		return nil, novoErro("REG-024", "cst", "CST deve conter exatamente 3 dígitos.")
	}
	okCst, errCst := s.Catalogo.PossuiCst(ctx, item.CST, catalogo.TributoCBS, data)
	if errCst != nil || !okCst {
		return nil, novoErro("REG-004", "cst", fmt.Sprintf("Situação tributária (CST) não encontrada para código %s e data %s (CBS e IBS)", item.CST, data))
	}
	if !textoSeisDigitos(item.CClassTrib) {
		return nil, novoErro("REG-024", "cClassTrib", "cClassTrib deve conter exatamente 6 dígitos.")
	}

	// Base de cálculo e Imposto Seletivo (validação legada, comum a todos os itens).
	var baseItem *tributo.Decimal
	if item.BaseCalculo != nil {
		d, err := item.BaseCalculo.Decimal()
		if err != nil || d.Sinal() < 0 {
			return nil, novoErro("REG-024", "baseCalculo", "Base de cálculo inválida.")
		}
		baseItem = &d
	}
	var isBase *tributo.Decimal
	var isQtd *tributo.Decimal
	var isImpostoInf *tributo.Decimal
	if item.ImpostoSeletivo != nil {
		is := item.ImpostoSeletivo
		if is.BaseCalculo == nil {
			return nil, novoErro("REG-023", "impostoSeletivo.baseCalculo", "A base de cálculo do Imposto Seletivo deve ser informada quando o grupo de Imposto Seletivo é informado")
		}
		d, err := is.BaseCalculo.Decimal()
		if err != nil || d.Sinal() < 0 {
			return nil, novoErro("REG-024", "impostoSeletivo.baseCalculo", "Base de cálculo do Imposto Seletivo inválida.")
		}
		isBase = &d
		if is.Quantidade != nil {
			q, errQ := is.Quantidade.Decimal()
			if errQ != nil || q.Sinal() < 0 {
				return nil, novoErro("REG-024", "impostoSeletivo.quantidade", "Quantidade do Imposto Seletivo inválida.")
			}
			isQtd = &q
		}
		if is.ImpostoInformado != nil {
			imp, errI := is.ImpostoInformado.Decimal()
			if errI != nil || imp.Sinal() < 0 {
				return nil, novoErro("REG-024", "impostoSeletivo.impostoInformado", "Imposto Seletivo informado inválido.")
			}
			isImpostoInf = &imp
		}
	}

	if item.ImpostoSeletivo == nil {
		if baseItem == nil {
			return nil, novoErro("REG-025", "baseCalculo", "A base de cálculo de CBS e IBS deve ser informada quando o grupo do Imposto Seletivo não é informado")
		}
	} else {
		impostoInf := decZero()
		if isImpostoInf != nil {
			impostoInf = *isImpostoInf
		}
		if baseItem == nil {
			derivada := isBase.Somar(impostoInf)
			texto := TextoDecimal(derivada.String())
			item.BaseCalculo = &texto
			baseItem = &derivada
		} else if isImpostoInf != nil {
			esperada := isBase.Somar(impostoInf)
			if baseItem.Cmp(esperada) != 0 {
				return nil, novoErro("REG-026", "baseCalculo", fmt.Sprintf("A base de cálculo de CBS e IBS informada %s difere da soma da base de cálculo do Imposto Seletivo %s com o Imposto Seletivo informado %s", baseItem.String(), isBase.String(), impostoInf.String()))
			}
		} else if baseItem.Cmp(*isBase) < 0 {
			return nil, novoErro("REG-027", "baseCalculo", fmt.Sprintf("A base de cálculo de CBS e IBS informada %s é menor que a base de cálculo do Imposto Seletivo %s", baseItem.String(), isBase.String()))
		}
	}

	// Classificação principal (CBS/IBS).
	classePrincipal, err := s.Catalogo.ConsultarClassificacaoRegular(ctx, item.CClassTrib, catalogo.TributoCBS, data)
	if err != nil {
		if errors.Is(err, catalogo.ErrNaoEncontrado) {
			return nil, novoErro("REG-005", "cClassTrib", fmt.Sprintf("Classificação tributária não encontrada para código %s e data %s (CBS e IBS)", item.CClassTrib, data))
		}
		return nil, erroInterno("falha ao consultar classificação tributária")
	}
	if (item.NCM != "" || item.NBS != "") && classePrincipal.CST != item.CST {
		return nil, novoErro("REG-006", "cClassTrib", fmt.Sprintf("Classificação tributária (cClassTrib) de código %s não está vinculada à situação tributária (CST) de código %s (CBS e IBS)", item.CClassTrib, item.CST))
	}

	if err := s.validarAliquotasNominais(ctx, item, ctxOp.Ano, data); err != nil {
		return nil, err
	}

	tcPrincipal, ttPrincipal, err := s.tratamentoDaClassificacao(ctx, classePrincipal.ID, data)
	if err != nil {
		return nil, err
	}

	if err := s.validarVinculoTipoDFe(ctx, ctxOp.TpDFe, classePrincipal, data, "cClassTrib"); err != nil {
		return nil, err
	}

	classeEfetiva := classePrincipal
	tcEfetivo := tcPrincipal
	ttEfetivo := ttPrincipal
	temDesoneracao := false
	if tcPrincipal.ExigeDesoneracao {
		if item.TributacaoRegular == nil {
			return nil, novoErro("REG-009", "tributacaoRegular", fmt.Sprintf("Dados da tributação regular devem ser informados para cClassTrib %s e CST %s", item.CClassTrib, item.CST))
		}
		regular := item.TributacaoRegular
		regular.CST = strings.TrimSpace(regular.CST)
		regular.CClassTrib = strings.TrimSpace(regular.CClassTrib)
		if !textoTresDigitos(regular.CST) || !textoSeisDigitos(regular.CClassTrib) {
			return nil, novoErro("REG-024", "tributacaoRegular", "CST ou cClassTrib do grupo de tributação regular inválido.")
		}
		classeDesoneracao, errCL := s.Catalogo.ConsultarClassificacaoRegular(ctx, regular.CClassTrib, catalogo.TributoCBS, data)
		if errCL != nil {
			if errors.Is(errCL, catalogo.ErrNaoEncontrado) {
				return nil, novoErro("REG-005", "cClassTrib", fmt.Sprintf("Classificação tributária não encontrada para código %s e data %s (CBS e IBS)", regular.CClassTrib, data))
			}
			return nil, erroInterno("falha ao consultar classificação de tributação regular")
		}
		if (item.NCM != "" || item.NBS != "") && classeDesoneracao.CST != regular.CST {
			return nil, novoErro("REG-006", "cClassTrib", fmt.Sprintf("Classificação tributária (cClassTrib) de código %s não está vinculada à situação tributária (CST) de código %s (CBS e IBS)", regular.CClassTrib, regular.CST))
		}
		if err := s.validarVinculoTipoDFe(ctx, ctxOp.TpDFe, classeDesoneracao, data, "tributacaoRegular/cClassTrib"); err != nil {
			return nil, err
		}
		tcDesoneracao, ttDesoneracao, errT := s.tratamentoDaClassificacao(ctx, classeDesoneracao.ID, data)
		if errT != nil {
			return nil, errT
		}
		if tcDesoneracao.Incompativel {
			return nil, novoErro("REG-010", "tributacaoRegular/cClassTrib", fmt.Sprintf("Classificação tributária (cClassTrib) %s e situação tributária (CST) %s incompatíveis com suspensão", regular.CClassTrib, regular.CST))
		}
		classeEfetiva = classeDesoneracao
		tcEfetivo = tcDesoneracao
		ttEfetivo = ttDesoneracao
		temDesoneracao = true
	} else if item.TributacaoRegular != nil {
		regular := item.TributacaoRegular
		regular.CST = strings.TrimSpace(regular.CST)
		regular.CClassTrib = strings.TrimSpace(regular.CClassTrib)
		if ctxOp.TpDFe != nil {
			classeRegular, errCL := s.Catalogo.ConsultarClassificacaoRegular(ctx, regular.CClassTrib, catalogo.TributoCBS, data)
			if errCL != nil {
				if errors.Is(errCL, catalogo.ErrNaoEncontrado) || errors.Is(errCL, catalogo.ErrEntradaInvalida) {
					return nil, novoErro("REG-005", "cClassTrib", fmt.Sprintf("Classificação tributária não encontrada para código %s e data %s (CBS e IBS)", regular.CClassTrib, data))
				}
				return nil, erroInterno("falha ao consultar classificação de tributação regular")
			}
			if err := s.validarVinculoTipoDFe(ctx, ctxOp.TpDFe, classeRegular, data, "cClassTrib"); err != nil {
				return nil, err
			}
		}
	}
	memoriaClasseID := classePrincipal.ID
	memoriaTratamentoID := ttPrincipal.ID

	if err := s.validarNomenclatura(ctx, item, classeEfetiva, ctxOp.TpDFe, data); err != nil {
		return nil, err
	}

	// Imposto Seletivo.
	var isModel *modeloIS
	var classeIS *catalogo.ClassificacaoRegular
	var tcIS *catalogo.TratamentoClassificacao
	var ttIS *catalogo.TratamentoTributario
	if item.ImpostoSeletivo != nil {
		isEntrada := item.ImpostoSeletivo
		isEntrada.CST = strings.TrimSpace(isEntrada.CST)
		isEntrada.CClassTrib = strings.TrimSpace(isEntrada.CClassTrib)
		if !textoTresDigitos(isEntrada.CST) || !textoSeisDigitos(isEntrada.CClassTrib) {
			return nil, novoErro("REG-024", "impostoSeletivo.cst", "CST ou cClassTrib do Imposto Seletivo inválido.")
		}
		okIS, errIS := s.Catalogo.PossuiCst(ctx, isEntrada.CST, catalogo.TributoIS, data)
		if errIS != nil || !okIS {
			return nil, novoErro("REG-004", "cst", fmt.Sprintf("Situação tributária (CST) não encontrada para código %s e data %s (Imposto Seletivo)", isEntrada.CST, data))
		}
		clIS, errCL := s.Catalogo.ConsultarClassificacaoRegular(ctx, isEntrada.CClassTrib, catalogo.TributoIS, data)
		if errCL != nil {
			if errors.Is(errCL, catalogo.ErrNaoEncontrado) {
				return nil, novoErro("REG-005", "cClassTrib", fmt.Sprintf("Classificação tributária não encontrada para código %s e data %s (Imposto Seletivo)", isEntrada.CClassTrib, data))
			}
			return nil, erroInterno("falha ao consultar classificação do Imposto Seletivo")
		}
		if clIS.CST != isEntrada.CST {
			return nil, novoErro("REG-006", "cClassTrib", fmt.Sprintf("Classificação tributária (cClassTrib) de código %s não está vinculada à situação tributária (CST) de código %s (Imposto Seletivo)", isEntrada.CClassTrib, isEntrada.CST))
		}
		classeIS = &clIS
	}

	modelo, incidenciaIS, errModelo := s.analisarAliquotaIS(ctx, item, ctxOp.Ano, data)
	if errModelo != nil {
		return nil, errModelo
	}
	if ctxOp.TpDFe != nil && !impostoSeletivoAplicavel(ctxOp.TpDFe.Sigla) && modelo != nil {
		campo := "NCM"
		valor := item.NCM
		if strings.TrimSpace(valor) == "" {
			campo = "NBS"
			valor = item.NBS
		}
		return nil, novoErro("REG-032", "impostoSeletivo", fmt.Sprintf("O tipo de documento fiscal (tpDoc) %d não admite Imposto Seletivo, exigido para %s de código %s", ctxOp.TpDFe.Tipo, campo, valor))
	}
	isModel = modelo
	if isModel == nil && ctxOp.Ano >= 2027 && incidenciaIS {
		if item.ImpostoSeletivo == nil {
			campo := "ncm"
			valor := item.NCM
			if valor == "" {
				campo = "nbs"
				valor = item.NBS
			}
			return nil, novoErro("REG-013", "impostoSeletivo", fmt.Sprintf("Dados do Imposto Seletivo devem ser informados para %s %s e data %s", strings.ToUpper(campo), valor, data))
		}
		campo := "NCM"
		valor := item.NCM
		if strings.TrimSpace(valor) == "" {
			campo = "NBS"
			valor = item.NBS
		}
		return nil, novoErro("REG-035", "aliquotasNominais/impostoSeletivo", fmt.Sprintf("A alíquota do Imposto Seletivo deve ser informada em aliquotasNominais.impostoSeletivo para %s %s e data %s, pois ainda não foi definida em lei", campo, valor, data))
	}
	if isModel != nil {
		if item.ImpostoSeletivo == nil {
			campo := "ncm"
			valor := item.NCM
			if valor == "" {
				campo = "nbs"
				valor = item.NBS
			}
			return nil, novoErro("REG-013", "impostoSeletivo", fmt.Sprintf("Dados do Imposto Seletivo devem ser informados para %s %s e data %s", strings.ToUpper(campo), valor, data))
		}
		if isModel.AliquotaAdRem != nil {
			if isQtd == nil {
				return nil, novoErro("REG-023", "", "A quantidade do Imposto Seletivo deve ser informada para alíquota ad rem")
			}
			if isQtd.Sinal() <= 0 {
				return nil, novoErro("REG-023", "", "A quantidade do Imposto Seletivo deve ser maior do que zero para alíquota ad rem")
			}
			if strings.TrimSpace(item.ImpostoSeletivo.Unidade) == "" {
				return nil, novoErro("REG-023", "", "A unidade de medida do Imposto Seletivo deve ser informada para alíquota ad rem")
			}
		}
		if qItem, errQ := item.Quantidade.Decimal(); errQ != nil {
			return nil, novoErro("REG-024", "quantidade", "Quantidade inválida.")
		} else if qItem.Sinal() <= 0 {
			return nil, novoErro("REG-023", "", "A quantidade do item deve ser maior do que zero")
		}
		if classeIS == nil {
			return nil, novoErro("REG-005", "cClassTrib", "Classificação tributária não encontrada para Imposto Seletivo")
		}
		tc, tt, errT := s.tratamentoDaClassificacao(ctx, classeIS.ID, data)
		if errT != nil {
			return nil, errT
		}
		tcIS, ttIS = tc, tt
	}

	var isSaida *ImpostoSeletivoSaida
	isCalculado := decZero()
	if isModel != nil && classeIS != nil {
		saidaIS, vIS, errCalcIS := s.calcularIS(ctx, item, classeIS, tcIS, ttIS, isModel, data)
		if errCalcIS != nil {
			return nil, errCalcIS
		}
		isSaida = saidaIS
		isCalculado = vIS
	}

	pRedutor := ctxOp.PRedutor
	itemISInformado := decZero()
	if item.ImpostoSeletivo != nil && isImpostoInf != nil {
		itemISInformado = *isImpostoInf
	}

	classeCalculo := classeEfetiva

	resultadoCBS, err := s.calcularCbsIbs(ctx, item, classeCalculo, tcEfetivo, ttEfetivo, data, 0, 0, catalogo.TributoCBS, temDesoneracao, isCalculado, *baseItem, itemISInformado, pRedutor, ctxOp.TpEnteGov)
	if err != nil {
		return nil, err
	}
	resultadoIBSUF, err := s.calcularCbsIbs(ctx, item, classeCalculo, tcEfetivo, ttEfetivo, data, ctxOp.UFCodigo, 0, catalogo.TributoIBSUF, temDesoneracao, isCalculado, *baseItem, itemISInformado, pRedutor, ctxOp.TpEnteGov)
	if err != nil {
		return nil, err
	}
	resultadoIBSMun, err := s.calcularCbsIbs(ctx, item, classeCalculo, tcEfetivo, ttEfetivo, data, 0, ctxOp.Municipio, catalogo.TributoIBSMun, temDesoneracao, isCalculado, *baseItem, itemISInformado, pRedutor, ctxOp.TpEnteGov)
	if err != nil {
		return nil, err
	}

	transferenciaCBS := decZero()
	if ctxOp.TpEnteGov != nil {
		textoTransf, errT := s.Catalogo.PercentualTransferenciaCBS(ctx, data)
		if errT != nil {
			return nil, erroInterno("falha ao consultar transferência de CBS")
		}
		if textoTransf != nil && strings.TrimSpace(*textoTransf) != "" {
			d, errP := decTexto(*textoTransf)
			if errP != nil {
				return nil, erroInterno("percentual de transferência de CBS inválido no catálogo")
			}
			transferenciaCBS = d
		}
	}

	ibscbs := s.montarIBSCBS(ctx, item, resultadoCBS, resultadoIBSUF, resultadoIBSMun, ctxOp.TpEnteGov, data, transferenciaCBS, ctxOp.PRedutor, ctxOp.UFSigla)
	if memoriaClasseID > 0 {
		if memoria, errM := s.montarMemoriaCbsIbs(ctx, memoriaClasseID, memoriaTratamentoID, data, item, baseItem, resultadoCBS, resultadoIBSUF, resultadoIBSMun); errM == nil {
			ibscbs.MemoriaCalculo = memoria
		}
	}

	return &TributosOut{IS: isSaida, IBSCBS: ibscbs}, nil
}

func (s *Servico) validarVinculoTipoDFe(ctx context.Context, tipoDFe *catalogo.TipoDFe, classe catalogo.ClassificacaoRegular, data, campo string) error {
	if tipoDFe == nil {
		return nil
	}
	vinculada, err := s.Catalogo.TipoDFeClassificacaoVinculada(ctx, classe.ID, tipoDFe.ID, data)
	if err != nil {
		return erroInterno("falha ao validar vínculo com tipo de documento")
	}
	if !vinculada {
		return novoErro("REG-029", "cClassTrib", fmt.Sprintf("Classificação Tributária de código %s não vinculada ao tipo de documento fiscal (tpDoc) %d (CBS e IBS)", classe.Codigo, tipoDFe.Tipo))
	}
	return nil
}

func (s *Servico) tratamentoDaClassificacao(ctx context.Context, classificacaoID int64, data string) (*catalogo.TratamentoClassificacao, *catalogo.TratamentoTributario, error) {
	tc, err := s.Catalogo.ConsultarTratamentoClassificacao(ctx, classificacaoID, data)
	if err != nil {
		if errors.Is(err, catalogo.ErrNaoEncontrado) {
			return nil, nil, novoErro("REG-008", "cClassTrib", fmt.Sprintf("Tratamento tributário não encontrado para classificação tributária com id %d e data %s", classificacaoID, data))
		}
		return nil, nil, erroInterno("falha ao consultar tratamento de classificação")
	}
	tt, err := s.Catalogo.ConsultarTratamentoTributario(ctx, tc.TratamentoID)
	if err != nil {
		if errors.Is(err, catalogo.ErrNaoEncontrado) {
			return nil, nil, novoErro("CAL-009", "", fmt.Sprintf("Tratamento tributário com id %d não encontrado", tc.TratamentoID))
		}
		return nil, nil, erroInterno("falha ao consultar tratamento tributário")
	}
	return &tc, &tt, nil
}

func (s *Servico) validarAliquotasNominais(ctx context.Context, item *ItemEntrada, ano int, data string) error {
	if ano < 2027 {
		if informouAliquotasNominais(item.AliquotasNominais) {
			return novoErro("REG-036", "aliquotasNominais", "As alíquotas nominais não podem ser informadas para operações com fato gerador anterior a 01/01/2027, pois a calculadora resolve as alíquotas vigentes")
		}
		return nil
	}
	st, err := s.Catalogo.ConsultarSituacaoTributariaRegular(ctx, item.CST, catalogo.TributoCBS, data)
	if err != nil {
		return nil
	}
	if !st.IndGIBSCBS {
		return nil
	}
	a := item.AliquotasNominais
	if a == nil || a.CBS == nil || a.IBSEstadual == nil || a.IBSMunicipal == nil {
		return novoErro("REG-037", "aliquotasNominais", "As alíquotas nominais (os três campos cbs, ibsEstadual e ibsMunicipal) devem ser informadas para operações com fato gerador a partir de 01/01/2027")
	}
	return nil
}

func informouAliquotasNominais(a *AliquotasNominaisInput) bool {
	if a == nil {
		return false
	}
	if a.CBS != nil || a.IBSEstadual != nil || a.IBSMunicipal != nil {
		return true
	}
	if a.ImpostoSeletivo != nil && (a.ImpostoSeletivo.AdValorem != nil || a.ImpostoSeletivo.AdRem != nil) {
		return true
	}
	return false
}

func (s *Servico) validarNomenclatura(ctx context.Context, item *ItemEntrada, classe catalogo.ClassificacaoRegular, tipoDFe *catalogo.TipoDFe, data string) error {
	if tipoDFe != nil {
		return s.validarNomenclaturaTipoDFe(ctx, item, classe, tipoDFe, data)
	}
	if item.NCM != "" {
		return s.validarNCMAplicavel(ctx, item.NCM, classe, data)
	}
	if item.NBS != "" {
		return s.validarNBSAplicavel(ctx, item.NBS, classe, data)
	}
	temNCM, err := s.Catalogo.TemAnexoNCM(ctx, classe.ID, data)
	if err != nil {
		return erroInterno("falha ao verificar anexo NCM")
	}
	if temNCM {
		return novoErro("REG-015", "ncm", "NCM completo não informado")
	}
	temNBS, err := s.Catalogo.TemAnexoNBS(ctx, classe.ID, data)
	if err != nil {
		return erroInterno("falha ao verificar anexo NBS")
	}
	if temNBS {
		return novoErro("REG-016", "nbs", "NBS completo não informado")
	}
	return nil
}

func (s *Servico) validarNomenclaturaTipoDFe(ctx context.Context, item *ItemEntrada, classe catalogo.ClassificacaoRegular, tipoDFe *catalogo.TipoDFe, data string) error {
	sigla := normalizarSigla(tipoDFe.Sigla)
	resultado, err := s.determinarNomenclaturaTipoDFe(ctx, classe, tipoDFe, sigla, data)
	if err != nil {
		return err
	}
	switch resultado {
	case "NCM", "EXCECAO_NCM":
		if item.NBS != "" {
			return novoErro("REG-030", "", fmt.Sprintf("NBS não permitida para a Classificação Tributária de código %s no tipo de documento %s", classe.Codigo, tipoDFe.Sigla))
		}
		if len(item.NCM) != 8 {
			return novoErro("REG-015", "ncm", "NCM completo não informado")
		}
		return s.validarNCMAplicavel(ctx, item.NCM, classe, data)
	case "NBS", "EXCECAO_NBS":
		if item.NCM != "" {
			return novoErro("REG-030", "", fmt.Sprintf("NCM não permitida para a Classificação Tributária de código %s no tipo de documento %s", classe.Codigo, tipoDFe.Sigla))
		}
		if len(item.NBS) != 9 {
			return novoErro("REG-016", "nbs", "NBS completo não informado")
		}
		return s.validarNBSAplicavel(ctx, item.NBS, classe, data)
	case "MISTO":
		if item.NCM != "" {
			if len(item.NCM) != 8 {
				return novoErro("REG-015", "ncm", "NCM completo não informado")
			}
			return s.validarNCMAplicavel(ctx, item.NCM, classe, data)
		}
		if item.NBS != "" {
			if len(item.NBS) != 9 {
				return novoErro("REG-016", "nbs", "NBS completo não informado")
			}
			return s.validarNBSAplicavel(ctx, item.NBS, classe, data)
		}
		return novoErro("REG-033", "", fmt.Sprintf("A Classificação Tributária de código %s exige NCM ou NBS completo para o tipo de documento %s", classe.Codigo, tipoDFe.Sigla))
	default:
		if item.NCM == "" && item.NBS == "" {
			return nil
		}
		if sigla == "NFSE" {
			if item.NCM != "" {
				return novoErro("REG-030", "ncm", fmt.Sprintf("NCM incompatível com o tipo de documento %s", tipoDFe.Sigla))
			}
			return nil
		}
		if sigla == "NFE" || sigla == "NFCE" {
			if item.NBS != "" {
				return novoErro("REG-030", "nbs", fmt.Sprintf("NBS incompatível com o tipo de documento %s", tipoDFe.Sigla))
			}
			return nil
		}
		if item.NCM != "" {
			return s.validarNCMAplicavel(ctx, item.NCM, classe, data)
		}
		return s.validarNBSAplicavel(ctx, item.NBS, classe, data)
	}
}

func (s *Servico) determinarNomenclaturaTipoDFe(ctx context.Context, classe catalogo.ClassificacaoRegular, tipoDFe *catalogo.TipoDFe, sigla, data string) (string, error) {
	compativel, err := s.Catalogo.TipoDFeClassificacaoVinculada(ctx, classe.ID, tipoDFe.ID, data)
	if err != nil {
		return "", erroInterno("falha ao validar vínculo com tipo de documento")
	}
	if !compativel {
		return "SEM", nil
	}
	if classe.Codigo == "200038" || classe.Codigo == "515001" {
		switch sigla {
		case "NFE", "NFCE":
			return "EXCECAO_NCM", nil
		case "NFSE":
			return "EXCECAO_NBS", nil
		default:
			return "SEM", nil
		}
	}
	temNCM, err := s.Catalogo.TemAnexoNCM(ctx, classe.ID, data)
	if err != nil {
		return "", erroInterno("falha ao verificar anexo NCM")
	}
	temNBS, err := s.Catalogo.TemAnexoNBS(ctx, classe.ID, data)
	if err != nil {
		return "", erroInterno("falha ao verificar anexo NBS")
	}
	if (sigla == "NFE" || sigla == "NFCE") && !temNCM {
		return "SEM", nil
	}
	if sigla == "NFSE" {
		switch {
		case temNCM && temNBS:
			return "MISTO", nil
		case temNCM:
			return "NCM", nil
		case temNBS:
			return "NBS", nil
		default:
			return "SEM", nil
		}
	}
	if sigla == "NFE" || sigla == "NFCE" {
		return "NCM", nil
	}
	return "SEM", nil
}

func (s *Servico) validarNCMAplicavel(ctx context.Context, ncm string, classe catalogo.ClassificacaoRegular, data string) error {
	temAnexo, err := s.Catalogo.TemAnexoNCM(ctx, classe.ID, data)
	if err != nil {
		return erroInterno("falha ao verificar anexo NCM")
	}
	if !temAnexo {
		return nil
	}
	if len(ncm) != 8 {
		return novoErro("REG-015", "ncm", "NCM completo não informado")
	}
	aplicavel, err := s.Catalogo.NCMAplicavel(ctx, ncm, classe.ID, data)
	if err != nil {
		return erroInterno("falha ao validar NCM aplicável")
	}
	if !aplicavel {
		return novoErro("REG-011", "ncm", fmt.Sprintf("NCM de código %s não vinculada à Classificação Tributária de código %s (CBS e IBS)", ncm, classe.Codigo))
	}
	return nil
}

func (s *Servico) validarNBSAplicavel(ctx context.Context, nbs string, classe catalogo.ClassificacaoRegular, data string) error {
	temAnexo, err := s.Catalogo.TemAnexoNBS(ctx, classe.ID, data)
	if err != nil {
		return erroInterno("falha ao verificar anexo NBS")
	}
	if !temAnexo {
		return nil
	}
	if len(nbs) != 9 {
		return novoErro("REG-016", "nbs", "NBS completo não informado")
	}
	aplicavel, err := s.Catalogo.NBSAplicavel(ctx, nbs, classe.ID, data)
	if err != nil {
		return erroInterno("falha ao validar NBS aplicável")
	}
	if !aplicavel {
		return novoErro("REG-012", "nbs", fmt.Sprintf("NBS de código %s não vinculada à Classificação Tributária de código %s (CBS e IBS)", nbs, classe.Codigo))
	}
	return nil
}

func normalizarSigla(sigla string) string {
	r := strings.NewReplacer(" ", "", "-", "", "_", "")
	return strings.ToUpper(r.Replace(sigla))
}

func impostoSeletivoAplicavel(sigla string) bool {
	switch normalizarSigla(sigla) {
	case "NFE", "NFCE":
		return true
	default:
		return false
	}
}

func textoTresDigitos(v string) bool {
	if len(v) != 3 {
		return false
	}
	for i := 0; i < len(v); i++ {
		if v[i] < '0' || v[i] > '9' {
			return false
		}
	}
	return true
}

func textoSeisDigitos(v string) bool {
	if len(v) != 6 {
		return false
	}
	for i := 0; i < len(v); i++ {
		if v[i] < '0' || v[i] > '9' {
			return false
		}
	}
	return true
}
