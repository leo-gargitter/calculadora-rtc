// Package api registra as rotas HTTP compatíveis com os serviços Java e traduz
// requisições para o contrato regime.Regime, sem regra de negócio nos handlers.
package api

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/leo-gargitter/calculadora-rtc/internal/api/erros"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/middleware"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/versao"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

// Opcoes reúne os regimes plugados e o serviço que está subindo.
type Opcoes struct {
	Servico              string
	Regular              regime.Regime
	Simples              regime.Regime
	CatalogoVersao       string
	CatalogoDescricao    string
	CatalogoData         string
	ConsultaVersaoRemota func(context.Context) (*versao.Dados, error)
	Logger               *slog.Logger
}

// API adapta os regimes ao contrato HTTP.
type API struct {
	op Opcoes
}

// Novo cria a fachada HTTP com os regimes informados.
func Novo(op Opcoes) *API {
	return &API{op: op}
}

// Registrar publica as rotas do serviço informado no Echo.
func Registrar(e *echo.Echo, op Opcoes) {
	Novo(op).Registrar(e)
}

// Registrar publica as rotas habilitadas para o serviço configurado.
func (a *API) Registrar(e *echo.Echo) {
	if e == nil {
		return
	}
	for _, r := range rotas() {
		if !a.habilitada(r) {
			continue
		}
		handler := a.handler(r)
		caminho := caminhoEcho(r.Caminho)
		switch r.Metodo {
		case http.MethodGet:
			e.GET(caminho, handler)
		case http.MethodPost:
			e.POST(caminho, handler)
		}
	}
}

func caminhoEcho(caminho string) string {
	var b strings.Builder
	for i := 0; i < len(caminho); i++ {
		if caminho[i] == '{' {
			fim := strings.IndexByte(caminho[i:], '}')
			if fim > 0 {
				b.WriteByte(':')
				b.WriteString(caminho[i+1 : i+fim])
				i += fim
				continue
			}
		}
		b.WriteByte(caminho[i])
	}
	return b.String()
}

func (a *API) habilitada(r rota) bool {
	servico := strings.TrimSpace(a.op.Servico)
	if servico == "" || servico == "rtc" {
		return true
	}
	alvo := strings.TrimPrefix(servico, "rtc-")
	for _, nome := range r.Regimes {
		if nome == alvo {
			return true
		}
	}
	return false
}

func (a *API) handler(r rota) echo.HandlerFunc {
	switch r.Operacao {
	case "consultarErroRegular", "consultarErroSimples":
		return a.consultarErro
	case "consultarVersao":
		return a.consultarVersao
	case "consultarVersaoStatus":
		return a.consultarVersaoStatus
	default:
		regimeNome := ""
		if len(r.Regimes) > 0 {
			regimeNome = r.Regimes[0]
		}
		return a.executarRegime(regimeNome, r.Operacao)
	}
}

func (a *API) executarRegime(nome, operacao string) echo.HandlerFunc {
	return func(c echo.Context) error {
		executor := a.regime(nome)
		if executor == nil {
			falha := erros.NovaFalha(prefisso(nome) + "-090")
			return responderFalha(c, falha)
		}

		requisicao, err := montarRequisicao(c, operacao)
		if err != nil {
			return c.JSON(http.StatusBadRequest, middleware.ErroResposta{
				Codigo:   "HTTP-400",
				Mensagem: "corpo da requisição inválido",
			})
		}

		resultado, err := executor.Calcular(c.Request().Context(), requisicao)
		if err != nil {
			return responderFalha(c, falhaDe(err, nome))
		}
		for chave, valor := range resultado.Cabecalhos {
			c.Response().Header().Set(chave, valor)
		}
		status := resultado.Status
		if status == 0 {
			status = http.StatusOK
		}
		if len(resultado.Corpo) == 0 {
			return c.NoContent(status)
		}
		tipo := resultado.TipoConteudo
		if tipo == "" {
			tipo = echo.MIMEApplicationJSON
		}
		return c.Blob(status, tipo, resultado.Corpo)
	}
}

func (a *API) regime(nome string) regime.Regime {
	switch nome {
	case regimeRegular:
		return a.op.Regular
	case regimeSimples:
		return a.op.Simples
	default:
		return nil
	}
}

func montarRequisicao(c echo.Context, operacao string) (regime.Requisicao, error) {
	parametros := make(map[string]string)
	for chave, valores := range c.QueryParams() {
		if len(valores) > 0 {
			parametros[chave] = strings.Join(valores, ",")
		}
	}
	nomes := c.ParamNames()
	valores := c.ParamValues()
	for i, nome := range nomes {
		if i < len(valores) {
			parametros[nome] = valores[i]
		}
	}

	var corpo []byte
	if c.Request().Body != nil {
		lidos, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return regime.Requisicao{}, err
		}
		corpo = lidos
	}

	cabecalhos := map[string]string{}
	if tipo := c.Request().Header.Get(echo.HeaderContentType); tipo != "" {
		cabecalhos[echo.HeaderContentType] = tipo
	}
	if id := middleware.IDRequisicao(c); id != "" {
		cabecalhos[middleware.HeaderRequestID] = id
	}

	return regime.Requisicao{
		Operacao:     operacao,
		Parametros:   parametros,
		Corpo:        corpo,
		TipoConteudo: c.Request().Header.Get(echo.HeaderContentType),
		Cabecalhos:   cabecalhos,
	}, nil
}

func responderFalha(c echo.Context, falha erros.Falha) error {
	status := falha.Status
	if status == 0 {
		status = http.StatusUnprocessableEntity
	}
	return c.JSON(status, middleware.ErroResposta{
		Codigo:   falha.Codigo,
		Mensagem: falha.Mensagem,
		Detalhes: falha.Detalhes,
	})
}

type erroEstruturado interface {
	error
	CodigoErro() string
	MensagemErro() string
	DetalhesErro() []string
	StatusHTTP() int
}

func falhaDe(err error, nome string) erros.Falha {
	var falha erros.Falha
	if errors.As(err, &falha) {
		return falha
	}
	var pontFalha *erros.Falha
	if errors.As(err, &pontFalha) && pontFalha != nil {
		return *pontFalha
	}
	var estruturado erroEstruturado
	if errors.As(err, &estruturado) {
		status := estruturado.StatusHTTP()
		if status == 0 {
			status = http.StatusInternalServerError
		}
		return erros.Falha{
			Codigo:   estruturado.CodigoErro(),
			Status:   status,
			Mensagem: estruturado.MensagemErro(),
			Detalhes: estruturado.DetalhesErro(),
		}
	}
	return erros.NovaFalha(prefisso(nome) + "-099")
}

func prefisso(nome string) string {
	if nome == regimeSimples {
		return "SIMPLES"
	}
	return "REG"
}

func (a *API) consultarErro(c echo.Context) error {
	codigo := strings.TrimSpace(c.QueryParam("codigo"))
	if codigo == "" {
		return c.JSON(http.StatusBadRequest, middleware.ErroResposta{
			Codigo:   "HTTP-400",
			Mensagem: "parâmetro obrigatório: codigo",
		})
	}
	descricao, ok := erros.Buscar(codigo)
	if !ok {
		return c.JSON(http.StatusNotFound, middleware.ErroResposta{
			Codigo:   "HTTP-404",
			Mensagem: "código de erro não encontrado",
		})
	}
	return c.JSON(http.StatusOK, descricao)
}

type respostaVersao struct {
	VersaoApp         string `json:"versaoApp"`
	VersaoDb          string `json:"versaoDb"`
	DescricaoVersaoDb string `json:"descricaoVersaoDb"`
	DataVersaoDb      string `json:"dataVersaoDb"`
	ArquivoDb         string `json:"arquivoDb,omitempty"`
	Ambiente          string `json:"ambiente"`
}

func (a *API) versaoCatalogo() string {
	if strings.TrimSpace(a.op.CatalogoVersao) != "" {
		return a.op.CatalogoVersao
	}
	return versao.CatalogoVersao
}

func (a *API) descricaoCatalogo() string {
	if strings.TrimSpace(a.op.CatalogoDescricao) != "" {
		return a.op.CatalogoDescricao
	}
	return "Catálogo oficial embutido"
}

func (a *API) dataCatalogo() string {
	if texto := strings.TrimSpace(a.op.CatalogoData); texto != "" {
		if len(texto) >= 10 && texto[4] == '-' && texto[7] == '-' {
			return texto[:10]
		}
		return texto
	}
	return versao.DataBuild
}

func (a *API) consultarVersao(c echo.Context) error {
	ambiente := strings.TrimSpace(os.Getenv("RTC_AMBIENTE"))
	if ambiente == "" {
		ambiente = "online"
	}
	return c.JSON(http.StatusOK, respostaVersao{
		VersaoApp:         versao.Version,
		VersaoDb:          a.versaoCatalogo(),
		DescricaoVersaoDb: a.descricaoCatalogo(),
		DataVersaoDb:      a.dataCatalogo(),
		ArquivoDb:         "calculadora-pro.db",
		Ambiente:          ambiente,
	})
}

func (a *API) consultarVersaoStatus(c echo.Context) error {
	local := versao.Dados{
		VersaoApp:    versao.Version,
		VersaoDB:     a.versaoCatalogo(),
		DataVersaoDB: a.dataCatalogo(),
	}
	var remota *versao.Dados
	if a.op.ConsultaVersaoRemota != nil {
		dados, err := a.op.ConsultaVersaoRemota(c.Request().Context())
		if err != nil {
			if a.op.Logger != nil {
				a.op.Logger.Warn("versao_remota_indisponivel", slog.String("erro", err.Error()))
			}
		} else {
			remota = dados
		}
	}
	return c.JSON(http.StatusOK, versao.MontarStatusOffline(local, remota))
}
