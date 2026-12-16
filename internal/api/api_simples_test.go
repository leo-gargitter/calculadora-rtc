package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/middleware"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/versao"
	"github.com/leo-gargitter/calculadora-rtc/internal/simples"
)

func echoSimplesTeste(t *testing.T) (*echo.Echo, catalogo.Info) {
	t.Helper()
	return echoSimplesTesteOpcoes(t, nil)
}

func echoSimplesTesteOpcoes(t *testing.T, ajustar func(*Opcoes)) (*echo.Echo, catalogo.Info) {
	t.Helper()
	cat, err := catalogo.AbrirComOpcoes(context.Background(), catalogo.Opcoes{DirCache: t.TempDir()})
	if err != nil {
		t.Fatalf("abrir catálogo: %v", err)
	}
	t.Cleanup(func() { cat.Close() })
	info := cat.Info()
	e := echo.New()
	e.Use(middleware.RequestID(), middleware.Cabecalhos("1.2.3", info.Versao))
	op := Opcoes{
		Servico:           "rtc-simples",
		Simples:           simples.NovoServico(cat),
		CatalogoVersao:    info.Versao,
		CatalogoDescricao: info.Descricao,
		CatalogoData:      info.Data,
	}
	if ajustar != nil {
		ajustar(&op)
	}
	Registrar(e, op)
	return e, info
}

func requisitarSimples(t *testing.T, e *echo.Echo, metodo, caminho, corpo string) (int, http.Header, []byte) {
	t.Helper()
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	if corpo != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec.Code, rec.Header(), rec.Body.Bytes()
}

func normalizarCodigosSimples(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[k] = normalizarCodigosSimples(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = normalizarCodigosSimples(val)
		}
		return out
	case string:
		if strings.HasPrefix(x, "VSN-") {
			return "SIMPLES-" + strings.TrimPrefix(x, "VSN-")
		}
		return x
	default:
		return v
	}
}

func TestDiferencialRotasSimplesCuradoGoXJava(t *testing.T) {
	t.Helper()
	dados, err := os.ReadFile(filepath.Join("testdata", "diferencial", "simples_rotas.json"))
	if err != nil {
		t.Fatalf("ler fixture de rotas simples: %v", err)
	}
	var casos []struct {
		Nome       string            `json:"nome"`
		Metodo     string            `json:"metodo"`
		Caminho    string            `json:"caminho"`
		Parametros map[string]string `json:"parametros"`
		Resposta   json.RawMessage   `json:"resposta"`
	}
	if err := json.Unmarshal(dados, &casos); err != nil {
		t.Fatalf("json de rotas simples: %v", err)
	}
	if len(casos) == 0 {
		t.Fatal("nenhum caso de rota simples")
	}

	remoto := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"versaoApp":"1.7.3-a286b4b3","versaoDb":"V0074","dataVersaoDb":"2026-11-26"}`))
	}))
	t.Cleanup(remoto.Close)
	consulta := versao.NovaConsultaHTTP(remoto.URL)
	e, _ := echoSimplesTesteOpcoes(t, func(op *Opcoes) {
		op.ConsultaVersaoRemota = consulta.Consultar
	})
	versaoAnterior := versao.Version
	versao.Version = "1.0.2"
	t.Cleanup(func() { versao.Version = versaoAnterior })
	t.Setenv("RTC_AMBIENTE", "offline")

	for _, caso := range casos {
		caso := caso
		t.Run(caso.Nome, func(t *testing.T) {
			caminho := caso.Caminho
			if len(caso.Parametros) > 0 {
				partes := make([]string, 0, len(caso.Parametros))
				for chave, valor := range caso.Parametros {
					partes = append(partes, chave+"="+valor)
				}
				caminho += "?" + strings.Join(partes, "&")
			}
			status, _, corpo := requisitarSimples(t, e, caso.Metodo, caminho, "")
			if status != http.StatusOK {
				t.Fatalf("status=%d corpo=%s", status, corpo)
			}
			var obtido, esperado any
			decObtido := json.NewDecoder(strings.NewReader(string(corpo)))
			decObtido.UseNumber()
			if err := decObtido.Decode(&obtido); err != nil {
				t.Fatalf("json Go inválido: %v", err)
			}
			decEsperado := json.NewDecoder(strings.NewReader(string(caso.Resposta)))
			decEsperado.UseNumber()
			if err := decEsperado.Decode(&esperado); err != nil {
				t.Fatalf("json fixture inválido: %v", err)
			}
			a, _ := json.Marshal(normalizarCodigosSimples(obtido))
			b, _ := json.Marshal(normalizarCodigosSimples(esperado))
			if string(a) != string(b) {
				t.Fatalf("divergência em %s\nGo:     %s\nJava:   %s", caso.Nome, a, b)
			}
		})
	}
}

func TestVersaoStatusSemRemotaOmiteCamposERetornaIndicadoresFalsos(t *testing.T) {
	e, _ := echoSimplesTesteOpcoes(t, func(op *Opcoes) {
		op.ConsultaVersaoRemota = func(context.Context) (*versao.Dados, error) {
			return nil, errors.New("instalação online indisponível")
		}
	})
	versaoAnterior := versao.Version
	versao.Version = "1.0.2"
	t.Cleanup(func() { versao.Version = versaoAnterior })
	t.Setenv("RTC_AMBIENTE", "offline")

	status, _, corpo := requisitarSimples(t, e, http.MethodGet, "/api/versao/status", "")
	if status != http.StatusOK {
		t.Fatalf("status=%d corpo=%s", status, corpo)
	}
	var vs map[string]any
	if err := json.Unmarshal(corpo, &vs); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	for _, campo := range []string{"versaoAplicacaoRemota", "versaoDbRemota", "dataDbRemota"} {
		if _, presente := vs[campo]; presente {
			t.Fatalf("campo %s deveria ser omitido: %v", campo, vs)
		}
	}
	if vs["aplicacaoAtualizada"] != false || vs["dbAtualizada"] != false || vs["dataDbAtualizada"] != false {
		t.Fatalf("indicadores deveriam ser falsos: %v", vs)
	}
	if vs["versaoAplicacaoLocal"] != "1.0.2" || vs["versaoDbLocal"] != "V0074" || vs["dataDbLocal"] != "2026-11-26" {
		t.Fatalf("versões locais inesperadas: %v", vs)
	}
}

func TestAtividadesSimplesViaAPI(t *testing.T) {
	e, _ := echoSimplesTeste(t)

	status, headers, corpo := requisitarSimples(t, e, http.MethodGet, "/api/calculadora/simples-nacional/atividades?data=2027-01-01", "")
	if status != http.StatusOK {
		t.Fatalf("lista status=%d corpo=%s", status, corpo)
	}
	if headers.Get(middleware.HeaderCatalogoVersao) != "V0074" || headers.Get(middleware.HeaderServiceVersion) != "1.2.3" {
		t.Fatalf("headers ausentes: %v", headers)
	}
	var atividades []simples.AtividadeSimplesOut
	if err := json.Unmarshal(corpo, &atividades); err != nil {
		t.Fatalf("json lista inválido: %v", err)
	}
	if len(atividades) != 15 || atividades[0].Codigo != "01" || atividades[8].Codigo != "09" || atividades[14].Codigo != "90" {
		t.Fatalf("atividades inesperadas: len=%d", len(atividades))
	}
	if atividades[8].AnexoSemFatorR == nil || *atividades[8].AnexoSemFatorR != "V" ||
		atividades[8].AnexoComFatorR == nil || *atividades[8].AnexoComFatorR != "III" ||
		!atividades[8].SujeitaFatorR || atividades[8].ModoFatorR != "OPCIONAL" {
		t.Fatalf("atividade 09 inesperada: %+v", atividades[8])
	}
	if atividades[14].AnexoSemFatorR != nil || atividades[14].AnexoComFatorR != nil {
		t.Fatalf("atividade 90 deveria ter anexos nulos: %+v", atividades[14])
	}

	status, _, corpo = requisitarSimples(t, e, http.MethodGet,
		"/api/calculadora/simples-nacional/atividades?data=2027-01-01&anexos=I,V&tpDoc=91&cClassTrib=000001", "")
	if status != http.StatusOK {
		t.Fatalf("lista filtrada status=%d corpo=%s", status, corpo)
	}
	if err := json.Unmarshal(corpo, &atividades); err != nil {
		t.Fatalf("json lista filtrada inválido: %v", err)
	}
	if atividades[0].AdmissivelNoDocumento == nil || *atividades[0].AdmissivelNoDocumento {
		t.Fatalf("atividade 01 deveria ser inadmissível em 91: %+v", atividades[0])
	}
	if atividades[8].AdmissivelNoDocumento == nil || !*atividades[8].AdmissivelNoDocumento ||
		atividades[8].CompativelComClassTrib == nil || !*atividades[8].CompativelComClassTrib ||
		len(atividades[8].AnexosFaltantes) != 1 || atividades[8].AnexosFaltantes[0] != "III" ||
		atividades[8].ModoFatorR != "INDISPONIVEL" {
		t.Fatalf("atividade 09 filtrada inesperada: %+v", atividades[8])
	}
	if atividades[14].CompativelComClassTrib == nil || *atividades[14].CompativelComClassTrib || atividades[14].Disponivel {
		t.Fatalf("atividade 90 deveria ser incompatível com 000001: %+v", atividades[14])
	}

	status, _, corpo = requisitarSimples(t, e, http.MethodGet, "/api/calculadora/simples-nacional/atividades/09?data=2027-01-01", "")
	if status != http.StatusOK {
		t.Fatalf("buscar 09 status=%d corpo=%s", status, corpo)
	}
	var atividade simples.AtividadeSimplesOut
	if err := json.Unmarshal(corpo, &atividade); err != nil || atividade.Codigo != "09" || !atividade.SujeitaFatorR {
		t.Fatalf("buscar 09 inesperado: %+v err=%v", atividade, err)
	}

	if status, _, corpo = requisitarSimples(t, e, http.MethodGet, "/api/calculadora/simples-nacional/atividades/99?data=2027-01-01", ""); status != http.StatusNotFound || len(corpo) != 0 {
		t.Fatalf("buscar 99 status=%d corpo=%q", status, corpo)
	}
	if status, _, corpo = requisitarSimples(t, e, http.MethodGet, "/api/calculadora/simples-nacional/atividades?data=2025-12-31", ""); status != http.StatusOK || strings.TrimSpace(string(corpo)) != "[]" {
		t.Fatalf("data anterior status=%d corpo=%s", status, corpo)
	}

	erros400 := []string{
		"/api/calculadora/simples-nacional/atividades",
		"/api/calculadora/simples-nacional/atividades?data=01/01/2027",
		"/api/calculadora/simples-nacional/atividades?data=2027-01-01&anexos=I,X",
		"/api/calculadora/simples-nacional/atividades?data=2027-01-01&tpDoc=abc",
		"/api/calculadora/simples-nacional/atividades?data=2027-01-01&tpDoc=99",
		"/api/calculadora/simples-nacional/atividades?data=2027-01-01&cClassTrib=999999",
		"/api/calculadora/simples-nacional/atividades?data=2025-12-31&cClassTrib=000001",
		"/api/calculadora/simples-nacional/atividades/09",
		"/api/calculadora/simples-nacional/atividades/01?data=2027-01-01&tpDoc=99",
	}
	for _, caminho := range erros400 {
		status, _, corpo = requisitarSimples(t, e, http.MethodGet, caminho, "")
		if status != http.StatusBadRequest {
			t.Errorf("esperado 400 em %s, obtido %d corpo=%s", caminho, status, corpo)
		}
	}
}

func TestCalculoSimplesViaAPI(t *testing.T) {
	e, _ := echoSimplesTeste(t)

	corpo := `{"id":"c1","versao":"2.0.0","data":"2027-03-15","tpDoc":"55","CRT":"1","itens":[{"numero":1,"cAtivSN":"01","cClassTrib":"000001","baseCalculo":"1000.00","valorImpostoSeletivo":"0.00","pIBSSN":"0.0129","pCBSSN":"1.1612"}]}`
	status, headers, resposta := requisitarSimples(t, e, http.MethodPost, "/api/calculadora/observabilidade/simples-nacional", corpo)
	if status != http.StatusOK {
		t.Fatalf("cálculo status=%d corpo=%s", status, resposta)
	}
	if headers.Get(middleware.HeaderCatalogoVersao) != "V0074" {
		t.Fatalf("header catálogo ausente: %v", headers)
	}
	var saida simples.OperacaoSaida
	if err := json.Unmarshal(resposta, &saida); err != nil {
		t.Fatalf("json cálculo inválido: %v", err)
	}
	if len(saida.Objetos) != 1 || saida.Objetos[0].EstadoItem != "CALCULADO" || saida.Total == nil || *saida.Total.TotalTributos != "11.74" {
		t.Fatalf("cálculo inesperado: %+v", saida)
	}

	status, _, resposta = requisitarSimples(t, e, http.MethodPost, "/api/calculadora/observabilidade/simples-nacional", `{}`)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("vazio status=%d corpo=%s", status, resposta)
	}
	var erro middleware.ErroResposta
	if err := json.Unmarshal(resposta, &erro); err != nil || erro.Codigo != "SIMPLES-013" {
		t.Fatalf("erro vazio inesperado: %+v err=%v", erro, err)
	}

	status, _, resposta = requisitarSimples(t, e, http.MethodPost, "/api/calculadora/observabilidade/simples-nacional/nao-assistido", `{`)
	if status != http.StatusBadRequest {
		t.Fatalf("json inválido status=%d corpo=%s", status, resposta)
	}
	if err := json.Unmarshal(resposta, &erro); err != nil || erro.Codigo != "HTTP-400" {
		t.Fatalf("erro json inválido inesperado: %+v err=%v", erro, err)
	}
}

func TestVersaoStatusECatalogoErrosSimplesViaAPI(t *testing.T) {
	e, info := echoSimplesTeste(t)
	versaoAnterior := versao.Version
	versao.Version = "1.0.2"
	t.Cleanup(func() { versao.Version = versaoAnterior })
	t.Setenv("RTC_AMBIENTE", "offline")

	status, _, corpo := requisitarSimples(t, e, http.MethodGet, "/api/versao", "")
	if status != http.StatusOK {
		t.Fatalf("versão status=%d corpo=%s", status, corpo)
	}
	var v map[string]any
	if err := json.Unmarshal(corpo, &v); err != nil {
		t.Fatalf("json versão inválido: %v", err)
	}
	if v["versaoApp"] != "1.0.2" || v["versaoDb"] != "V0074" || v["descricaoVersaoDb"] != info.Descricao ||
		v["dataVersaoDb"] != "2026-11-26" || v["arquivoDb"] != "calculadora-pro.db" || v["ambiente"] != "offline" {
		t.Fatalf("versão inesperada: %v", v)
	}

	status, _, corpo = requisitarSimples(t, e, http.MethodGet, "/api/versao/status", "")
	if status != http.StatusOK {
		t.Fatalf("versão status status=%d corpo=%s", status, corpo)
	}
	var vs map[string]any
	if err := json.Unmarshal(corpo, &vs); err != nil {
		t.Fatalf("json versão status inválido: %v", err)
	}
	if vs["versaoAplicacaoLocal"] != "1.0.2" || vs["versaoDbLocal"] != "V0074" || vs["dataDbLocal"] != "2026-11-26" ||
		vs["aplicacaoAtualizada"] != false {
		t.Fatalf("versão status inesperado: %v", vs)
	}

	for _, codigo := range []string{"SIMPLES-001", "VSN-001"} {
		status, _, corpo = requisitarSimples(t, e, http.MethodGet, "/api/calculadora/observabilidade/simples-nacional/erros?codigo="+codigo, "")
		if status != http.StatusOK {
			t.Fatalf("erro %s status=%d corpo=%s", codigo, status, corpo)
		}
		var d map[string]any
		if err := json.Unmarshal(corpo, &d); err != nil || d["codigo"] != "SIMPLES-001" || d["titulo"] != "Base de cálculo do Simples ausente" {
			t.Fatalf("erro %s inesperado: %v err=%v", codigo, d, err)
		}
	}
	if status, _, _ = requisitarSimples(t, e, http.MethodGet, "/api/calculadora/observabilidade/simples-nacional/erros?codigo=NAO-1", ""); status != http.StatusNotFound {
		t.Fatalf("erro desconhecido status=%d", status)
	}
	if status, _, _ = requisitarSimples(t, e, http.MethodGet, "/api/calculadora/observabilidade/simples-nacional/erros", ""); status != http.StatusBadRequest {
		t.Fatalf("erro sem código status=%d", status)
	}
}
