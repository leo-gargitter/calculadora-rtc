package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/regular"
)

func TestRotasM9ViaAPI(t *testing.T) {
	cat, err := catalogo.AbrirComOpcoes(context.Background(), catalogo.Opcoes{DirCache: t.TempDir()})
	if err != nil {
		t.Fatalf("abrir catálogo: %v", err)
	}
	defer cat.Close()

	e := echoTeste(Opcoes{Servico: "rtc-regular", Regular: regular.NovoServico(cat)})

	casos := []struct {
		metodo  string
		caminho string
		corpo   string
	}{
		{http.MethodGet, "/api/calculadora/nfse/locais-fornecimento", ""},
		{http.MethodGet, "/api/calculadora/nfse/indicador-operacao?dataOcorrenciaFatoGerador=2026-06-15", ""},
		{http.MethodGet, "/api/calculadora/dados-abertos/ufs", ""},
		{http.MethodGet, "/api/calculadora/dados-abertos/ncm?ncm=24021000&data=2026-06-15", ""},
		{http.MethodGet, "/api/calculadora/dados-abertos/nbs?nbs=115021000&data=2026-06-15", ""},
		{http.MethodGet, "/api/calculadora/dados-abertos/versao", ""},
		{http.MethodGet, "/api/calculadora/xml/generate", ""},
		{http.MethodGet, "/api/calculadora/xml/validate", ""},
		{http.MethodPost, "/api/calculadora/nfse/base-calculo", `{"anoFatoGerador":2026,"valorServico":105,"descontoIncondicional":5}`},
		{http.MethodPost, "/api/calculadora/pedagio", `{"dataHoraEmissao":"2026-06-03T03:00:00-03:00","ufMunicipioOrigem":"AC","codigoMunicipioOrigem":1200013,"cst":"000","cClassTrib":"000002","baseCalculo":200,"trechos":[{"numero":1,"uf":"AC","municipio":1200013,"extensao":10}]}`},
	}
	for _, caso := range casos {
		rec := requisitar(e, caso.metodo, caso.caminho, caso.corpo)
		if rec.Code != http.StatusOK {
			t.Errorf("%s %s -> %d body=%s", caso.metodo, caso.caminho, rec.Code, rec.Body.String())
		}
	}
}
