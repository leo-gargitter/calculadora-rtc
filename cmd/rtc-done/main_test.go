package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const historicoSeteDias = `[
  {"dia":"2026-12-09","chamadas":42,"divergencias":0},
  {"dia":"2026-12-10","chamadas":42,"divergencias":0},
  {"dia":"2026-12-11","chamadas":42,"divergencias":0},
  {"dia":"2026-12-12","chamadas":42,"divergencias":0},
  {"dia":"2026-12-13","chamadas":42,"divergencias":0},
  {"dia":"2026-12-14","chamadas":42,"divergencias":0},
  {"dia":"2026-12-15","chamadas":42,"divergencias":0}
]`

func escreverArquivo(t *testing.T, nome, conteudo string) string {
	t.Helper()
	caminho := filepath.Join(t.TempDir(), nome)
	if err := os.WriteFile(caminho, []byte(conteudo), 0o600); err != nil {
		t.Fatalf("escrever %s: %v", nome, err)
	}
	return caminho
}

func TestExecutarAprovaDone(t *testing.T) {
	historico := escreverArquivo(t, "sombra.json", historicoSeteDias)
	var saida, erro bytes.Buffer
	codigo := executar([]string{
		"-matriz", filepath.Join("..", "..", "docs", "paridade.md"),
		"-sombra-historico", historico,
		"-fim-sombra", "2026-12-15",
		"-race-limpo",
		"-staticcheck-limpo",
	}, &saida, &erro)
	if codigo != 0 {
		t.Fatalf("código=%d erro=%s saída=%s", codigo, erro.String(), saida.String())
	}
	if !strings.Contains(saida.String(), `"aprovado": true`) {
		t.Fatalf("saída inesperada: %s", saida.String())
	}
}

func TestExecutarReprovaSemJanelaCompleta(t *testing.T) {
	historico := escreverArquivo(t, "sombra.json", strings.Replace(historicoSeteDias, `{"dia":"2026-12-09","chamadas":42,"divergencias":0},`, "", 1))
	var saida, erro bytes.Buffer
	codigo := executar([]string{
		"-matriz", filepath.Join("..", "..", "docs", "paridade.md"),
		"-sombra-historico", historico,
		"-fim-sombra", "2026-12-15",
		"-race-limpo",
		"-staticcheck-limpo",
	}, &saida, &erro)
	if codigo != 1 {
		t.Fatalf("código=%d erro=%s saída=%s", codigo, erro.String(), saida.String())
	}
	if !strings.Contains(saida.String(), `"aprovado": false`) {
		t.Fatalf("saída inesperada: %s", saida.String())
	}
}

func TestExecutarExigeArgumentos(t *testing.T) {
	var saida, erro bytes.Buffer
	if codigo := executar([]string{}, &saida, &erro); codigo != 2 {
		t.Fatalf("código=%d", codigo)
	}
	if !strings.Contains(erro.String(), "sombra-historico") {
		t.Fatalf("erro inesperado: %s", erro.String())
	}
}
