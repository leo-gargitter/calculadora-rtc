package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestExecutarBaselineMudancaEIssue(t *testing.T) {
	var mu sync.Mutex
	sha := "111"
	pdf := "%PDF-1.4 versao 1"
	issues := []map[string]any{}

	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/repos/ReceitaFederal/calculadora-rtc/commits":
			_ = json.NewEncoder(w).Encode([]map[string]string{{"sha": sha}})
		case r.URL.Path == "/nts":
			_, _ = io.WriteString(w, `<a href="/arquivos/nt.pdf">NT</a>`)
		case r.URL.Path == "/arquivos/nt.pdf":
			_, _ = io.WriteString(w, pdf)
		case r.Method == http.MethodGet && r.URL.Path == "/repos/leo/calculadora-rtc/issues":
			_ = json.NewEncoder(w).Encode(issues)
		case r.Method == http.MethodPost && r.URL.Path == "/repos/leo/calculadora-rtc/issues":
			var payload map[string]any
			_ = json.NewDecoder(r.Body).Decode(&payload)
			issues = append(issues, map[string]any{"number": 5, "title": payload["title"]})
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"number":5}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer servidor.Close()

	estado := filepath.Join(t.TempDir(), "estado.json")
	ambiente := map[string]string{
		"GITHUB_API_URL":   servidor.URL,
		"VIGIA_REPOS":      "ReceitaFederal/calculadora-rtc",
		"VIGIA_NT_PAGINAS": servidor.URL + "/nts",
	}
	obter := func(chave string) string { return ambiente[chave] }

	var stdout, stderr bytes.Buffer
	args := []string{
		"-estado", estado,
		"-gravar-estado",
		"-repositorio", "leo/calculadora-rtc",
		"-token", "segredo",
		"-abrir-issue",
	}
	if codigo := executar(context.Background(), args, obter, &stdout, &stderr); codigo != 0 {
		t.Fatalf("baseline código=%d stderr=%s", codigo, stderr.String())
	}
	if _, err := os.Stat(estado); err != nil {
		t.Fatalf("estado não gravado: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("baseline não deveria abrir issue: %v", issues)
	}
	if strings.Contains(stdout.String(), "segredo") || strings.Contains(stderr.String(), "segredo") {
		t.Fatal("token vazou na saída")
	}

	mu.Lock()
	sha = "222"
	pdf = "%PDF-1.4 versao 2"
	mu.Unlock()
	stdout.Reset()
	stderr.Reset()
	if codigo := executar(context.Background(), args, obter, &stdout, &stderr); codigo != 0 {
		t.Fatalf("mudança código=%d stderr=%s", codigo, stderr.String())
	}
	if !strings.Contains(stdout.String(), "issue #5 criada") {
		t.Fatalf("stdout=%s", stdout.String())
	}
	if len(issues) != 1 {
		t.Fatalf("issues=%v", issues)
	}
	if strings.Contains(stdout.String(), "segredo") || strings.Contains(stderr.String(), "segredo") {
		t.Fatal("token vazou na saída")
	}

	stdout.Reset()
	stderr.Reset()
	if codigo := executar(context.Background(), args, obter, &stdout, &stderr); codigo != 0 {
		t.Fatalf("sem mudança código=%d stderr=%s", codigo, stderr.String())
	}
	if !strings.Contains(stdout.String(), "nenhuma mudança") {
		t.Fatalf("stdout=%s", stdout.String())
	}
}

func TestExecutarFlagInvalida(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if codigo := executar(context.Background(), []string{"-desconhecida"}, func(string) string { return "" }, &stdout, &stderr); codigo != 2 {
		t.Fatalf("código=%d", codigo)
	}
	if codigo := executar(context.Background(), []string{"sobra"}, func(string) string { return "" }, &stdout, &stderr); codigo != 2 {
		t.Fatalf("código argumento=%d", codigo)
	}
	if codigo := executar(context.Background(), []string{"-h"}, func(string) string { return "" }, &stdout, &stderr); codigo != 0 {
		t.Fatalf("código help=%d", codigo)
	}
}
