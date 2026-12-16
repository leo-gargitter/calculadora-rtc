package diferencial

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
)

func abrirCatalogoTeste(t *testing.T) *catalogo.Catalogo {
	t.Helper()
	cat, err := catalogo.AbrirComOpcoes(context.Background(), catalogo.Opcoes{DirCache: t.TempDir()})
	if err != nil {
		t.Fatalf("abrir catálogo: %v", err)
	}
	t.Cleanup(func() { cat.Close() })
	return cat
}

func TestCarregarCuradosIncluiRegularSimplesEAtividades(t *testing.T) {
	casos, err := CarregarCurados("../..")
	if err != nil {
		t.Fatalf("carregar curados: %v", err)
	}
	if len(casos) < 60 {
		t.Fatalf("corpus curado pequeno demais: %d", len(casos))
	}
	porOrigem := map[string]int{}
	for _, c := range casos {
		porOrigem[c.Origem]++
		if c.Nome == "" || c.Caminho == "" || c.Operacao == "" || c.Regime == "" {
			t.Fatalf("caso incompleto: %+v", c)
		}
		if len(c.Resposta) == 0 {
			t.Fatalf("caso curado sem resposta: %s", c.Nome)
		}
	}
	if porOrigem[OrigemCurado] != len(casos) {
		t.Fatalf("origens inesperadas: %v", porOrigem)
	}
}

func TestGerarCorpusDeterministicoECobertura(t *testing.T) {
	cat := abrirCatalogoTeste(t)
	ctx := context.Background()
	opts := OpcoesGeracao{MaxCasos: 24, LimitePorDimensao: 3}

	primeiro, err := GerarCorpus(ctx, cat, opts)
	if err != nil {
		t.Fatalf("gerar corpus: %v", err)
	}
	segundo, err := GerarCorpus(ctx, cat, opts)
	if err != nil {
		t.Fatalf("gerar corpus novamente: %v", err)
	}
	if len(primeiro) != 24 {
		t.Fatalf("casos = %d, esperado 24", len(primeiro))
	}
	a, _ := json.Marshal(primeiro)
	b, _ := json.Marshal(segundo)
	if string(a) != string(b) {
		t.Fatal("corpus gerado não é determinístico")
	}

	regimes := map[string]bool{}
	competencias := map[string]bool{}
	entes := map[string]bool{}
	classes := map[string]bool{}
	ncms := map[string]bool{}
	nbss := map[string]bool{}
	for _, caso := range primeiro {
		if caso.Origem != OrigemGerado || caso.Dimensoes == nil {
			t.Fatalf("caso gerado inválido: %+v", caso)
		}
		d := caso.Dimensoes
		if d.NCM == "" || d.NBS == "" || d.CClassTrib == "" || d.Ente == "" || d.Competencia == "" || d.Regime == "" {
			t.Fatalf("dimensões incompletas: %+v", d)
		}
		if !json.Valid(caso.Requisicao) {
			t.Fatalf("requisição inválida em %s: %s", caso.Nome, caso.Requisicao)
		}
		regimes[d.Regime] = true
		competencias[d.Competencia] = true
		entes[d.Ente] = true
		classes[d.CClassTrib] = true
		ncms[d.NCM] = true
		nbss[d.NBS] = true
	}
	if len(regimes) != 2 {
		t.Fatalf("regimes cobertos = %v", regimes)
	}
	if len(competencias) < 2 {
		t.Fatalf("competências cobertas = %v", competencias)
	}
	if len(entes) < 2 {
		t.Fatalf("entes cobertos = %v", entes)
	}
	if len(classes) < 2 || len(ncms) < 2 || len(nbss) < 2 {
		t.Fatalf("dimensões pouco cobertas: classes=%d ncms=%d nbss=%d", len(classes), len(ncms), len(nbss))
	}
}

type executorFake struct {
	resposta Resposta
	err      error
	chamadas int
}

func (f *executorFake) Executar(_ context.Context, _ Caso) (Resposta, error) {
	f.chamadas++
	return f.resposta, f.err
}

func TestExecutarSemOraculoIgnoraGerados(t *testing.T) {
	casos := []Caso{{Nome: "gerado/1", Origem: OrigemGerado, Regime: RegimeRegular, Operacao: "calcularRegimeGeral", Caminho: "/api/calculadora/regime-geral"}}
	rel := Executar(context.Background(), casos, &executorFake{resposta: Resposta{Status: 200, Corpo: []byte(`{}`)}}, OpcoesRunner{
		Agora: func() time.Time { return time.Unix(0, 0) },
	})
	if rel.Total != 1 || rel.Ignorados != 1 || rel.Divergentes != 0 || rel.Iguais != 0 {
		t.Fatalf("relatório inesperado: %+v", rel)
	}
	if len(rel.Divergencias) != 0 || rel.PorRegime[0].Ignorados != 1 {
		t.Fatalf("relatório inesperado: %+v", rel)
	}
}

func TestRelatorioNaoExpõePayloadSensivel(t *testing.T) {
	caso := Caso{
		Nome:       "caso/pii",
		Origem:     OrigemCurado,
		Regime:     RegimeRegular,
		Operacao:   "calcularRegimeGeral",
		Caminho:    "/api/calculadora/regime-geral",
		Requisicao: json.RawMessage(`{"documento":"12345678909"}`),
		Resposta:   json.RawMessage(`{"valor":"1.00"}`),
	}
	rel := Executar(context.Background(), []Caso{caso}, &executorFake{
		resposta: Resposta{Status: 200, Corpo: []byte(`{"valor":"2.00"}`)},
	}, OpcoesRunner{Agora: func() time.Time { return time.Unix(0, 0) }})
	if rel.Divergentes != 1 {
		t.Fatalf("esperava divergência: %+v", rel)
	}
	var jsonBuf, mdBuf strings.Builder
	if err := EscreverJSON(&jsonBuf, rel); err != nil {
		t.Fatal(err)
	}
	if err := EscreverMarkdown(&mdBuf, rel); err != nil {
		t.Fatal(err)
	}
	for nome, texto := range map[string]string{"json": jsonBuf.String(), "md": mdBuf.String()} {
		if strings.Contains(texto, "12345678909") {
			t.Fatalf("relatório %s expôs documento sensível: %s", nome, texto)
		}
	}
	if !strings.Contains(mdBuf.String(), "Divergências") || !strings.Contains(mdBuf.String(), "$.valor") {
		t.Fatalf("markdown inesperado: %s", mdBuf.String())
	}
}

func TestMontarURLOracleSemDuplicarAPI(t *testing.T) {
	casos := []struct {
		base, caminho, esperado string
	}{
		{"http://localhost:8080", "/api/calculadora/regime-geral", "http://localhost:8080/api/calculadora/regime-geral"},
		{"http://localhost:8082/api/", "/api/calculadora/observabilidade/simples-nacional", "http://localhost:8082/api/calculadora/observabilidade/simples-nacional"},
		{"http://localhost:8082/api", "/calculadora/simples-nacional/atividades", "http://localhost:8082/api/calculadora/simples-nacional/atividades"},
	}
	for _, c := range casos {
		obtido, err := montarURL(c.base, c.caminho, nil)
		if err != nil {
			t.Fatal(err)
		}
		if obtido != c.esperado {
			t.Fatalf("montarURL(%q,%q)=%q, esperado %q", c.base, c.caminho, obtido, c.esperado)
		}
	}
}

func TestSalvarDiretorio(t *testing.T) {
	dir := t.TempDir()
	rel := Relatorio{GeradoEm: "2026-12-16T00:00:00Z", Total: 0, PorRegime: []ResumoAgrupado{}, PorFonte: []ResumoAgrupado{}, Divergencias: []ResultadoCaso{}}
	if err := SalvarDiretorio(dir, rel); err != nil {
		t.Fatal(err)
	}
	for _, nome := range []string{"diferencial.json", "diferencial.md"} {
		if _, err := os.Stat(dir + "/" + nome); err != nil {
			t.Fatalf("relatório %s ausente: %v", nome, err)
		}
	}
}

func TestExecutarCuradoContraFixture(t *testing.T) {
	cat := abrirCatalogoTeste(t)
	casos, err := CarregarCurados("../..")
	if err != nil {
		t.Fatalf("carregar curados: %v", err)
	}
	executor, err := NovoExecutorLocal(cat)
	if err != nil {
		t.Fatalf("executor local: %v", err)
	}
	t.Cleanup(executor.Close)

	rel := Executar(context.Background(), casos, executor, OpcoesRunner{
		Agora: func() time.Time { return time.Unix(0, 0) },
	})
	if rel.Divergentes != 0 || rel.Ignorados != 0 || rel.Iguais != len(casos) {
		primeiras := rel.Divergencias
		if len(primeiras) > 5 {
			primeiras = primeiras[:5]
		}
		t.Fatalf("curado divergiu: total=%d iguais=%d divergentes=%d ignorados=%d exemplos=%+v",
			rel.Total, rel.Iguais, rel.Divergentes, rel.Ignorados, primeiras)
	}
	if rel.PorFonte[0].Chave != FonteFixture || rel.PorFonte[0].Iguais != len(casos) {
		t.Fatalf("fontes inesperadas: %+v", rel.PorFonte)
	}
}
