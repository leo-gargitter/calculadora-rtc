package simples

import (
	"context"
	"encoding/json"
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

// Servico implementa regime.Regime para o Simples Nacional.
type Servico struct {
	Catalogo *catalogo.Catalogo
}

func NovoServico(cat *catalogo.Catalogo) *Servico {
	return &Servico{Catalogo: cat}
}

func (s *Servico) Calcular(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	switch req.Operacao {
	case "calcularObservabilidadeSimplesNacional", "calcularTributosSimplesNacional":
		return s.processar(ctx, req.Corpo, true)
	case "calcularObservabilidadeSimplesNacionalNaoAssistido", "calcularTributosSimplesNacionalNaoAssistido":
		return s.processar(ctx, req.Corpo, false)
	default:
		return regime.Resultado{}, &Erro{
			Codigo:     "HTTP-501",
			Mensagem:   "operacao nao implementada",
			StatusCode: http.StatusNotImplemented,
		}
	}
}

func (s *Servico) processar(ctx context.Context, corpo []byte, classico bool) (regime.Resultado, error) {
	if s == nil || s.Catalogo == nil {
		return regime.Resultado{}, &Erro{Codigo: "HTTP-500", Mensagem: "catálogo indisponível", StatusCode: http.StatusInternalServerError}
	}
	var op OperacaoEntrada
	if len(strings.TrimSpace(string(corpo))) == 0 {
		return regime.Resultado{}, &Erro{Codigo: "HTTP-400", Mensagem: "corpo da requisicao invalido", StatusCode: http.StatusBadRequest}
	}
	if err := json.Unmarshal(corpo, &op); err != nil {
		return regime.Resultado{}, &Erro{Codigo: "HTTP-400", Mensagem: "corpo da requisicao invalido", StatusCode: http.StatusBadRequest}
	}
	var (
		saida OperacaoSaida
		err   error
	)
	if classico {
		saida, err = s.processarClassico(ctx, op)
	} else {
		saida, err = s.processarNaoAssistido(ctx, op)
	}
	if err != nil {
		return regime.Resultado{}, err
	}
	return resultadoJSON(http.StatusOK, saida)
}

type coletorItem struct {
	index   int
	baseURL string
	erros   []ocorrencia
	estado  string
}

func novoColetor(index int) *coletorItem {
	return &coletorItem{index: index, baseURL: baseURLPadrao, estado: "CALCULADO"}
}

func (c *coletorItem) adicionarErro(codigo int, campo, detalhe string) {
	if c.estado == "CALCULADO" {
		c.estado = "INCONSISTENCIA_ENTRADA"
	}
	pointer := fmt.Sprintf("#/itens/%d/%s", c.index, campo)
	c.erros = append(c.erros, ocorrencia{codigo: codigo, pointer: pointer, detalhe: detalhe})
}

func (c *coletorItem) adicionarErroPointer(codigo int, pointer, detalhe string) {
	if c.estado == "CALCULADO" {
		c.estado = "INCONSISTENCIA_ENTRADA"
	}
	c.erros = append(c.erros, ocorrencia{codigo: codigo, pointer: pointer, detalhe: detalhe})
}

func (c *coletorItem) adicionarNaoImplementado(codigo int, campo, detalhe string) {
	c.estado = "NAO_IMPLEMENTADO"
	c.erros = append(c.erros, ocorrencia{codigo: codigo, campo: campo, detalhe: detalhe})
}

func (c *coletorItem) temErros() bool { return len(c.erros) > 0 }

func (c *coletorItem) detalhes(baseURL string) []detalheErro {
	out := make([]detalheErro, 0, len(c.erros))
	for _, e := range c.erros {
		out = append(out, e.comTitulo().paraDetalhe(baseURL))
	}
	return out
}

func inteiroOpcional(valor string) *int {
	if strings.TrimSpace(valor) == "" {
		return nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(valor))
	if err != nil {
		return nil
	}
	return &n
}

func validarDataISO(data string) *time.Time {
	texto := strings.TrimSpace(data)
	if texto == "" {
		return nil
	}
	d, err := time.Parse("2006-01-02", texto)
	if err != nil || d.Format("2006-01-02") != texto {
		return nil
	}
	return &d
}

// ─── Validação global comum ──────────────────────────────────────────────────

func validarCamposGlobais(op OperacaoEntrada, erros *errosGlobais) *time.Time {
	if strings.TrimSpace(op.ID) == "" {
		*erros = append(*erros, ocorrencia{codigo: 13, campo: "id", detalhe: "O identificador da operação (id) é obrigatório."})
	}
	if strings.TrimSpace(op.Versao) == "" {
		*erros = append(*erros, ocorrencia{codigo: 13, campo: "versao", detalhe: "A versão do payload (versao) é obrigatória."})
	}
	var data *time.Time
	if strings.TrimSpace(op.Data) == "" {
		*erros = append(*erros, ocorrencia{codigo: 12, campo: "data", detalhe: "A data do fato gerador é obrigatória."})
	} else if d := validarDataISO(op.Data); d == nil {
		*erros = append(*erros, ocorrencia{codigo: 12, campo: "data", detalhe: fmt.Sprintf("Data inválida, recebido: '%s' (esperado YYYY-MM-DD).", op.Data)})
	} else {
		data = d
	}
	if strings.TrimSpace(op.TpEnteGov) != "" {
		v := inteiroOpcional(op.TpEnteGov)
		if v == nil || *v < 1 || *v > 4 {
			*erros = append(*erros, ocorrencia{codigo: 24, campo: "tpEnteGov", detalhe: fmt.Sprintf("Tipo de ente governamental inválido, recebido: '%s' (esperado 1, 2, 3 ou 4).", op.TpEnteGov)})
		}
	}
	if len(op.Itens) == 0 {
		*erros = append(*erros, ocorrencia{codigo: 11, campo: "itens", detalhe: "A lista de itens é obrigatória e não pode estar vazia."})
	}
	return data
}

// ─── Endpoint clássico ───────────────────────────────────────────────────────

func (s *Servico) processarClassico(ctx context.Context, op OperacaoEntrada) (OperacaoSaida, error) {
	var erros errosGlobais
	data := validarCamposGlobais(op, &erros)
	s.validarEscopoClassico(ctx, op, data, &erros)
	if err := erros.erro(); err != nil {
		return OperacaoSaida{}, err
	}
	dataTexto := strings.TrimSpace(op.Data)

	crt, _ := strconv.Atoi(strings.TrimSpace(op.CRT))
	var enq catalogo.EnquadramentoRegimeSimples
	var err error
	switch crt {
	case 1:
		enq, err = s.Catalogo.BuscarEnquadramentoRegimeSimples(ctx, "CRT", ptrInt(1), nil, nil, nil, dataTexto)
	case 2:
		enq, err = s.Catalogo.BuscarEnquadramentoRegimeSimples(ctx, "CRT", ptrInt(2), nil, nil, nil, dataTexto)
	default:
		enq, err = s.Catalogo.BuscarEnquadramentoRegimeSimples(ctx, "CRT", ptrInt(3), ptrInt(2), nil, nil, dataTexto)
	}
	if err != nil {
		detalhe := fmt.Sprintf("Não há parametrização de regime de apuração do Simples Nacional vigente para CRT=%s e tpRegimeIBSCBS=%s na data '%s'.",
			strings.TrimSpace(op.CRT), strings.TrimSpace(op.TpRegimeIBSCBS), dataTexto)
		return OperacaoSaida{}, errosGlobais{{codigo: 26, campo: "CRT", detalhe: detalhe}}.erro()
	}
	regimeAp := enq.Regime
	tpEnteGov := inteiroOpcional(op.TpEnteGov)
	fator, ocorrFator := s.fatorCompraGov(ctx, tpEnteGov, dataTexto)
	if ocorrFator != nil {
		return OperacaoSaida{}, errosGlobais{*ocorrFator}.erro()
	}
	var doc *catalogo.TipoDFeCalculoSimples
	if tpDoc, e := strconv.ParseInt(strings.TrimSpace(op.TpDoc), 10, 64); e == nil {
		if d, e2 := s.Catalogo.BuscarTipoDFeCalculoSimples(ctx, tpDoc, dataTexto); e2 == nil {
			doc = &d
		}
	}

	ctxOp := &contextoItens{
		classico:         true,
		data:             dataTexto,
		tpDoc:            int64(mustAtoi(op.TpDoc)),
		doc:              doc,
		regime:           regimeAp,
		vocabRegime:      "CRT",
		vocabTipoReceita: "",
		tpEnteGov:        tpEnteGov,
		fatorTransicao:   fator,
		siglaDfe:         "",
		permiteNcmZero:   false,
		admiteIS:         true,
		normalizarCAtiv:  false,
	}
	if doc != nil {
		ctxOp.siglaDfe = doc.Sigla
		ctxOp.permiteNcmZero = doc.PermiteNCMZero
	}
	objetos := make([]ObjetoOut, 0, len(op.Itens))
	for i, item := range op.Itens {
		objetos = append(objetos, s.processarItem(ctx, ctxOp, i, item, nil, nil))
	}
	sort.SliceStable(objetos, func(i, j int) bool { return objetos[i].NObj < objetos[j].NObj })

	oper := OperacaoOut{Data: op.Data, TpDoc: op.TpDoc, CRT: op.CRT}
	if strings.TrimSpace(op.TpRegimeIBSCBS) != "" {
		oper.TpRegimeIBSCBS = ptrTexto(op.TpRegimeIBSCBS)
	}
	if strings.TrimSpace(op.TpEnteGov) != "" {
		oper.TpEnteGov = ptrTexto(op.TpEnteGov)
	}
	return OperacaoSaida{Oper: oper, Objetos: objetos, Total: totalizar(objetos)}, nil
}

func (s *Servico) validarEscopoClassico(ctx context.Context, op OperacaoEntrada, data *time.Time, erros *errosGlobais) {
	if strings.TrimSpace(op.TpDoc) == "" {
		*erros = append(*erros, ocorrencia{codigo: 14, campo: "tpDoc", detalhe: "O tipo de documento fiscal (tpDoc) é obrigatório e não foi informado."})
	} else {
		tpDoc := inteiroOpcional(op.TpDoc)
		if tpDoc == nil {
			*erros = append(*erros, ocorrencia{codigo: 15, campo: "tpDoc", detalhe: fmt.Sprintf("Tipo de documento não suportado pelo cálculo do Simples Nacional, recebido: '%s'.", op.TpDoc)})
		} else if data != nil {
			semTrat, _ := s.Catalogo.TipoDFeSemTratamentoCalculadora(ctx, int64(*tpDoc), strings.TrimSpace(op.Data))
			if semTrat {
				*erros = append(*erros, ocorrencia{codigo: 15, campo: "tpDoc", detalhe: fmt.Sprintf("Tipo de documento fiscal (tpDoc) de código %d ainda não possui tratamento implementado no cálculo do Simples Nacional.", *tpDoc)})
			} else if _, err := s.Catalogo.BuscarTipoDFeCalculoSimples(ctx, int64(*tpDoc), strings.TrimSpace(op.Data)); err != nil {
				*erros = append(*erros, ocorrencia{codigo: 15, campo: "tpDoc", detalhe: fmt.Sprintf("Tipo de documento não suportado pelo cálculo do Simples Nacional, recebido: '%s'.", op.TpDoc)})
			}
		}
	}

	crt := inteiroOpcional(op.CRT)
	if crt == nil || *crt < 1 || *crt > 4 {
		*erros = append(*erros, ocorrencia{codigo: 16, campo: "CRT", detalhe: fmt.Sprintf("O Código de Regime Tributário (CRT) é obrigatório e deve ser 1, 2, 3 ou 4, recebido: '%s'.", op.CRT)})
		return
	}
	tpRegimeInformado := strings.TrimSpace(op.TpRegimeIBSCBS) != ""
	var tpRegime *int
	if tpRegimeInformado {
		tpRegime = inteiroOpcional(op.TpRegimeIBSCBS)
		if tpRegime == nil || (*tpRegime != 1 && *tpRegime != 2) {
			*erros = append(*erros, ocorrencia{codigo: 17, campo: "tpRegimeIBSCBS", detalhe: fmt.Sprintf("Tipo de regime de apuração do IBS/CBS inválido, recebido: '%s' (esperado 1 ou 2).", op.TpRegimeIBSCBS)})
			return
		}
	}
	if *crt == 4 && tpRegimeInformado {
		*erros = append(*erros, ocorrencia{codigo: 18, campo: "tpRegimeIBSCBS", detalhe: "CRT=4 (MEI) não admite tpRegimeIBSCBS algum (regra C21a-30 da NT 2026.005)."})
	} else if (*crt == 1 || *crt == 2) && tpRegime != nil && *tpRegime == 2 {
		*erros = append(*erros, ocorrencia{codigo: 18, campo: "tpRegimeIBSCBS", detalhe: fmt.Sprintf("CRT=%d não admite tpRegimeIBSCBS=2 (regra C21a-10 da NT 2026.005).", *crt)})
	} else if *crt == 3 && tpRegime != nil && *tpRegime == 1 {
		*erros = append(*erros, ocorrencia{codigo: 18, campo: "tpRegimeIBSCBS", detalhe: "CRT=3 não admite tpRegimeIBSCBS=1 (regra C21a-20 da NT 2026.005)."})
	}
	if *crt == 4 {
		*erros = append(*erros, ocorrencia{codigo: 19, campo: "CRT", detalhe: "Operação fora do escopo do cálculo do Simples Nacional: MEI (CRT=4) está fora do Evento de Tributação do Simples Nacional."})
	}
	if tpRegime != nil && *tpRegime == 1 {
		*erros = append(*erros, ocorrencia{codigo: 19, campo: "tpRegimeIBSCBS", detalhe: "Operação fora do escopo do cálculo do Simples Nacional: optante pelo regime regular do IBS/CBS (tpRegimeIBSCBS=1) tem a tributação calculada pelo regime regular, não por este endpoint."})
	}
	if *crt == 3 && !tpRegimeInformado {
		*erros = append(*erros, ocorrencia{codigo: 19, campo: "CRT", detalhe: "Operação fora do escopo do cálculo do Simples Nacional: CRT=3 sem tpRegimeIBSCBS=2 (regime normal puro) não é Simples Nacional."})
	}
}

// ─── Endpoint não assistido ──────────────────────────────────────────────────

func (s *Servico) processarNaoAssistido(ctx context.Context, op OperacaoEntrada) (OperacaoSaida, error) {
	var erros errosGlobais
	data := validarCamposGlobais(op, &erros)
	dataTexto := strings.TrimSpace(op.Data)
	var doc *catalogo.TipoDFeCalculoSimples
	if data != nil {
		doc = s.validarDocumentoNaoAssistido(ctx, op, data, &erros)
		if doc != nil {
			s.validarRegimeNaoAssistido(op, doc.Vocabulario, &erros)
			s.validarQuantidadeItens(op, doc, &erros)
		}
	} else if strings.TrimSpace(op.TpDoc) == "" {
		erros = append(erros, ocorrencia{codigo: 14, campo: "tpDoc", detalhe: "O tipo de documento fiscal (tpDoc) é obrigatório e não foi informado."})
	} else if inteiroOpcional(op.TpDoc) == nil {
		erros = append(erros, ocorrencia{codigo: 15, campo: "tpDoc", detalhe: fmt.Sprintf("Tipo de documento não suportado pelo cálculo do Simples Nacional, recebido: '%s'.", op.TpDoc)})
	}
	if err := erros.erro(); err != nil {
		return OperacaoSaida{}, err
	}

	vocab := doc.Vocabulario
	crt := inteiroOpcional(op.CRT)
	tpRegime := inteiroOpcional(op.TpRegimeIBSCBS)
	opSimpNac := inteiroOpcional(op.OpSimpNac)
	regApIBSCBSSN := inteiroOpcional(op.RegApIBSCBSSN)
	regApTribSN := inteiroOpcional(op.RegApTribSN)
	enq, err := s.Catalogo.BuscarEnquadramentoRegimeSimples(ctx, vocab, crt, tpRegime, opSimpNac, regApIBSCBSSN, dataTexto)
	if err != nil {
		errGlobal := erroForaDoEscopo(vocab, op, crt, tpRegime, opSimpNac, regApIBSCBSSN, dataTexto)
		return OperacaoSaida{}, errGlobal.erro()
	}
	regimeAp := enq.Regime
	tpEnteGov := inteiroOpcional(op.TpEnteGov)
	fator, errFator := s.fatorCompraGov(ctx, tpEnteGov, dataTexto)
	if errFator != nil {
		return OperacaoSaida{}, errosGlobais{*errFator}.erro()
	}

	var linha *linhaAliquotas
	var situacoes []catalogo.SituacaoISSParAliquotaSimples
	if regimeAp.CalculaTributos {
		linha = construirLinha(op.AliquotasEfetivas, &erros)
		if err := erros.erro(); err != nil {
			return OperacaoSaida{}, err
		}
		situacoes, _ = s.Catalogo.ListarSituacoesISSParAliquotaSimples(ctx, dataTexto)
	}
	ctxOp := &contextoItens{
		classico:         false,
		data:             dataTexto,
		tpDoc:            doc.TipoDFe,
		doc:              doc,
		regime:           regimeAp,
		vocabRegime:      vocab,
		vocabTipoReceita: vocab,
		tpEnteGov:        tpEnteGov,
		fatorTransicao:   fator,
		siglaDfe:         doc.Sigla,
		permiteNcmZero:   doc.PermiteNCMZero,
		admiteIS:         doc.AdmiteIS,
		normalizarCAtiv:  true,
		casasAliquota:    doc.CasasAliquota,
		linha:            linha,
		situacoes:        situacoes,
		fatosOperacao:    map[string]int{},
	}
	colocar := func(campo string, v *int) {
		if v != nil {
			ctxOp.fatosOperacao[campo] = *v
		}
	}
	colocar("CRT", crt)
	colocar("regApIBSCBSSN", regApIBSCBSSN)
	colocar("regApTribSN", regApTribSN)

	avisosOp := avisosOperacao(vocab, regimeAp, op, crt, tpRegime, opSimpNac, regApIBSCBSSN, regApTribSN, linha)
	resolucoes := make([]ResolucaoItemOut, 0, len(op.Itens))
	objetos := make([]ObjetoOut, 0, len(op.Itens))
	for i, item := range op.Itens {
		var res *ResolucaoItemOut
		obj := s.processarItem(ctx, ctxOp, i, item, &res, &avisosOp)
		if res == nil {
			res = &ResolucaoItemOut{
				Numero:  item.Numero,
				CAtivSN: cAtivPtr(normalizarCAtivSN(item.CAtivSN, true)),
				Motivo:  "ATIVIDADE_DESCONHECIDA",
				Avisos:  []string{},
			}
		}
		resolucoes = append(resolucoes, *res)
		objetos = append(objetos, obj)
	}
	sort.SliceStable(objetos, func(i, j int) bool { return objetos[i].NObj < objetos[j].NObj })

	oper := OperacaoOut{Data: op.Data, TpDoc: op.TpDoc, RegimeApuracao: ptrTexto(regimeAp.Codigo)}
	if strings.TrimSpace(op.CRT) != "" {
		oper.CRT = op.CRT
	}
	if strings.TrimSpace(op.TpRegimeIBSCBS) != "" {
		oper.TpRegimeIBSCBS = ptrTexto(op.TpRegimeIBSCBS)
	}
	if strings.TrimSpace(op.OpSimpNac) != "" {
		oper.OpSimpNac = ptrTexto(op.OpSimpNac)
	}
	if strings.TrimSpace(op.RegApIBSCBSSN) != "" {
		oper.RegApIBSCBSSN = ptrTexto(op.RegApIBSCBSSN)
	}
	if strings.TrimSpace(op.RegApTribSN) != "" {
		oper.RegApTribSN = ptrTexto(op.RegApTribSN)
	}
	if strings.TrimSpace(op.TpEnteGov) != "" {
		oper.TpEnteGov = ptrTexto(op.TpEnteGov)
	}
	saida := OperacaoSaida{Oper: oper, Objetos: objetos, Total: totalizar(objetos)}
	if regimeAp.CalculaTributos && linha != nil {
		saida.ResolucaoAliquotas = &ResolucaoAliquotasOut{
			FatorR:       linha.fatorR,
			IndSublimite: linha.impedimento,
			Itens:        resolucoes,
			Avisos:       avisosOp,
		}
	}
	return saida, nil
}

func (s *Servico) validarDocumentoNaoAssistido(ctx context.Context, op OperacaoEntrada, data *time.Time, erros *errosGlobais) *catalogo.TipoDFeCalculoSimples {
	if strings.TrimSpace(op.TpDoc) == "" {
		*erros = append(*erros, ocorrencia{codigo: 14, campo: "tpDoc", detalhe: "O tipo de documento fiscal (tpDoc) é obrigatório e não foi informado."})
		return nil
	}
	tpDoc := inteiroOpcional(op.TpDoc)
	if tpDoc != nil {
		semTrat, _ := s.Catalogo.TipoDFeSemTratamentoCalculadora(ctx, int64(*tpDoc), strings.TrimSpace(op.Data))
		if semTrat {
			*erros = append(*erros, ocorrencia{codigo: 15, campo: "tpDoc", detalhe: fmt.Sprintf("Tipo de documento fiscal (tpDoc) de código %d ainda não possui tratamento implementado no cálculo do Simples Nacional.", *tpDoc)})
			return nil
		}
	}
	if tpDoc == nil {
		*erros = append(*erros, ocorrencia{codigo: 15, campo: "tpDoc", detalhe: fmt.Sprintf("Tipo de documento não suportado pelo cálculo do Simples Nacional, recebido: '%s'.", op.TpDoc)})
		return nil
	}
	d, err := s.Catalogo.BuscarTipoDFeCalculoSimples(ctx, int64(*tpDoc), strings.TrimSpace(op.Data))
	if err != nil {
		*erros = append(*erros, ocorrencia{codigo: 15, campo: "tpDoc", detalhe: fmt.Sprintf("Tipo de documento não suportado pelo cálculo do Simples Nacional, recebido: '%s'.", op.TpDoc)})
		return nil
	}
	return &d
}

func (s *Servico) validarRegimeNaoAssistido(op OperacaoEntrada, vocab string, erros *errosGlobais) {
	if vocab == "NFSE" {
		proibido := func(valor, campo string) {
			if strings.TrimSpace(valor) != "" {
				*erros = append(*erros, ocorrencia{codigo: 33, campo: campo, detalhe: fmt.Sprintf("O campo %s não pertence ao vocabulário de regime do NFS-e, recebido: '%s'.", campo, valor)})
			}
		}
		proibido(op.CRT, "CRT")
		proibido(op.TpRegimeIBSCBS, "tpRegimeIBSCBS")
		opSimpNac := inteiroOpcional(op.OpSimpNac)
		if opSimpNac == nil || *opSimpNac < 1 || *opSimpNac > 4 {
			*erros = append(*erros, ocorrencia{codigo: 30, campo: "opSimpNac", detalhe: fmt.Sprintf("A situação perante o Simples Nacional (opSimpNac) é obrigatória na NFS-e e deve ser 1, 2, 3 ou 4, recebido: '%s'.", op.OpSimpNac)})
			return
		}
		validarCampoNfse(op.RegApIBSCBSSN, "regApIBSCBSSN", *opSimpNac, 31, "regra 313 da NFS-e", erros)
		validarCampoNfse(op.RegApTribSN, "regApTribSN", *opSimpNac, 32, "regra E0166 da NFS-e, estendida pela NT 009", erros)
		return
	}
	proibido := func(valor, campo string) {
		if strings.TrimSpace(valor) != "" {
			*erros = append(*erros, ocorrencia{codigo: 33, campo: campo, detalhe: fmt.Sprintf("O campo %s não pertence ao vocabulário de regime do documento com CRT, recebido: '%s'.", campo, valor)})
		}
	}
	proibido(op.OpSimpNac, "opSimpNac")
	proibido(op.RegApIBSCBSSN, "regApIBSCBSSN")
	proibido(op.RegApTribSN, "regApTribSN")
	crt := inteiroOpcional(op.CRT)
	if crt == nil || *crt < 1 || *crt > 4 {
		*erros = append(*erros, ocorrencia{codigo: 16, campo: "CRT", detalhe: fmt.Sprintf("O Código de Regime Tributário (CRT) é obrigatório e deve ser 1, 2, 3 ou 4, recebido: '%s'.", op.CRT)})
		return
	}
	tpRegimeInformado := strings.TrimSpace(op.TpRegimeIBSCBS) != ""
	if !tpRegimeInformado {
		return
	}
	tpRegime := inteiroOpcional(op.TpRegimeIBSCBS)
	if tpRegime == nil || (*tpRegime != 1 && *tpRegime != 2) {
		*erros = append(*erros, ocorrencia{codigo: 17, campo: "tpRegimeIBSCBS", detalhe: fmt.Sprintf("Tipo de regime de apuração do IBS/CBS inválido, recebido: '%s' (esperado 1 ou 2).", op.TpRegimeIBSCBS)})
		return
	}
	if *crt == 4 {
		detalhe := "CRT=4 (MEI) não admite tpRegimeIBSCBS algum (regras C21a-10 e C21a-30 da NT 2026.005)."
		if *tpRegime != 2 {
			detalhe = "CRT=4 (MEI) não admite tpRegimeIBSCBS algum (regra C21a-30 da NT 2026.005)."
		}
		*erros = append(*erros, ocorrencia{codigo: 18, campo: "tpRegimeIBSCBS", detalhe: detalhe})
	} else if (*crt == 1 || *crt == 2) && *tpRegime == 2 {
		*erros = append(*erros, ocorrencia{codigo: 18, campo: "tpRegimeIBSCBS", detalhe: fmt.Sprintf("CRT=%d não admite tpRegimeIBSCBS=2 (regra C21a-10 da NT 2026.005).", *crt)})
	} else if *crt == 3 && *tpRegime == 1 {
		*erros = append(*erros, ocorrencia{codigo: 18, campo: "tpRegimeIBSCBS", detalhe: "CRT=3 não admite tpRegimeIBSCBS=1 (regra C21a-20 da NT 2026.005)."})
	}
}

func validarCampoNfse(valor, campo string, opSimpNac, codigo int, regraObrigatorio string, erros *errosGlobais) {
	informado := strings.TrimSpace(valor) != ""
	optante := opSimpNac == 3 || opSimpNac == 4
	if informado {
		convertido := inteiroOpcional(valor)
		if convertido == nil || *convertido < 1 || *convertido > 3 {
			*erros = append(*erros, ocorrencia{codigo: codigo, campo: campo, detalhe: fmt.Sprintf("O %s deve ser 1, 2 ou 3, recebido: '%s'.", campo, valor)})
		} else if !optante {
			sufixo := ""
			if campo == "regApTribSN" {
				sufixo = " (regra E0162 da NFS-e)"
			}
			*erros = append(*erros, ocorrencia{codigo: codigo, campo: campo, detalhe: fmt.Sprintf("O %s não pode ser informado com opSimpNac=%d (não optante ou MEI)%s.", campo, opSimpNac, sufixo)})
		}
		return
	}
	if optante {
		*erros = append(*erros, ocorrencia{codigo: codigo, campo: campo, detalhe: fmt.Sprintf("O %s é obrigatório com opSimpNac=%d (%s).", campo, opSimpNac, regraObrigatorio)})
	}
}

func (s *Servico) validarQuantidadeItens(op OperacaoEntrada, doc *catalogo.TipoDFeCalculoSimples, erros *errosGlobais) {
	if doc.MaximoItens == nil || len(op.Itens) <= *doc.MaximoItens {
		return
	}
	maximo := *doc.MaximoItens
	desc := "no máximo " + strconv.Itoa(maximo) + " itens"
	if maximo == 1 {
		desc = "exatamente 1 item"
	}
	*erros = append(*erros, ocorrencia{codigo: 34, campo: "itens", detalhe: fmt.Sprintf("O documento %s admite %s, recebidos %d.", strings.TrimSpace(op.TpDoc), desc, len(op.Itens))})
}

func erroForaDoEscopo(vocab string, op OperacaoEntrada, crt, tpRegime, opSimpNac, regApIBSCBSSN *int, data string) errosGlobais {
	if vocab == "NFSE" {
		campo := "opSimpNac"
		var motivo string
		if opSimpNac != nil {
			switch *opSimpNac {
			case 1:
				motivo = "prestador não optante pelo Simples Nacional (opSimpNac=1)"
			case 2:
				motivo = "MEI (opSimpNac=2) está fora do cálculo do IBS e da CBS pelo Simples Nacional"
			default:
				valor := 0
				if regApIBSCBSSN != nil {
					valor = *regApIBSCBSSN
				}
				motivo = fmt.Sprintf("não há enquadramento vigente na data '%s' para opSimpNac=%d e regApIBSCBSSN=%d", data, *opSimpNac, valor)
			}
		}
		return errosGlobais{{codigo: 19, campo: campo, detalhe: "Operação fora do escopo do cálculo do Simples Nacional: " + motivo + "."}}
	}
	campo := "CRT"
	var motivo string
	if crt != nil && *crt == 4 {
		motivo = "MEI (CRT=4) está fora do Evento de Tributação do Simples Nacional"
	} else if crt != nil && *crt == 3 && tpRegime == nil {
		motivo = "CRT=3 sem tpRegimeIBSCBS=2 (regime normal puro) não é Simples Nacional"
	} else {
		descr := ""
		if crt != nil {
			if tpRegime == nil {
				descr = fmt.Sprintf("CRT=%d", *crt)
			} else {
				descr = fmt.Sprintf("CRT=%d, tpRegimeIBSCBS=%d", *crt, *tpRegime)
			}
		}
		motivo = fmt.Sprintf("não há enquadramento vigente na data '%s' para %s", data, descr)
	}
	return errosGlobais{{codigo: 19, campo: campo, detalhe: "Operação fora do escopo do cálculo do Simples Nacional: " + motivo + "."}}
}

func (s *Servico) fatorCompraGov(ctx context.Context, tpEnteGov *int, data string) (*tributo.Decimal, *ocorrencia) {
	if tpEnteGov == nil || *tpEnteGov == 1 {
		return nil, nil
	}
	tr, err := s.Catalogo.BuscarFatorTransicaoCompraGovSimples(ctx, data)
	if err != nil {
		o := ocorrencia{codigo: 25, campo: "tpEnteGov", detalhe: fmt.Sprintf("Não há parametrização de transição de compra governamental vigente para a data '%s'.", data)}
		return nil, &o
	}
	d, err := tributo.Parse(strings.TrimSpace(tr.Fator))
	if err != nil {
		return nil, nil
	}
	return &d, nil
}

func avisosOperacao(vocab string, regimeAp catalogo.RegimeApuracaoSimples, op OperacaoEntrada, crt, tpRegime, opSimpNac, regApIBSCBSSN, regApTribSN *int, linha *linhaAliquotas) []string {
	avisos := make([]string, 0)
	if linha != nil {
		if regimeAp.GeraIBS == linha.impedimento {
			desc := ""
			if vocab == "NFSE" {
				a, b := 0, 0
				if opSimpNac != nil {
					a = *opSimpNac
				}
				if regApIBSCBSSN != nil {
					b = *regApIBSCBSSN
				}
				desc = fmt.Sprintf("opSimpNac=%d, regApIBSCBSSN=%d", a, b)
			} else if tpRegime == nil {
				c := 0
				if crt != nil {
					c = *crt
				}
				desc = fmt.Sprintf("CRT=%d", c)
			} else {
				c := 0
				if crt != nil {
					c = *crt
				}
				desc = fmt.Sprintf("CRT=%d, tpRegimeIBSCBS=%d", c, *tpRegime)
			}
			avisos = append(avisos, fmt.Sprintf("Regime de apuração %s (%s) diverge do indicador de impedimento por sublimite da linha de alíquotas (%s)",
				regimeAp.Codigo, desc, strconv.FormatBool(linha.impedimento)))
		}
	}
	if vocab == "NFSE" && regApIBSCBSSN != nil && *regApIBSCBSSN == 2 && regApTribSN != nil && *regApTribSN == 1 {
		avisos = append(avisos, "regApIBSCBSSN 2 (excesso de sublimite) com regApTribSN 1: incoerente — quem excede o sublimite tem o ISS fora do Simples Nacional")
	}
	return avisos
}

// ─── Processamento por item ──────────────────────────────────────────────────

type contextoItens struct {
	classico         bool
	data             string
	tpDoc            int64
	doc              *catalogo.TipoDFeCalculoSimples
	regime           catalogo.RegimeApuracaoSimples
	vocabRegime      string
	vocabTipoReceita string
	tpEnteGov        *int
	fatorTransicao   *tributo.Decimal
	siglaDfe         string
	permiteNcmZero   bool
	admiteIS         bool
	normalizarCAtiv  bool
	casasAliquota    *int
	linha            *linhaAliquotas
	situacoes        []catalogo.SituacaoISSParAliquotaSimples
	fatosOperacao    map[string]int
}

func (s *Servico) processarItem(ctx context.Context, c *contextoItens, index int, item ItemEntrada, resOut **ResolucaoItemOut, avisosOp *[]string) ObjetoOut {
	col := novoColetor(index)
	numero := index + 1
	if item.Numero != nil {
		numero = *item.Numero
	} else {
		col.adicionarErro(10, "numero", "O número do item é obrigatório.")
	}

	// Prioridade máxima: cClassTrib sem tratamento implementado.
	if strings.TrimSpace(item.CClassTrib) != "" {
		naoImpl, _ := s.Catalogo.ClassificacaoTributariaSimplesNaoImplementada(ctx, strings.TrimSpace(item.CClassTrib), c.data)
		if naoImpl {
			codigo := strings.TrimSpace(item.CClassTrib)
			col.adicionarNaoImplementado(27, "cClassTrib", fmt.Sprintf("A classificação tributária '%s' ainda não possui tratamento implementado no cálculo do Simples Nacional na data '%s'. Essa funcionalidade está prevista no roadmap e será disponibilizada em versão futura.", codigo, c.data))
			if resOut != nil && !c.classico {
				*resOut = &ResolucaoItemOut{
					Numero:  item.Numero,
					CAtivSN: cAtivPtr(normalizarCAtivSN(item.CAtivSN, c.normalizarCAtiv)),
					Motivo:  "ITEM_NAO_IMPLEMENTADO",
					Avisos:  []string{},
				}
			}
			return ObjetoOut{NObj: numero, EstadoItem: col.estado, Erros: col.detalhes(col.baseURL)}
		}
	}

	ncm := item.NCM
	if c.permiteNcmZero && (ncm == "00" || ncm == "00000000") {
		ncm = ""
	}
	baseCalculo, baseOK := validarValorMonetario(item.BaseCalculo, "baseCalculo", 1, 2, col)

	estruturaNomenclaturaValida := true
	if strings.TrimSpace(ncm) != "" && strings.TrimSpace(item.NBS) != "" {
		col.adicionarErro(41, "ncm", "Não é permitido informar NCM e NBS simultaneamente para um item")
		estruturaNomenclaturaValida = false
	} else {
		if strings.TrimSpace(ncm) != "" {
			if len(ncm) != 8 || !somenteDigitosASCII(ncm) {
				col.adicionarErro(51, "ncm", "O NCM deve conter exclusivamente 8 dígitos ASCII, sem espaços ou símbolos.")
				estruturaNomenclaturaValida = false
			} else if _, err := s.Catalogo.ConsultarNCM(ctx, ncm, c.data); err != nil {
				col.adicionarErro(49, "ncm", fmt.Sprintf("NCM de código %s não encontrada para a data %s", ncm, c.data))
				estruturaNomenclaturaValida = false
			}
		} else if strings.TrimSpace(item.NBS) != "" {
			if len(item.NBS) != 9 || !somenteDigitosASCII(item.NBS) {
				col.adicionarErro(51, "nbs", "O NBS deve conter exclusivamente 9 dígitos ASCII, sem espaços ou símbolos.")
				estruturaNomenclaturaValida = false
			} else if _, err := s.Catalogo.ConsultarNBS(ctx, item.NBS, c.data); err != nil {
				col.adicionarErro(50, "nbs", fmt.Sprintf("NBS de código %s não encontrada para a data %s", item.NBS, c.data))
				estruturaNomenclaturaValida = false
			}
		}
	}
	_ = estruturaNomenclaturaValida

	var valorIS *tributo.Decimal
	if c.admiteIS {
		if d, ok := validarValorMonetario(item.ValorImpostoSeletivo, "valorImpostoSeletivo", 3, 3, col); ok {
			valorIS = &d
		}
	} else if strings.TrimSpace(item.ValorImpostoSeletivo) != "" {
		if d, ok := validarValorMonetarioSemObrigatorio(item.ValorImpostoSeletivo, "valorImpostoSeletivo", 3, col); ok {
			if d.Sinal() != 0 {
				col.adicionarErro(35, "valorImpostoSeletivo", fmt.Sprintf("O documento não tem Imposto Seletivo: o valor deve ser zero ou não ser informado, recebido: '%s'.", item.ValorImpostoSeletivo))
			}
		}
	}

	classTrib := strings.TrimSpace(item.CClassTrib)
	var tipoReceita *catalogo.TipoReceitaBrutaSimples
	var classificacao *catalogo.ClassificacaoTributariaSimples
	if classTrib == "" {
		col.adicionarErro(20, "cClassTrib", "O código de classificação tributária (cClassTrib) é obrigatório e não foi informado.")
	} else {
		cl, err := s.Catalogo.ConsultarClassificacaoTributariaSimples(ctx, classTrib, c.data)
		if err != nil {
			col.adicionarErro(21, "cClassTrib", fmt.Sprintf("O cClassTrib '%s' não existe ou não está vigente na data '%s': o tpRBSN não pôde ser determinado.", classTrib, c.data))
		} else {
			classificacao = &cl
			vinculada, _ := s.Catalogo.ClassificacaoTributariaSimplesVinculadaAoTipoDFe(ctx, classTrib, c.tpDoc, c.data)
			if !vinculada {
				col.adicionarErro(22, "cClassTrib", fmt.Sprintf("O cClassTrib '%s' não é admissível para o tipo de documento fiscal %d.", classTrib, c.tpDoc))
			} else {
				tr, err := s.Catalogo.BuscarTipoReceitaBrutaSimples(ctx, cl.TpRBSN, c.vocabTipoReceita, c.data)
				if err != nil {
					col.adicionarErro(26, "cClassTrib", fmt.Sprintf("Não há parametrização de efeito vigente para o tipo de receita bruta tpRBSN=%d na data '%s'.", cl.TpRBSN, c.data))
				} else {
					tipoReceita = &tr
				}
			}
		}
	}
	_ = classificacao

	calculaTributos := c.regime.CalculaTributos
	atividade := atividadeItem{}
	var pIBS, pCBS *tributo.Decimal
	var resolucao *ResolucaoItemOut
	var avisosItem []string

	if calculaTributos {
		atividade = s.validarCAtivSN(ctx, c, item.CAtivSN, tipoReceita, col)
		if !c.classico {
			resolucao = &ResolucaoItemOut{
				Numero:  item.Numero,
				CAtivSN: cAtivPtr(atividade.codigo),
				Motivo:  "ATIVIDADE_DESCONHECIDA",
				Avisos:  []string{},
			}
		}
		cbsExigida := atividade.valida() && tipoReceita != nil && tipoReceita.ExigeAliquota
		ibsExigida := cbsExigida && c.regime.GeraIBS

		if c.classico {
			pCBS = validarAliquotaItem(item.PCBSSN, cbsExigida, "pCBSSN", 4, 5, col)
			pIBS = validarAliquotaItem(item.PIBSSN, ibsExigida, "pIBSSN", 6, 7, col)
		} else if resolucao != nil {
			resolucao, pIBS, pCBS, avisosItem = s.resolverAliquotasNaoAssistido(ctx, c, index, item, atividade, linha(c), cbsExigida, ibsExigida, col)
		}
		if avisosItem != nil && resolucao != nil {
			resolucao.Avisos = avisosItem
		}
	}

	if col.temErros() {
		if resOut != nil {
			*resOut = resolucao
		}
		return ObjetoOut{NObj: numero, EstadoItem: col.estado, Erros: col.detalhes(col.baseURL)}
	}

	var motivoNaoCalculo *MotivoEstadoOut
	if calculaTributos {
		switch {
		case atividade.codigo == "":
			motivoNaoCalculo = &MotivoEstadoOut{
				Codigo:    "CATIVSN_AUSENTE",
				Descricao: "O código de atividade do Simples Nacional (cAtivSN) não foi informado; sem ele o IBS e a CBS do item não são calculados (NT 2026.005, §5.3.3).",
			}
		case atividade.atividade == nil:
			motivoNaoCalculo = &MotivoEstadoOut{
				Codigo:    "CATIVSN_DESCONHECIDO",
				Descricao: fmt.Sprintf("O código de atividade '%s' não existe ou não está vigente na data do fato gerador; o IBS e a CBS do item não são calculados.", atividade.codigo),
			}
		case !atividade.admissivel:
			sigla := c.siglaDfe
			if sigla == "" {
				sigla = "informado"
			}
			motivoNaoCalculo = &MotivoEstadoOut{
				Codigo:    "CATIVSN_INADMISSIVEL_NO_DOCUMENTO",
				Descricao: fmt.Sprintf("A atividade '%s' não é admitida no tipo de documento %s (tpDoc %d); o IBS e a CBS do item não são calculados.", atividade.codigo, sigla, c.tpDoc),
			}
		}
	}

	if resOut != nil {
		if resolucao == nil {
			resolucao = &ResolucaoItemOut{
				Numero:  item.Numero,
				CAtivSN: cAtivPtr(normalizarCAtivSN(item.CAtivSN, c.normalizarCAtiv)),
				Motivo:  "ATIVIDADE_DESCONHECIDA",
				Avisos:  []string{},
			}
		}
		*resOut = resolucao
	}

	if c.classico && valorIS == nil && c.admiteIS && !col.temErros() {
		// valorIS já foi validado; nil só ocorre quando não informado (erro).
	}
	insumo := insumoCalculo{
		regime:           c.regime,
		tipoReceita:      *tipoReceita,
		motivoNaoCalculo: motivoNaoCalculo,
		aliquotas:        parAliquotas{pIBS: pIBS, pCBS: pCBS},
		tpEnteGov:        c.tpEnteGov,
		fatorTransicao:   c.fatorTransicao,
		casasAliquota:    c.casasAliquota,
	}
	if baseOK {
		insumo.baseCalculo = &baseCalculo
	}
	insumo.valorIS = valorIS
	calc := calcularItem(insumo)
	return ObjetoOut{
		NObj:         numero,
		EstadoItem:   calc.estado,
		MotivoEstado: calc.motivo,
		TribCalc:     calc.tributos,
	}
}

func validarValorMonetarioSemObrigatorio(valor, campo string, codigo int, col *coletorItem) (tributo.Decimal, bool) {
	texto := strings.TrimSpace(valor)
	if formatoValor(texto) {
		d, err := tributo.Parse(texto)
		if err == nil {
			return d, true
		}
	}
	if strings.HasPrefix(texto, "-") && formatoValor(texto[1:]) {
		col.adicionarErro(codigo, campo, "O valor não pode ser negativo, recebido: '"+valor+"'.")
	} else {
		col.adicionarErro(codigo, campo, "O valor não é um número decimal válido, recebido: '"+valor+"'. Informe até 13 dígitos inteiros e até 2 casas decimais, sem notação científica (ex.: 1000.00).")
	}
	return tributo.Decimal{}, false
}

func (s *Servico) validarCAtivSN(ctx context.Context, c *contextoItens, cAtivSN string, tipoReceita *catalogo.TipoReceitaBrutaSimples, col *coletorItem) atividadeItem {
	codigo := normalizarCAtivSN(cAtivSN, c.normalizarCAtiv)
	if codigo == "" {
		return atividadeItem{}
	}
	atv, err := s.Catalogo.ConsultarAtividadeSimplesNacional(ctx, codigo, c.data)
	if err != nil {
		return atividadeItem{codigo: codigo}
	}
	vinculada, _ := s.Catalogo.AtividadeSimplesVinculadaAoTipoDFe(ctx, atv.ID, c.tpDoc, c.data)
	if !vinculada {
		return atividadeItem{codigo: codigo, atividade: &atv, admissivel: false}
	}
	if atv.NaoTributavel && tipoReceita != nil && tipoReceita.VedadoNaoTributavel {
		col.adicionarErro(23, "cAtivSN", fmt.Sprintf("O código de atividade '%s' (Operações não Tributáveis) é incompatível com cClassTrib de tpRBSN=%d.", codigo, tipoReceita.Codigo))
	}
	return atividadeItem{codigo: codigo, atividade: &atv, admissivel: true}
}

func (s *Servico) resolverAliquotasNaoAssistido(ctx context.Context, c *contextoItens, index int, item ItemEntrada, atividade atividadeItem, linha *linhaAliquotas, cbsExigida, ibsExigida bool, col *coletorItem) (*ResolucaoItemOut, *tributo.Decimal, *tributo.Decimal, []string) {
	avisos := make([]string, 0)
	codigoAtiv := cAtivPtr(atividade.codigo)
	if atividade.atividade == nil {
		return &ResolucaoItemOut{
			Numero:  item.Numero,
			CAtivSN: codigoAtiv,
			Motivo:  "ATIVIDADE_DESCONHECIDA",
			Avisos:  avisos,
		}, nil, nil, avisos
	}
	fatos := map[string]int{}
	for k, v := range c.fatosOperacao {
		fatos[k] = v
	}
	if atividade.admissivel {
		issAvisos, campos := avaliarCamposISS(c.vocabRegime, atividade, item, col)
		avisos = append(avisos, issAvisos...)
		if campos.tribISSQN != nil {
			fatos["tribISSQN"] = *campos.tribISSQN
		}
		if campos.tpRetISSQN != nil {
			fatos["tpRetISSQN"] = *campos.tpRetISSQN
		}
		if campos.tpBM != nil {
			fatos["tpBM"] = *campos.tpBM
		}
	}
	escolha := escolherPar(atividade, linha, fatos, c.situacoes)
	if escolha.motivo == "FATOR_R_AUSENTE" {
		col.adicionarErroPointer(40, "#/aliquotasEfetivas/fatorR",
			fmt.Sprintf("O fatorR é exigido: a atividade %s é sujeita ao fator \"r\" (Anexo III ou V).", atividade.codigo))
	}
	if escolha.parSemRedistribuicaoAusente {
		anexo := ""
		if escolha.anexo != nil {
			anexo = *escolha.anexo
		}
		avisos = append(avisos, avisoParSemRedistribuicaoAusente(anexo))
	}
	var pIBS, pCBS *tributo.Decimal
	var textoIBS, textoCBS *string
	if escolha.par != nil {
		pIBS = escolha.par.valores.pIBS
		pCBS = escolha.par.valores.pCBS
		if escolha.par.temIBS {
			t := escolha.par.textoIBS
			textoIBS = &t
		}
		if escolha.par.temCBS {
			t := escolha.par.textoCBS
			textoCBS = &t
		}
	}
	if escolha.caminhoPar != "" {
		if cbsExigida && pCBS == nil {
			col.adicionarErroPointer(4, "#/aliquotasEfetivas/"+escolha.caminhoPar+"/pCBSSN", detalheExigenciaAliquota("pCBSSN", escolha))
		}
		if ibsExigida && pIBS == nil {
			col.adicionarErroPointer(6, "#/aliquotasEfetivas/"+escolha.caminhoPar+"/pIBSSN", detalheExigenciaAliquota("pIBSSN", escolha))
		}
	}
	regra := escolha.regra
	tipo := escolha.tipoAliquota
	motivo := escolha.motivo
	return &ResolucaoItemOut{
		Numero:        item.Numero,
		CAtivSN:       codigoAtiv,
		AnexoAplicado: escolha.anexo,
		TipoAliquota:  tipo,
		RegraAliquota: regra,
		PIBSSN:        textoIBS,
		PCBSSN:        textoCBS,
		Motivo:        motivo,
		Avisos:        avisos,
	}, pIBS, pCBS, avisos
}

func detalheExigenciaAliquota(campo string, escolha escolhaPar) string {
	anexo := ""
	if escolha.anexo != nil {
		anexo = *escolha.anexo
	}
	if escolha.tipoAliquota != nil && *escolha.tipoAliquota == "PAR_UNICO" {
		return fmt.Sprintf("A alíquota %s do anexo %s é exigida para o cálculo do item e não está na linha de alíquotas.", campo, anexo)
	}
	par := "com"
	if escolha.tipoAliquota != nil && *escolha.tipoAliquota == "SEM_REDISTRIBUICAO" && !escolha.parSemRedistribuicaoAusente {
		par = "sem"
	}
	regra := ""
	if escolha.regra != nil {
		regra = *escolha.regra
	}
	return fmt.Sprintf("A alíquota %s do anexo %s (par %s redistribuição do ISS, regra %s) é exigida para o cálculo do item e não está na linha de alíquotas.", campo, anexo, par, regra)
}

type camposISS struct {
	tribISSQN  *int
	tpRetISSQN *int
	tpBM       *int
}

func avaliarCamposISS(vocab string, atividade atividadeItem, item ItemEntrada, col *coletorItem) ([]string, camposISS) {
	avisos := make([]string, 0)
	if atividade.atividade == nil {
		return avisos, camposISS{}
	}
	tribInformado := strings.TrimSpace(item.TribISSQN) != ""
	retInformado := strings.TrimSpace(item.TpRetISSQN) != ""
	bmInformado := strings.TrimSpace(item.TpBM) != ""
	if vocab != "NFSE" {
		var desconsiderados []string
		if tribInformado {
			desconsiderados = append(desconsiderados, "tribISSQN")
		}
		if retInformado {
			desconsiderados = append(desconsiderados, "tpRetISSQN")
		}
		if bmInformado {
			desconsiderados = append(desconsiderados, "tpBM")
		}
		if len(desconsiderados) > 0 {
			avisos = append(avisos, strings.Join(desconsiderados, ", ")+" desconsiderado(s): os campos do ISS só valem na NFS-e.")
		}
		return avisos, camposISS{}
	}
	issNoSimples := atividade.atividade.ISSNoSimples
	cAtivSN := atividade.atividade.CativSN
	var campos camposISS
	// tribISSQN
	if tribInformado {
		v := inteiroOpcional(item.TribISSQN)
		if v == nil || *v < 1 || *v > 4 {
			col.adicionarErro(36, "tribISSQN", fmt.Sprintf("A tributação do ISSQN (tribISSQN) deve ser 1, 2, 3 ou 4, recebido: '%s'.", item.TribISSQN))
		} else {
			campos.tribISSQN = v
		}
	} else if issNoSimples {
		col.adicionarErro(36, "tribISSQN", fmt.Sprintf("A tributação do ISSQN (tribISSQN) é obrigatória para a atividade %s, que tem ISS no Simples Nacional.", cAtivSN))
	}
	// tpRetISSQN
	if retInformado && campos.tribISSQN != nil && *campos.tribISSQN != 1 {
		avisos = append(avisos, fmt.Sprintf("tpRetISSQN desconsiderado: não há retenção do ISS com tribISSQN %d (a NFS-e recusaria a combinação: regra E0580).", *campos.tribISSQN))
	} else if retInformado {
		v := inteiroOpcional(item.TpRetISSQN)
		if v == nil || *v < 1 || *v > 3 {
			col.adicionarErro(37, "tpRetISSQN", fmt.Sprintf("O tipo de retenção do ISSQN (tpRetISSQN) deve ser 1, 2 ou 3, recebido: '%s'.", item.TpRetISSQN))
		} else {
			campos.tpRetISSQN = v
		}
	} else if issNoSimples && campos.tribISSQN != nil && *campos.tribISSQN == 1 {
		col.adicionarErro(37, "tpRetISSQN", fmt.Sprintf("O tipo de retenção do ISSQN (tpRetISSQN) é obrigatório com tribISSQN = 1 na atividade %s, que tem ISS no Simples Nacional.", cAtivSN))
	}
	// tpBM
	if bmInformado && !atividade.atividade.AdmiteBeneficioMunicipal {
		avisos = append(avisos, fmt.Sprintf("tpBM desconsiderado: a atividade %s não admite benefício municipal do ISS (regra E0536 da NFS-e: só os subitens 7.02 e 7.05, atividades 12 e 13).", cAtivSN))
	} else if bmInformado {
		v := inteiroOpcional(item.TpBM)
		if v == nil || *v < 1 || *v > 4 {
			col.adicionarErro(38, "tpBM", fmt.Sprintf("O tipo de benefício municipal (tpBM) deve ser 1, 2, 3 ou 4, recebido: '%s'.", item.TpBM))
		} else {
			campos.tpBM = v
		}
	}
	if campos.tpBM != nil && *campos.tpBM == 1 && campos.tpRetISSQN != nil && (*campos.tpRetISSQN == 2 || *campos.tpRetISSQN == 3) {
		avisos = append(avisos, fmt.Sprintf("tpBM 1 (isenção) com tpRetISSQN %d: combinação recusada pela NFS-e (regra E0594); vale a isenção municipal (par sem redistribuição).", *campos.tpRetISSQN))
	}
	return avisos, campos
}

func normalizarCAtivSN(valor string, completarZero bool) string {
	texto := strings.TrimSpace(valor)
	if texto == "" {
		return ""
	}
	if completarZero && len(texto) == 1 && texto[0] >= '0' && texto[0] <= '9' {
		return "0" + texto
	}
	return texto
}

func cAtivPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func ptrInt(v int) *int { return &v }

func mustAtoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

// linha devolve a linha de alíquotas do contexto.
func linha(c *contextoItens) *linhaAliquotas { return c.linha }
