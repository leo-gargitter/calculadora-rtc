package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunModoCuradoGravaRelatorio(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	code := run([]string{
		"-modo", "curado",
		"-base-dir", "../..",
		"-relatorio-dir", dir,
		"-regular-url", "",
		"-simples-url", "",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("código=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("divergentes=0")) {
		t.Fatalf("saída inesperada: %s", stdout.String())
	}
	for _, nome := range []string{"diferencial.json", "diferencial.md"} {
		if _, err := os.Stat(filepath.Join(dir, nome)); err != nil {
			t.Fatalf("relatório %s ausente: %v", nome, err)
		}
	}
}

func TestRunRejeitaModoInvalido(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-modo", "outro"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("código=%d stderr=%s", code, stderr.String())
	}
}
