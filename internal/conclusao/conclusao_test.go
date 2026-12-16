package conclusao

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/sombra"
)

func historicoZerado(dias int) []sombra.ContagemDiaria {
	fim := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	contagens := make([]sombra.ContagemDiaria, 0, dias)
	for restante := dias - 1; restante >= 0; restante-- {
		contagens = append(contagens, sombra.ContagemDiaria{
			Dia:      fim.AddDate(0, 0, -restante).Format("2006-01-02"),
			Chamadas: 100,
		})
	}
	return contagens
}

func TestMatrizAtualEstaTodaVerde(t *testing.T) {
	conteudo, err := os.ReadFile(filepath.Join("..", "..", "docs", "paridade.md"))
	if err != nil {
		t.Fatalf("ler matriz: %v", err)
	}
	resultado := AvaliarMatriz(string(conteudo))
	if !resultado.Aprovada || resultado.Total == 0 || resultado.Verdes != resultado.Total {
		t.Fatalf("matriz de paridade não está 100%% verde: %+v", resultado)
	}
}

func TestAvaliarMatrizDetectaPendencia(t *testing.T) {
	matriz := strings.Join([]string{
		"| # | Regime | Rota / operação | Java origem | Caso diferencial | Estado |",
		"|---|---|---|---|---|---|",
		"| 1 | regular | POST /api/calculadora/regime-geral | Java | casos.json | verde |",
		"| 2 | simples | POST /api/calculadora/simples | Java | casos.json | pendente |",
	}, "\n")
	resultado := AvaliarMatriz(matriz)
	if resultado.Aprovada || resultado.Total != 2 || resultado.Verdes != 1 {
		t.Fatalf("pendência não detectada: %+v", resultado)
	}
	if len(resultado.Pendencias) != 1 || !strings.Contains(resultado.Pendencias[0], "linha 2") {
		t.Fatalf("pendência inesperada: %+v", resultado.Pendencias)
	}
}

func TestAvaliarMatrizSemLinhasReprova(t *testing.T) {
	resultado := AvaliarMatriz("| # | Regime | Rota / operação |\n|---|---|---|\n")
	if resultado.Aprovada || len(resultado.Pendencias) == 0 {
		t.Fatalf("matriz vazia deveria reprovar: %+v", resultado)
	}
}

func TestVerificarDoneAprovado(t *testing.T) {
	conteudo, err := os.ReadFile(filepath.Join("..", "..", "docs", "paridade.md"))
	if err != nil {
		t.Fatalf("ler matriz: %v", err)
	}
	resultado, err := Verificar(Entrada{
		MatrizMD:         string(conteudo),
		Sombra:           historicoZerado(sombra.DiasJanelaPadrao),
		FimSombra:        time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC),
		RaceLimpo:        true,
		StaticcheckLimpo: true,
	})
	if err != nil {
		t.Fatalf("verificar: %v", err)
	}
	if !resultado.Aprovado || !resultado.Matriz.Aprovada || !resultado.Sombra.Aprovada {
		t.Fatalf("DONE deveria ser aprovado: %+v", resultado)
	}
}

func TestVerificarDoneReprovaPendencias(t *testing.T) {
	historico := historicoZerado(sombra.DiasJanelaPadrao - 1)
	resultado, err := Verificar(Entrada{
		MatrizMD:  "| 1 | regular | POST /x | Java | caso | pendente |",
		Sombra:    historico,
		FimSombra: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("verificar: %v", err)
	}
	if resultado.Aprovado || len(resultado.Pendencias) != 4 {
		t.Fatalf("pendências inesperadas: %+v", resultado)
	}
}

func TestVerificarDoneReprovaSombraInvalida(t *testing.T) {
	_, err := Verificar(Entrada{
		MatrizMD:  "| 1 | regular | POST /x | Java | caso | verde |",
		FimSombra: time.Time{},
	})
	if err == nil {
		t.Fatal("erro esperado para data final ausente")
	}
}
