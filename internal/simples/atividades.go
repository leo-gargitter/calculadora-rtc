package simples

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

var anexosValidos = []string{"I", "II", "III", "IV", "V"}

// AtividadeSimplesOut é o contrato de saída de uma atividade do Simples
// Nacional e seus anexos, compatível com o serviço Java.
type AtividadeSimplesOut struct {
	Codigo                 string   `json:"codigo"`
	Ordem                  int64    `json:"ordem"`
	Descricao              string   `json:"descricao"`
	AnexoSemFatorR         *string  `json:"anexoSemFatorR"`
	AnexoComFatorR         *string  `json:"anexoComFatorR"`
	SujeitaFatorR          bool     `json:"sujeitaFatorR"`
	RotuloAnexo            string   `json:"rotuloAnexo"`
	RotuloCurtoAnexo       string   `json:"rotuloCurtoAnexo"`
	Disponivel             bool     `json:"disponivel"`
	AnexosFaltantes        []string `json:"anexosFaltantes"`
	ModoFatorR             string   `json:"modoFatorR"`
	TpDocsAdmissiveis      []string `json:"tpDocsAdmissiveis"`
	AdmissivelNoDocumento  *bool    `json:"admissivelNoDocumento,omitempty"`
	CompativelComClassTrib *bool    `json:"compativelComClassTrib,omitempty"`
}

type derivacaoAnexos struct {
	disponivel      bool
	anexosFaltantes []string
	modoFatorR      string
}

func derivarAnexos(anexoSem, anexoCom string, configurados map[string]bool) (derivacaoAnexos, error) {
	if anexoCom != "" && anexoSem == "" {
		return derivacaoAnexos{}, fmt.Errorf("atividade inconsistente: anexoComFatorR %q sem anexoSemFatorR", anexoCom)
	}
	possiveis := make([]string, 0, 2)
	for _, anexo := range anexosValidos {
		if anexo == anexoSem || anexo == anexoCom {
			possiveis = append(possiveis, anexo)
		}
	}
	faltantes := make([]string, 0, len(possiveis))
	disponivel := len(possiveis) == 0
	for _, anexo := range possiveis {
		if configurados != nil && !configurados[anexo] {
			faltantes = append(faltantes, anexo)
			continue
		}
		disponivel = true
	}

	modo := "NAO_APLICAVEL"
	if anexoCom != "" {
		configCom := configurados == nil || configurados[anexoCom]
		configSem := configurados == nil || configurados[anexoSem]
		switch {
		case !configCom:
			modo = "INDISPONIVEL"
		case configSem:
			modo = "OPCIONAL"
		default:
			modo = "OBRIGATORIO"
		}
	}
	return derivacaoAnexos{disponivel: disponivel, anexosFaltantes: faltantes, modoFatorR: modo}, nil
}

func erroHTTP(status int, mensagem string) *Erro {
	return &Erro{
		Codigo:     fmt.Sprintf("HTTP-%d", status),
		Mensagem:   mensagem,
		StatusCode: status,
	}
}

func (s *Servico) listarAtividades(ctx context.Context, parametros map[string]string) (regime.Resultado, error) {
	atividades, err := s.montarAtividades(ctx, parametros)
	if err != nil {
		return regime.Resultado{}, err
	}
	return regime.ResultadoJSON(http.StatusOK, atividades)
}

func (s *Servico) buscarAtividade(ctx context.Context, parametros map[string]string) (regime.Resultado, error) {
	atividades, err := s.montarAtividades(ctx, parametros)
	if err != nil {
		return regime.Resultado{}, err
	}
	codigo := strings.TrimSpace(parametros["codigo"])
	for _, atividade := range atividades {
		if atividade.Codigo == codigo {
			return regime.ResultadoJSON(http.StatusOK, atividade)
		}
	}
	return regime.Resultado{Status: http.StatusNotFound}, nil
}

func (s *Servico) montarAtividades(ctx context.Context, parametros map[string]string) ([]AtividadeSimplesOut, error) {
	if s == nil || s.Catalogo == nil {
		return nil, erroHTTP(http.StatusInternalServerError, "catálogo indisponível")
	}
	dataTexto := strings.TrimSpace(parametros["data"])
	if dataTexto == "" {
		return nil, erroHTTP(http.StatusBadRequest, "A data de referência (data) é obrigatória.")
	}
	if validarDataISO(dataTexto) == nil {
		return nil, erroHTTP(http.StatusBadRequest, fmt.Sprintf("Data inválida, recebido: '%s' (esperado YYYY-MM-DD).", parametros["data"]))
	}

	var configurados map[string]bool
	if bruto, presente := parametros["anexos"]; presente {
		configurados = map[string]bool{}
		for _, item := range strings.Split(bruto, ",") {
			if item == "" {
				continue
			}
			if !anexoValido(item) {
				return nil, erroHTTP(http.StatusBadRequest, fmt.Sprintf("Anexo inválido: '%s'. Valores aceitos: %s.", item, strings.Join(anexosValidos, ", ")))
			}
			configurados[item] = true
		}
	}

	tpDoc, err := s.validarTpDocAtividades(ctx, parametros["tpDoc"])
	if err != nil {
		return nil, err
	}
	vedadoNaoTributavel, err := s.resolverVedadoNaoTributavel(ctx, parametros["cClassTrib"], dataTexto)
	if err != nil {
		return nil, err
	}

	atividades, err := s.Catalogo.ListarAtividadesSimplesNacional(ctx, dataTexto)
	if err != nil {
		return nil, erroHTTP(http.StatusInternalServerError, "falha ao consultar atividades")
	}
	vinculos, err := s.Catalogo.ListarVinculosTpDocVigentes(ctx, dataTexto)
	if err != nil {
		return nil, erroHTTP(http.StatusInternalServerError, "falha ao consultar vínculos de atividades")
	}
	tpDocsPorAtividade := map[int64][]int{}
	for _, vinculo := range vinculos {
		tpDocsPorAtividade[vinculo.AtividadeID] = append(tpDocsPorAtividade[vinculo.AtividadeID], vinculo.TpDoc)
	}

	saida := make([]AtividadeSimplesOut, 0, len(atividades))
	for _, atividade := range atividades {
		derivacao, err := derivarAnexos(atividade.AnexoSemFatorR, atividade.AnexoComFatorR, configurados)
		if err != nil {
			return nil, erroHTTP(http.StatusInternalServerError, "atividade inconsistente no catálogo")
		}
		tpDocs := tpDocsPorAtividade[atividade.ID]
		sort.Ints(tpDocs)
		admissiveis := make([]string, 0, len(tpDocs))
		for _, tipo := range tpDocs {
			admissiveis = append(admissiveis, strconv.Itoa(tipo))
		}

		var admissivel *bool
		if tpDoc != "" {
			valor := contemTexto(admissiveis, tpDoc)
			admissivel = &valor
		}
		var compativel *bool
		if vedadoNaoTributavel != nil {
			valor := !(*vedadoNaoTributavel && atividade.NaoTributavel)
			compativel = &valor
		}

		disponivel := derivacao.disponivel
		if admissivel != nil && !*admissivel {
			disponivel = false
		}
		if compativel != nil && !*compativel {
			disponivel = false
		}

		saida = append(saida, AtividadeSimplesOut{
			Codigo:                 atividade.CativSN,
			Ordem:                  atividade.Ordem,
			Descricao:              atividade.Descricao,
			AnexoSemFatorR:         textoOpcional(atividade.AnexoSemFatorR),
			AnexoComFatorR:         textoOpcional(atividade.AnexoComFatorR),
			SujeitaFatorR:          atividade.AnexoComFatorR != "",
			RotuloAnexo:            atividade.Rotulo,
			RotuloCurtoAnexo:       atividade.RotuloCurto,
			Disponivel:             disponivel,
			AnexosFaltantes:        derivacao.anexosFaltantes,
			ModoFatorR:             derivacao.modoFatorR,
			TpDocsAdmissiveis:      admissiveis,
			AdmissivelNoDocumento:  admissivel,
			CompativelComClassTrib: compativel,
		})
	}
	return saida, nil
}

func (s *Servico) validarTpDocAtividades(ctx context.Context, bruto string) (string, error) {
	informado := strings.TrimSpace(bruto)
	if informado == "" {
		return "", nil
	}
	tipo, err := strconv.Atoi(informado)
	if err != nil {
		return "", erroHTTP(http.StatusBadRequest, fmt.Sprintf("Tipo de documento fiscal inválido: '%s'. Informe o valor numérico da coluna TPDF_TIPO da TIPO_DFE (ex.: 55, 65, 91).", informado))
	}
	if tipo < 0 {
		return "", erroHTTP(http.StatusBadRequest, fmt.Sprintf("Tipo de documento fiscal desconhecido: '%s'. Não há linha na TIPO_DFE com TPDF_TIPO correspondente.", informado))
	}
	total, err := s.Catalogo.ContarTiposDfePorTipo(ctx, tipo)
	if err != nil {
		return "", erroHTTP(http.StatusInternalServerError, "falha ao consultar tipos de documento fiscal")
	}
	if total == 0 {
		return "", erroHTTP(http.StatusBadRequest, fmt.Sprintf("Tipo de documento fiscal desconhecido: '%s'. Não há linha na TIPO_DFE com TPDF_TIPO correspondente.", informado))
	}
	return strconv.Itoa(tipo), nil
}

func (s *Servico) resolverVedadoNaoTributavel(ctx context.Context, bruto, data string) (*bool, error) {
	codigo := strings.TrimSpace(bruto)
	if codigo == "" {
		return nil, nil
	}
	classificacao, err := s.Catalogo.ConsultarClassificacaoTributariaSimples(ctx, codigo, data)
	if err != nil {
		return nil, erroHTTP(http.StatusBadRequest, fmt.Sprintf("Código de classificação tributária desconhecido ou fora de vigência: '%s'. Informe um cClassTrib do grupo da CBS vigente na data de referência.", codigo))
	}
	tipoReceita, err := s.Catalogo.BuscarTipoReceitaBrutaSimples(ctx, classificacao.TpRBSN, "", data)
	if err != nil {
		return nil, erroHTTP(http.StatusBadRequest, fmt.Sprintf("Não há parametrização de efeito vigente para o tipo de receita bruta tpRBSN=%d do cClassTrib '%s' na data de referência.", classificacao.TpRBSN, codigo))
	}
	valor := tipoReceita.VedadoNaoTributavel
	return &valor, nil
}

func anexoValido(valor string) bool {
	for _, anexo := range anexosValidos {
		if anexo == valor {
			return true
		}
	}
	return false
}

func textoOpcional(valor string) *string {
	if valor == "" {
		return nil
	}
	return &valor
}

func contemTexto(lista []string, alvo string) bool {
	for _, item := range lista {
		if item == alvo {
			return true
		}
	}
	return false
}
