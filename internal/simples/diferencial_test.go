package simples

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

type casoDiferencial struct {
	Nome       string          `json:"nome"`
	Caminho    string          `json:"caminho"`
	Operacao   string          `json:"operacao"`
	Requisicao json.RawMessage `json:"requisicao"`
	Resposta   json.RawMessage `json:"resposta"`
}

func carregarCasosDiferenciais(t *testing.T) []casoDiferencial {
	t.Helper()
	dados, err := os.ReadFile("testdata/diferencial/casos.json")
	if err != nil {
		t.Fatalf("ler casos diferenciais: %v", err)
	}
	var casos []casoDiferencial
	if err := json.Unmarshal(dados, &casos); err != nil {
		t.Fatalf("json de casos diferenciais: %v", err)
	}
	if len(casos) == 0 {
		t.Fatal("nenhum caso diferencial curado")
	}
	return casos
}

var (
	reCodigo    = regexp.MustCompile(`^(?:VSN|SIMPLES)-(\d+)$`)
	reCodigoURI = regexp.MustCompile(`codigo=(?:VSN|SIMPLES)-(\d+)`)
)

// normalizar precisa aproximar as diferenças de catálogo entre o Java (VSN) e o
// Go (SIMPLES), mantendo todo o restante do JSON estrito.
func normalizarDiferencial(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			if k == "timestamp" || k == "instance" {
				continue
			}
			out[k] = normalizarDiferencial(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = normalizarDiferencial(val)
		}
		return out
	case string:
		if m := reCodigo.FindStringSubmatch(x); m != nil {
			return "CODIGO-" + m[1]
		}
		if reCodigoURI.MatchString(x) {
			return reCodigoURI.ReplaceAllString(x, "codigo=CODIGO-$1")
		}
		return x
	default:
		return v
	}
}

func normalizarJSON(t *testing.T, dados []byte) any {
	t.Helper()
	var v any
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("json inválido: %v corpo=%s", err, dados)
	}
	return normalizarDiferencial(v)
}

func compararNormalizado(t *testing.T, nome string, obtido, esperado []byte) {
	t.Helper()
	a := normalizarJSON(t, obtido)
	b := normalizarJSON(t, esperado)
	as, _ := json.MarshalIndent(a, "", "  ")
	bs, _ := json.MarshalIndent(b, "", "  ")
	if !bytes.Equal(as, bs) {
		t.Fatalf("divergência em %s\nGo:\n%s\nEsperado (Java):\n%s", nome, as, bs)
	}
}

// TestDiferencialCuradoGoXJava valida o cálculo Go contra respostas gravadas
// do oráculo Java (fixtures curados).
func TestDiferencialCuradoGoXJava(t *testing.T) {
	for _, caso := range carregarCasosDiferenciais(t) {
		caso := caso
		t.Run(caso.Nome, func(t *testing.T) {
			res, err := servicoTeste.Calcular(context.Background(), regime.Requisicao{
				Operacao:     caso.Operacao,
				Corpo:        caso.Requisicao,
				TipoConteudo: "application/json",
			})
			if err != nil {
				t.Fatalf("cálculo Go falhou: %v", err)
			}
			compararNormalizado(t, caso.Nome, res.Corpo, caso.Resposta)
		})
	}
}

// TestDiferencialAoVivoContraJava roda o mesmo corpus contra o serviço Java
// quando SIMPLES_ORACLE_URL aponta para a API (ex.: http://localhost:8082/api).
// Sem a variável o teste é pulado (o harness mínimo continua no curado acima).
func TestDiferencialAoVivoContraJava(t *testing.T) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("SIMPLES_ORACLE_URL")), "/")
	if base == "" {
		t.Skip("SIMPLES_ORACLE_URL não definido; diferencial ao vivo pulado")
	}
	cliente := &http.Client{}
	for _, caso := range carregarCasosDiferenciais(t) {
		caso := caso
		t.Run(caso.Nome, func(t *testing.T) {
			res, err := servicoTeste.Calcular(context.Background(), regime.Requisicao{
				Operacao:     caso.Operacao,
				Corpo:        caso.Requisicao,
				TipoConteudo: "application/json",
			})
			if err != nil {
				t.Fatalf("cálculo Go falhou: %v", err)
			}

			req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, base+caso.Caminho, bytes.NewReader(caso.Requisicao))
			if err != nil {
				t.Fatalf("montar request Java: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")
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
