package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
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

func TestDiferencialRotasRegularCuradoGoXJava(t *testing.T) {
	dados, err := os.ReadFile(filepath.Join("testdata", "diferencial", "regular_rotas.json"))
	if err != nil {
		t.Fatalf("ler fixture de rotas regular: %v", err)
	}
	var casos []struct {
		Nome       string            `json:"nome"`
		Metodo     string            `json:"metodo"`
		Caminho    string            `json:"caminho"`
		Parametros map[string]string `json:"parametros"`
		Resposta   json.RawMessage   `json:"resposta"`
	}
	if err := json.Unmarshal(dados, &casos); err != nil {
		t.Fatalf("json de rotas regular: %v", err)
	}
	if len(casos) == 0 {
		t.Fatal("nenhum caso de rota regular")
	}
	e := echoTeste(Opcoes{Servico: "rtc-regular"})
	for _, caso := range casos {
		caso := caso
		t.Run(caso.Nome, func(t *testing.T) {
			caminho := caso.Caminho
			if len(caso.Parametros) > 0 {
				valores := url.Values{}
				for chave, valor := range caso.Parametros {
					valores.Set(chave, valor)
				}
				caminho += "?" + valores.Encode()
			}
			rec := requisitar(e, caso.Metodo, caminho, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status=%d corpo=%s", rec.Code, rec.Body.String())
			}
			obtido, esperado := normalizarJSONM9(t, rec.Body.Bytes()), normalizarJSONM9(t, caso.Resposta)
			a, _ := json.Marshal(obtido)
			b, _ := json.Marshal(esperado)
			if !bytes.Equal(a, b) {
				t.Fatalf("divergência em %s\nGo:   %s\nJava: %s", caso.Nome, a, b)
			}
		})
	}
}

func normalizarJSONM9(t *testing.T, dados []byte) any {
	t.Helper()
	var v any
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("json inválido: %v corpo=%s", err, dados)
	}
	return v
}
