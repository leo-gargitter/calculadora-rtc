package api

import (
	"bufio"
	"os"
	"regexp"
	"strings"
	"testing"
)

func lerRotasOpenAPI(t *testing.T, caminho string) map[string]bool {
	t.Helper()
	arquivo, err := os.Open(caminho)
	if err != nil {
		t.Fatalf("abrir %s: %v", caminho, err)
	}
	defer arquivo.Close()

	rotas := make(map[string]bool)
	dentroPaths := false
	caminhoAtual := ""
	scanner := bufio.NewScanner(arquivo)
	for scanner.Scan() {
		linha := scanner.Text()
		trimmed := strings.TrimSpace(linha)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if linha == "paths:" {
			dentroPaths = true
			continue
		}
		if !dentroPaths {
			continue
		}
		if !strings.HasPrefix(linha, " ") {
			break
		}
		indent := len(linha) - len(strings.TrimLeft(linha, " "))
		if indent == 2 && strings.HasSuffix(trimmed, ":") {
			caminhoAtual = strings.Trim(strings.TrimSuffix(trimmed, ":"), "'\"")
			continue
		}
		if indent == 4 && caminhoAtual != "" && strings.HasSuffix(trimmed, ":") {
			metodo := strings.ToUpper(strings.TrimSuffix(trimmed, ":"))
			switch metodo {
			case "GET", "POST", "PUT", "DELETE", "PATCH":
				rotas[metodo+" "+caminhoAtual] = true
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("ler %s: %v", caminho, err)
	}
	if len(rotas) == 0 {
		t.Fatalf("nenhuma rota encontrada em %s", caminho)
	}
	return rotas
}

var linhaParidade = regexp.MustCompile(`^\|\s*\d+\s*\|[^|]*\|\s*(GET|POST|PUT|DELETE|PATCH)\s+(\S+)\s*\|`)

func lerRotasMatriz(t *testing.T, caminho string) map[string]bool {
	t.Helper()
	arquivo, err := os.Open(caminho)
	if err != nil {
		t.Fatalf("abrir %s: %v", caminho, err)
	}
	defer arquivo.Close()

	rotas := make(map[string]bool)
	scanner := bufio.NewScanner(arquivo)
	for scanner.Scan() {
		achados := linhaParidade.FindStringSubmatch(strings.TrimSpace(scanner.Text()))
		if achados == nil {
			continue
		}
		chave := strings.ToUpper(achados[1]) + " " + achados[2]
		if rotas[chave] {
			t.Fatalf("linha duplicada na matriz: %s", chave)
		}
		rotas[chave] = true
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("ler %s: %v", caminho, err)
	}
	return rotas
}

func TestParidadeOpenAPIxMatriz(t *testing.T) {
	rotasOpenAPI := lerRotasOpenAPI(t, "../../openapi.yaml")
	rotasMatriz := lerRotasMatriz(t, "../../docs/paridade.md")

	for rota := range rotasOpenAPI {
		if !rotasMatriz[rota] {
			t.Errorf("rota do openapi.yaml sem linha em docs/paridade.md: %s", rota)
		}
	}
	for rota := range rotasMatriz {
		if !rotasOpenAPI[rota] {
			t.Errorf("linha de docs/paridade.md sem rota no openapi.yaml: %s", rota)
		}
	}

	rotasCodigo := make(map[string]bool)
	for _, rota := range RotasTodas() {
		rotasCodigo[rota.Metodo+" "+rota.Caminho] = true
	}
	for rota := range rotasOpenAPI {
		if !rotasCodigo[rota] {
			t.Errorf("rota do openapi.yaml não registrada em internal/api: %s", rota)
		}
	}
	for rota := range rotasCodigo {
		if !rotasOpenAPI[rota] {
			t.Errorf("rota registrada em internal/api fora do openapi.yaml: %s", rota)
		}
	}
}
