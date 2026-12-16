package api

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/versao"
)

type VersaoOutput struct {
	VersaoApp          string `json:"versaoApp"`
	DescricaoVersaoApp string `json:"descricaoVersaoApp"`
	VersaoDb           string `json:"versaoDb"`
	DescricaoVersaoDb  string `json:"descricaoVersaoDb"`
	DataVersaoDb       string `json:"dataVersaoDb"`
	Ambiente           string `json:"ambiente"`
}

type VersaoOfflineOutput struct {
	AplicacaoAtualizada   bool   `json:"aplicacaoAtualizada"`
	DBAtualizada          bool   `json:"dbAtualizada"`
	DataDBAtualizada      bool   `json:"dataDbAtualizada"`
	VersaoAplicacaoLocal  string `json:"versaoAplicacaoLocal"`
	VersaoAplicacaoRemota string `json:"versaoAplicacaoRemota"`
	VersaoDBLocal         string `json:"versaoDbLocal"`
	VersaoDBRemota        string `json:"versaoDbRemota"`
	DataDBLocal           string `json:"dataDbLocal"`
	DataDBRemota          string `json:"dataDbRemota"`
}

func (a *API) responderVersao(c echo.Context, rota Rota) error {
	info := versao.Atual()
	if rota.Caminho == "/versao" {
		return c.JSON(http.StatusOK, VersaoOutput{
			VersaoApp:          info.Version,
			DescricaoVersaoApp: info.Commit,
			VersaoDb:           info.CatalogoVersao,
			DescricaoVersaoDb:  info.CatalogoVersao,
			DataVersaoDb:       info.DataBuild,
			Ambiente:           a.opcoes.Ambiente,
		})
	}
	return c.JSON(http.StatusOK, VersaoOfflineOutput{
		AplicacaoAtualizada:   true,
		DBAtualizada:          true,
		DataDBAtualizada:      true,
		VersaoAplicacaoLocal:  info.Version,
		VersaoAplicacaoRemota: info.Version,
		VersaoDBLocal:         info.CatalogoVersao,
		VersaoDBRemota:        info.CatalogoVersao,
		DataDBLocal:           info.DataBuild,
		DataDBRemota:          info.DataBuild,
	})
}
