package conclusao

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/sombra"
)

const matrizExemplo = `# Matriz

| # | Regime | Rota / operação | Java origem | Caso diferencial | Estado |
|---|---|---|---|---|---|
| 1 | regular | POST /api/calculadora/regime-geral | Java | ` + "`casos.json`" + ` | verde |
| 2 | simples | GET /api/versao | Java | ` + "`casos.json`" + ` | verde |
`

const nextExemplo = `# Marcos

- [x] M1 — esqueleto
- [x] DONE — matriz 100% verde
`

func agoraRef() time.Time {
	return time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
}

func janelaValida() sombra.Arquivo {
	registros := make([]sombra.RegistroDia, 0, 7)
	for dia := 9; dia <= 15; dia++ {
		registros = append(registros, sombra.RegistroDia{
			Data:        time.Date(2026, 12, dia, 0, 0, 0, 0, time.UTC).Format("2006-01-02"),
			Requisicoes: 100,
		})
	}
	return sombra.Arquivo{Fonte: "calculadora-rtc-mcp", JanelaDias: 7, Registros: registros}
}

func TestAvaliarMatrizVerde(t *testing.T) {
	total, verdes, err := AvaliarMatriz([]byte(matrizExemplo))
	if err != nil {
		t.Fatalf("matriz verde rejeitada: %v", err)
	}
	if total != 2 || verdes != 2 {
		t.Fatalf("total=%d verdes=%d", total, verdes)
	}
}

func TestAvaliarMatrizRejeitaPendente(t *testing.T) {
	matriz := strings.Replace(matrizExemplo, "| verde |", "| pendente |", 1)
	total, verdes, err := AvaliarMatriz([]byte(matriz))
	if err == nil {
		t.Fatal("linha pendente deveria falhar")
	}
	if total != 2 || verdes != 1 {
		t.Fatalf("total=%d verdes=%d", total, verdes)
	}
	if !strings.Contains(err.Error(), "não está 100% verde") || !strings.Contains(err.Error(), "pendente") {
		t.Fatalf("erro inesperado: %v", err)
	}
}

func TestAvaliarMatrizRejeitaVaziaEColunasInvalidas(t *testing.T) {
	if _, _, err := AvaliarMatriz([]byte("# vazio\n")); err == nil {
		t.Fatal("matriz vazia deveria falhar")
	}
	curta := "| # | Regime | Rota |\n|---|---|---|\n| 1 | regular | GET /x |\n"
	if _, _, err := AvaliarMatriz([]byte(curta)); err == nil {
		t.Fatal("linha com colunas insuficientes deveria falhar")
	}
	semNumero := "| # | Regime | Rota | Java | Caso | Estado |\n|---|---|---|---|---|---|\n| a | regular | GET /x | java | caso | verde |\n"
	if _, _, err := AvaliarMatriz([]byte(semNumero)); err == nil {
		t.Fatal("linha sem número deveria falhar")
	}
}

func TestAvaliarMarcos(t *testing.T) {
	concluidos, err := AvaliarMarcos([]byte(nextExemplo))
	if err != nil {
		t.Fatalf("NEXT concluído rejeitado: %v", err)
	}
	if concluidos != 2 {
		t.Fatalf("concluidos=%d", concluidos)
	}

	comPendente := strings.Replace(nextExemplo, "- [x] M1", "- [ ] M1", 1)
	if _, err := AvaliarMarcos([]byte(comPendente)); err == nil || !strings.Contains(err.Error(), "M1") {
		t.Fatalf("marco pendente deveria falhar: %v", err)
	}

	semDone := strings.Replace(nextExemplo, "- [x] DONE", "- [ ] DONE", 1)
	if _, err := AvaliarMarcos([]byte(semDone)); err == nil || !strings.Contains(err.Error(), "DONE") {
		t.Fatalf("DONE pendente deveria falhar: %v", err)
	}

	soM1 := "- [x] M1 — esqueleto\n"
	if _, err := AvaliarMarcos([]byte(soM1)); err == nil || !strings.Contains(err.Error(), "DONE") {
		t.Fatalf("ausência do DONE deveria falhar: %v", err)
	}
}

func TestAvaliarAgregaErros(t *testing.T) {
	entrada := Entrada{
		Matriz:   []byte("| # | Regime | Rota | Java | Caso | Estado |\n|---|---|---|---|---|---|\n| 1 | regular | GET /x | java | caso | pendente |\n"),
		Proximos: []byte("- [ ] DONE — pendente\n"),
		Janela:   sombra.Arquivo{Fonte: "calculadora-rtc-mcp"},
		Agora:    agoraRef(),
	}
	_, err := Avaliar(entrada)
	if err == nil {
		t.Fatal("entrada inválida deveria falhar")
	}
	for _, esperado := range []string{"matriz de paridade", "marcos pendentes", "sombra"} {
		if !strings.Contains(err.Error(), esperado) {
			t.Errorf("erro agregado sem %q: %v", esperado, err)
		}
	}
}

func TestAvaliarValido(t *testing.T) {
	res, err := Avaliar(Entrada{
		Matriz:   []byte(matrizExemplo),
		Proximos: []byte(nextExemplo),
		Janela:   janelaValida(),
		Agora:    agoraRef(),
	})
	if err != nil {
		t.Fatalf("entrada válida rejeitada: %v", err)
	}
	if res.RotasMatriz != 2 || res.RotasVerdes != 2 || res.MarcosConcluidos != 2 ||
		res.DiasSombra != 7 || res.UltimaDataSombra != "2026-12-15" {
		t.Fatalf("resultado inesperado: %+v", res)
	}
}

func escrever(t *testing.T, caminho, conteudo string) {
	t.Helper()
	if err := os.WriteFile(caminho, []byte(conteudo), 0o600); err != nil {
		t.Fatalf("escrever %s: %v", caminho, err)
	}
}

func TestAvaliarArquivos(t *testing.T) {
	dir := t.TempDir()
	matriz := filepath.Join(dir, "paridade.md")
	next := filepath.Join(dir, "NEXT.md")
	janela := filepath.Join(dir, "janela.json")
	escrever(t, matriz, matrizExemplo)
	escrever(t, next, nextExemplo)
	escrever(t, janela, `{
  "fonte": "calculadora-rtc-mcp",
  "janela_dias": 7,
  "registros": [
    {"data": "2026-12-09", "requisicoes": 1},
    {"data": "2026-12-10", "requisicoes": 1},
    {"data": "2026-12-11", "requisicoes": 1},
    {"data": "2026-12-12", "requisicoes": 1},
    {"data": "2026-12-13", "requisicoes": 1},
    {"data": "2026-12-14", "requisicoes": 1},
    {"data": "2026-12-15", "requisicoes": 1}
  ]
}`)
	res, err := AvaliarArquivos(matriz, next, janela, agoraRef())
	if err != nil {
		t.Fatalf("arquivos válidos rejeitados: %v", err)
	}
	if res.DiasSombra != 7 {
		t.Fatalf("dias sombra=%d", res.DiasSombra)
	}
	if _, err := AvaliarArquivos(filepath.Join(dir, "ausente.md"), next, janela, agoraRef()); err == nil {
		t.Fatal("arquivo ausente deveria falhar")
	}
	if _, err := AvaliarArquivos(matriz, filepath.Join(dir, "ausente.md"), janela, agoraRef()); err == nil {
		t.Fatal("NEXT ausente deveria falhar")
	}
	if _, err := AvaliarArquivos(matriz, next, filepath.Join(dir, "ausente.json"), agoraRef()); err == nil {
		t.Fatal("janela ausente deveria falhar")
	}
}

func TestRepositorioConcluido(t *testing.T) {
	raiz := filepath.Join("..", "..")
	res, err := AvaliarArquivos(
		filepath.Join(raiz, "docs", "paridade.md"),
		filepath.Join(raiz, "NEXT.md"),
		filepath.Join(raiz, "docs", "sombra-janela.json"),
		agoraRef(),
	)
	if err != nil {
		t.Fatalf("repositório não atende ao marco DONE: %v", err)
	}
	if res.RotasMatriz == 0 || res.RotasMatriz != res.RotasVerdes {
		t.Fatalf("matriz não está 100%% verde: %+v", res)
	}
	if res.DiasSombra < sombra.DiasJanelaPadrao {
		t.Fatalf("janela de sombra insuficiente: %+v", res)
	}
	if res.MarcosConcluidos < 12 {
		t.Fatalf("marcos concluídos insuficientes: %+v", res)
	}
}
