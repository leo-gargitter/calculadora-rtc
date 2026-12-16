package api

import (
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/leo-gargitter/calculadora-rtc/internal/api/erros"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/middleware"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/versao"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

type Opcoes struct {
	Rotas         []Rota
	RegimeRegular regime.Regime
	RegimeSimples regime.Regime
	Ambiente      string
}

type API struct {
	opcoes Opcoes
}

func Novo(opcoes Opcoes) *API {
	if len(opcoes.Rotas) == 0 {
		opcoes.Rotas = RotasTodas()
	}
	if opcoes.Ambiente == "" {
		opcoes.Ambiente = "Online"
	}
	return &API{opcoes: opcoes}
}

func (a *API) Registrar(e *echo.Echo) {
	if e == nil {
		return
	}
	e.Use(cabecalhosVersao())
	for _, rota := range a.opcoes.Rotas {
		rota := rota
		e.Add(rota.Metodo, "/api"+caminhoEcho(rota.Caminho), func(c echo.Context) error {
			return a.tratar(c, rota)
		})
	}
}

func cabecalhosVersao() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set(middleware.HeaderServiceVersion, versao.Version)
			c.Response().Header().Set(middleware.HeaderCatalogoVersao, versao.CatalogoVersao)
			return next(c)
		}
	}
}

func caminhoEcho(caminho string) string {
	partes := strings.Split(caminho, "/")
	for i, parte := range partes {
		if strings.HasPrefix(parte, "{") && strings.HasSuffix(parte, "}") {
			partes[i] = ":" + strings.TrimSuffix(strings.TrimPrefix(parte, "{"), "}")
		}
	}
	return strings.Join(partes, "/")
}

func (a *API) tratar(c echo.Context, rota Rota) error {
	switch rota.Acao {
	case AcaoCalcular:
		return a.calcular(c, rota)
	case AcaoCatalogoErrosRegular, AcaoCatalogoErrosSimples:
		return a.buscarErro(c, rota)
	case AcaoVersao:
		return a.responderVersao(c, rota)
	default:
		return erros.NovoComStatus("HTTP-501", http.StatusNotImplemented, "operacao nao implementada")
	}
}

func (a *API) calcular(c echo.Context, rota Rota) error {
	reg := a.regimePara(rota.Regime)
	if reg == nil {
		return erros.NovoComStatus("HTTP-501", http.StatusNotImplemented, "operacao nao implementada")
	}
	corpo, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return erros.NovoComStatus("HTTP-400", http.StatusBadRequest, "corpo da requisicao invalido")
	}
	requisicao := regime.Requisicao{
		Operacao:    rota.Operacao,
		Caminho:     rota.Caminho,
		Parametros:  parametros(c),
		Corpo:       corpo,
		ContentType: c.Request().Header.Get(echo.HeaderContentType),
	}
	resultado, err := reg.Calcular(c.Request().Context(), requisicao)
	if err != nil {
		return erros.De(err)
	}
	return escreverResultado(c, resultado)
}

func (a *API) regimePara(nome string) regime.Regime {
	if nome == "simples" {
		return a.opcoes.RegimeSimples
	}
	return a.opcoes.RegimeRegular
}

func parametros(c echo.Context) url.Values {
	valores := make(url.Values)
	for chave, itens := range c.QueryParams() {
		valores[chave] = append([]string(nil), itens...)
	}
	nomes := c.ParamNames()
	itens := c.ParamValues()
	for i, nome := range nomes {
		if i < len(itens) {
			valores[nome] = []string{itens[i]}
		}
	}
	return valores
}

func escreverResultado(c echo.Context, resultado regime.Resultado) error {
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
	tipo := resultado.ContentType
	if tipo == "" {
		tipo = echo.MIMEApplicationJSONCharsetUTF8
	}
	return c.Blob(status, tipo, resultado.Corpo)
}

func (a *API) buscarErro(c echo.Context, rota Rota) error {
	codigo := strings.TrimSpace(c.QueryParam("codigo"))
	if codigo == "" {
		return erros.NovoComStatus("HTTP-400", http.StatusBadRequest, "parametro codigo obrigatorio")
	}
	maiusculo := strings.ToUpper(codigo)
	if rota.Acao == AcaoCatalogoErrosRegular {
		if !strings.HasPrefix(maiusculo, "REG-") {
			return erros.NovoComStatus("HTTP-404", http.StatusNotFound, "codigo de erro nao encontrado")
		}
	} else {
		if strings.HasPrefix(maiusculo, "VSN-") {
			maiusculo = "SIMPLES-" + strings.TrimPrefix(maiusculo, "VSN-")
		}
		if !strings.HasPrefix(maiusculo, "SIMPLES-") {
			return erros.NovoComStatus("HTTP-404", http.StatusNotFound, "codigo de erro nao encontrado")
		}
	}
	descricao, ok := erros.Descrever(maiusculo)
	if !ok {
		return erros.NovoComStatus("HTTP-404", http.StatusNotFound, "codigo de erro nao encontrado")
	}
	return c.JSON(http.StatusOK, descricao)
}
