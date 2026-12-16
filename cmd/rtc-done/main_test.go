package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func agoraFixa() time.Time {
	return time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
}

func TestRunRepositorioConcluido(t *testing.T) {
	var stdout, stderr bytes.Buffer
	codigo := run([]string{
		"-matriz", filepath.Join("..", "..", "docs", "paridade.md"),
		"-next", filepath.Join("..", "..", "NEXT.md"),
		"-janela", filepath.Join("..", "..", "docs", "sombra-janela.json"),
		"-data-referencia", "2026-12-16",
	}, &stdout, &stderr, agoraFixa)
	if codigo != 0 {
		t.Fatalf("código=%d stderr=%s", codigo, stderr.String())
	}
	saida := stdout.String()
	for _, esperado := range []string{"done: matriz=", "sombra=7", "marcos="} {
		if !strings.Contains(saida, esperado) {
			t.Fatalf("saída sem %q: %s", esperado, saida)
		}
	}
}

func TestRunFalhaMatrizPendente(t *testing.T) {
	dir := t.TempDir()
	matriz := filepath.Join(dir, "paridade.md")
	conteudo := "| # | Regime | Rota / operação | Java origem | Caso diferencial | Estado |\n|---|---|---|---|---|---|\n| 1 | regular | GET /x | Java | caso | pendente |\n"
	if err := os.WriteFile(matriz, []byte(conteudo), 0o600); err != nil {
		t.Fatalf("escrever matriz: %v", err)
	}
	var stdout, stderr bytes.Buffer
	codigo := run([]string{
		"-matriz", matriz,
		"-next", filepath.Join("..", "..", "NEXT.md"),
		"-janela", filepath.Join("..", "..", "docs", "sombra-janela.json"),
		"-data-referencia", "2026-12-16T12:00:00Z",
	}, &stdout, &stderr, agoraFixa)
	if codigo != 1 {
		t.Fatalf("código=%d, esperado 1; stderr=%s", codigo, stderr.String())
	}
	if !strings.Contains(stderr.String(), "matriz de paridade") {
		t.Fatalf("stderr inesperado: %s", stderr.String())
	}
}

func TestRunDataReferenciaInvalida(t *testing.T) {
	var stdout, stderr bytes.Buffer
	codigo := run([]string{"-data-referencia", "16/12/2026"}, &stdout, &stderr, agoraFixa)
	if codigo != 2 {
		t.Fatalf("código=%d, esperado 2", codigo)
	}
	if !strings.Contains(stderr.String(), "data de referência inválida") {
		t.Fatalf("stderr inesperado: %s", stderr.String())
	}
}

func TestRunArgumentoInesperado(t *testing.T) {
	var stdout, stderr bytes.Buffer
	codigo := run([]string{"sobra"}, &stdout, &stderr, agoraFixa)
	if codigo != 2 {
		t.Fatalf("código=%d, esperado 2", codigo)
	}
}

func TestRunArquivoAusente(t *testing.T) {
	var stdout, stderr bytes.Buffer
	codigo := run([]string{
		"-matriz", filepath.Join(t.TempDir(), "ausente.md"),
		"-next", filepath.Join("..", "..", "NEXT.md"),
		"-janela", filepath.Join("..", "..", "docs", "sombra-janela.json"),
		"-data-referencia", "2026-12-16",
	}, &stdout, &stderr, agoraFixa)
	if codigo != 1 {
		t.Fatalf("código=%d, esperado 1", codigo)
	}
}

func TestResolverReferencia(t *testing.T) {
	if _, err := resolverReferencia("2026-12-16", agoraFixa); err != nil {
		t.Fatalf("data ISO rejeitada: %v", err)
	}
	if _, err := resolverReferencia("2026-12-16T10:00:00Z", agoraFixa); err != nil {
		t.Fatalf("RFC3339 rejeitado: %v", err)
	}
	padrao, err := resolverReferencia("", agoraFixa)
	if err != nil || !padrao.Equal(agoraFixa()) {
		t.Fatalf("padrão inesperado: %v err=%v", padrao, err)
	}
}
