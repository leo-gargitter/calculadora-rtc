package simples

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

type casoDiferencialAtividade struct {
	Nome       string            `json:"nome"`
	Caminho    string            `json:"caminho"`
	Operacao   string            `json:"operacao"`
	Codigo     string            `json:"codigo"`
	Parametros map[string]string `json:"parametros"`
	Resposta   json.RawMessage   `json:"resposta"`
}

func carregarCasosDiferenciaisAtividades(t *testing.T) []casoDiferencialAtividade {
	t.Helper()
	dados, err := os.ReadFile("testdata/diferencial/atividades.json")
	if err != nil {
		t.Fatalf("ler casos diferenciais de atividades: %v", err)
	}
	var casos []casoDiferencialAtividade
	if err := json.Unmarshal(dados, &casos); err != nil {
		t.Fatalf("json de casos diferenciais de atividades: %v", err)
	}
	if len(casos) == 0 {
		t.Fatal("nenhum caso diferencial de atividades")
	}
	return casos
}

func parametrosAtividade(caso casoDiferencialAtividade) map[string]string {
	parametros := make(map[string]string, len(caso.Parametros)+1)
	for chave, valor := range caso.Parametros {
		parametros[chave] = valor
	}
	if caso.Codigo != "" {
		parametros["codigo"] = caso.Codigo
	}
	return parametros
}

func TestDiferencialAtividadesCuradoGoXJava(t *testing.T) {
	for _, caso := range carregarCasosDiferenciaisAtividades(t) {
		caso := caso
		t.Run(caso.Nome, func(t *testing.T) {
			res, err := servicoTeste.Calcular(context.Background(), regime.Requisicao{
				Operacao:   caso.Operacao,
				Parametros: parametrosAtividade(caso),
			})
			if err != nil {
				t.Fatalf("atividades Go falharam: %v", err)
			}
			if res.Status != http.StatusOK {
				t.Fatalf("status Go=%d", res.Status)
			}
			compararNormalizado(t, caso.Nome, res.Corpo, caso.Resposta)
		})
	}
}

func TestDiferencialAtividadesAoVivoContraJava(t *testing.T) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("SIMPLES_ORACLE_URL")), "/")
	if base == "" {
		t.Skip("SIMPLES_ORACLE_URL não definido; diferencial ao vivo de atividades pulado")
	}
	cliente := &http.Client{}
	for _, caso := range carregarCasosDiferenciaisAtividades(t) {
		caso := caso
		t.Run(caso.Nome, func(t *testing.T) {
			res, err := servicoTeste.Calcular(context.Background(), regime.Requisicao{
				Operacao:   caso.Operacao,
				Parametros: parametrosAtividade(caso),
			})
			if err != nil {
				t.Fatalf("atividades Go falharam: %v", err)
			}
			caminho := caso.Caminho
			if caso.Codigo != "" {
				caminho = strings.ReplaceAll(caminho, "{codigo}", url.PathEscape(caso.Codigo))
			}
			consulta := url.Values{}
			for chave, valor := range caso.Parametros {
				consulta.Set(chave, valor)
			}
			destino := base + caminho
			if codificado := consulta.Encode(); codificado != "" {
				destino += "?" + codificado
			}
			req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, destino, nil)
			if err != nil {
				t.Fatalf("montar request Java: %v", err)
			}
			resp, err := cliente.Do(req)
			if err != nil {
				t.Fatalf("chamar oráculo Java: %v", err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("oráculo Java retornou status %d", resp.StatusCode)
			}
			var corpo bytes.Buffer
			if _, err := corpo.ReadFrom(resp.Body); err != nil {
				t.Fatalf("ler resposta Java: %v", err)
			}
			compararNormalizado(t, "Go x Java ao vivo", res.Corpo, corpo.Bytes())
			compararNormalizado(t, "Java ao vivo x fixture", corpo.Bytes(), caso.Resposta)
		})
	}
}
