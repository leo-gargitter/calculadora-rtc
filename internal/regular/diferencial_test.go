package regular

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

type casoDiferencial struct {
	Nome       string          `json:"nome"`
	Caminho    string          `json:"caminho"`
	Operacao   string          `json:"operacao"`
	Requisicao json.RawMessage `json:"requisicao"`
	Resposta   json.RawMessage `json:"resposta"`
}

var servicoRegularTeste *Servico

func TestMain(m *testing.M) {
	ctx := context.Background()
	cat, err := catalogo.AbrirComOpcoes(ctx, catalogo.Opcoes{DirCache: os.TempDir()})
	if err != nil {
		panic("abrir catálogo: " + err.Error())
	}
	servicoRegularTeste = NovoServico(cat)
	codigo := m.Run()
	cat.Close()
	os.Exit(codigo)
}

func normalizarJSONRegular(t *testing.T, dados []byte) any {
	t.Helper()
	var v any
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("json inválido: %v corpo=%s", err, dados)
	}
	return v
}

func compararJSONRegular(t *testing.T, nome string, obtido, esperado []byte) {
	t.Helper()
	a := normalizarJSONRegular(t, obtido)
	b := normalizarJSONRegular(t, esperado)
	as, _ := json.MarshalIndent(a, "", "  ")
	bs, _ := json.MarshalIndent(b, "", "  ")
	if !bytes.Equal(as, bs) {
		t.Fatalf("divergência em %s\nGo:\n%s\nEsperado (Java):\n%s", nome, as, bs)
	}
}

func TestDiferencialCuradoGoXJava(t *testing.T) {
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
	for _, caso := range casos {
		caso := caso
		t.Run(caso.Nome, func(t *testing.T) {
			res, err := servicoRegularTeste.Calcular(context.Background(), regime.Requisicao{
				Operacao:     caso.Operacao,
				Corpo:        caso.Requisicao,
				TipoConteudo: "application/json",
			})
			if err != nil {
				t.Fatalf("cálculo Go falhou: %v", err)
			}
			compararJSONRegular(t, caso.Nome, res.Corpo, caso.Resposta)
		})
	}
}

func TestDiferencialAoVivoContraJava(t *testing.T) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("REGULAR_ORACLE_URL")), "/")
	if base == "" {
		t.Skip("REGULAR_ORACLE_URL não definido; diferencial ao vivo pulado")
	}
	dados, err := os.ReadFile("testdata/diferencial/casos.json")
	if err != nil {
		t.Fatalf("ler casos diferenciais: %v", err)
	}
	var casos []casoDiferencial
	if err := json.Unmarshal(dados, &casos); err != nil {
		t.Fatalf("json de casos diferenciais: %v", err)
	}
	cliente := &httpClientTimeout{timeout: 10 * time.Second}
	for _, caso := range casos {
		caso := caso
		t.Run(caso.Nome, func(t *testing.T) {
			res, err := servicoRegularTeste.Calcular(context.Background(), regime.Requisicao{
				Operacao:     caso.Operacao,
				Corpo:        caso.Requisicao,
				TipoConteudo: "application/json",
			})
			if err != nil {
				t.Fatalf("cálculo Go falhou: %v", err)
			}
			corpo, status, err := cliente.postJSON(base+caso.Caminho, caso.Requisicao)
			if err != nil {
				t.Fatalf("chamar oráculo Java: %v", err)
			}
			if status != 200 {
				t.Fatalf("oráculo Java retornou status %d: %s", status, corpo)
			}
			compararJSONRegular(t, caso.Nome, res.Corpo, corpo)
		})
	}
}
