package vigia

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestFonteReposColetaCommits(t *testing.T) {
	var auth, agente string
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/ReceitaFederal/calculadora-rtc/commits" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("per_page") != "1" {
			t.Errorf("per_page=%q", r.URL.Query().Get("per_page"))
		}
		auth = r.Header.Get("Authorization")
		agente = r.Header.Get("User-Agent")
		_ = json.NewEncoder(w).Encode([]struct {
			SHA string `json:"sha"`
		}{{SHA: "abc123"}})
	}))
	defer servidor.Close()

	fonte := FonteRepos{
		Repos:   []string{"ReceitaFederal/calculadora-rtc"},
		URLBase: servidor.URL,
		Token:   "segredo",
		Cliente: servidor.Client(),
	}
	assinaturas, err := fonte.Coletar(context.Background())
	if err != nil {
		t.Fatalf("coletar: %v", err)
	}
	if got := assinaturas["repo:ReceitaFederal/calculadora-rtc"]; got != "abc123" {
		t.Fatalf("assinatura=%q", got)
	}
	if auth != "Bearer segredo" {
		t.Fatalf("authorization=%q", auth)
	}
	if agente == "" {
		t.Fatal("user-agent ausente")
	}

	if _, err := (FonteRepos{}).Coletar(context.Background()); err == nil {
		t.Fatal("esperava erro sem repositórios")
	}
	if _, err := (FonteRepos{Repos: []string{"invalido"}, URLBase: servidor.URL}).Coletar(context.Background()); err == nil {
		t.Fatal("esperava erro de repositório inválido")
	}
}

func TestFonteReposErroHTTP(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limit", http.StatusForbidden)
	}))
	defer servidor.Close()
	fonte := FonteRepos{
		Repos:   []string{"ReceitaFederal/calculadora-simples"},
		URLBase: servidor.URL,
		Cliente: servidor.Client(),
	}
	if _, err := fonte.Coletar(context.Background()); err == nil || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("erro=%v", err)
	}
}

func TestFonteNTsExtraiPDFsEConfereHash(t *testing.T) {
	conteudoPDF := []byte("%PDF-1.4 conteudo da NT")
	var pdfsBaixados atomic.Int32
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rtc":
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, `<html><body>
<a href="/arquivos/nt-009.pdf">NT 009</a>
<a href='/arquivos/nt-009.pdf#pagina=2'>duplicada</a>
<a href="https://outro.example/nt-010.PDF?versao=1&amp;download=1">NT 010</a>
<a href="/rtc">página</a>
</body></html>`)
		case "/arquivos/nt-009.pdf":
			pdfsBaixados.Add(1)
			_, _ = w.Write(conteudoPDF)
		case "/nt-010.PDF":
			if r.URL.Query().Get("versao") != "1" || r.URL.Query().Get("download") != "1" {
				t.Errorf("query do link não preservada: %s", r.URL.RawQuery)
			}
			pdfsBaixados.Add(1)
			_, _ = w.Write([]byte("%PDF-1.4 outra NT"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer servidor.Close()
	original := servidor.Client()
	transporte := original.Transport
	servidor.Client().Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "outro.example" {
			req = req.Clone(req.Context())
			req.URL.Scheme = "http"
			req.URL.Host = strings.TrimPrefix(servidor.URL, "http://")
		}
		return transporte.RoundTrip(req)
	})

	fonte := FonteNTs{Paginas: []string{servidor.URL + "/rtc"}, Cliente: servidor.Client()}
	assinaturas, err := fonte.Coletar(context.Background())
	if err != nil {
		t.Fatalf("coletar: %v", err)
	}
	soma := sha256.Sum256(conteudoPDF)
	esperado := hex.EncodeToString(soma[:])
	if got := assinaturas["nt:"+servidor.URL+"/arquivos/nt-009.pdf"]; got != esperado {
		t.Fatalf("hash=%q esperado=%q", got, esperado)
	}
	chaveOutro := "nt:https://outro.example/nt-010.PDF?versao=1&download=1"
	if _, ok := assinaturas[chaveOutro]; !ok {
		t.Fatalf("chave normalizada ausente: %v", assinaturas)
	}
	if len(assinaturas) != 2 {
		t.Fatalf("assinaturas=%v", assinaturas)
	}
	if pdfsBaixados.Load() != 2 {
		t.Fatalf("downloads=%d", pdfsBaixados.Load())
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestFonteNTsSemPDFsOuErro(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/vazia":
			_, _ = io.WriteString(w, "<html>sem PDFs</html>")
		case "/erro":
			http.Error(w, "falhou", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer servidor.Close()

	if _, err := (FonteNTs{Paginas: []string{servidor.URL + "/vazia"}, Cliente: servidor.Client()}).Coletar(context.Background()); err == nil {
		t.Fatal("esperava erro sem PDFs")
	}
	if _, err := (FonteNTs{Paginas: []string{servidor.URL + "/erro"}, Cliente: servidor.Client()}).Coletar(context.Background()); err == nil {
		t.Fatal("esperava erro HTTP")
	}
	if _, err := (FonteNTs{}).Coletar(context.Background()); err == nil {
		t.Fatal("esperava erro sem páginas")
	}
}

func TestCompararEIssueDeterministicos(t *testing.T) {
	if mudancas := Comparar(nil, map[string]string{"a": "1"}); len(mudancas) != 0 {
		t.Fatalf("baseline não deveria gerar mudanças: %+v", mudancas)
	}
	anterior := map[string]string{
		"repo:x":   "aaa",
		"nt:y.pdf": "bbb",
		"nt:z.pdf": "ccc",
	}
	atual := map[string]string{
		"repo:x":   "aaa2",
		"nt:y.pdf": "bbb",
		"nt:w.pdf": "ddd",
	}
	mudancas := Comparar(anterior, atual)
	if len(mudancas) != 3 {
		t.Fatalf("mudanças=%+v", mudancas)
	}
	esperado := []Mudanca{
		{Chave: "nt:w.pdf", Tipo: "novo", HashAtual: "ddd"},
		{Chave: "nt:z.pdf", Tipo: "removido", HashAnterior: "ccc"},
		{Chave: "repo:x", Tipo: "alterado", HashAnterior: "aaa", HashAtual: "aaa2"},
	}
	for i := range esperado {
		if mudancas[i] != esperado[i] {
			t.Fatalf("mudança %d=%+v esperado=%+v", i, mudancas[i], esperado[i])
		}
	}
	corpo := CorpoIssue(mudancas)
	for _, trecho := range []string{"**novo**", "**removido**", "**alterado**", "`nt:w.pdf`", "aaa2"} {
		if !strings.Contains(corpo, trecho) {
			t.Fatalf("corpo sem %q:\n%s", trecho, corpo)
		}
	}
}

func TestEstadoRoundTripEFalhas(t *testing.T) {
	diretorio := t.TempDir()
	caminho := filepath.Join(diretorio, "sub", "estado.json")
	if _, existe, err := CarregarEstado(caminho); err != nil || existe {
		t.Fatalf("estado inexistente: existe=%v err=%v", existe, err)
	}
	estado := Estado{Fontes: map[string]string{"repo:x": "sha", "nt:y": "hash"}}
	if err := SalvarEstado(caminho, estado); err != nil {
		t.Fatalf("salvar: %v", err)
	}
	lido, existe, err := CarregarEstado(caminho)
	if err != nil || !existe {
		t.Fatalf("carregar: existe=%v err=%v", existe, err)
	}
	if lido.Versao != VersaoEstado || len(lido.Fontes) != 2 || lido.Fontes["repo:x"] != "sha" {
		t.Fatalf("estado lido=%+v", lido)
	}
	if _, _, err := CarregarEstado(""); err == nil {
		t.Fatal("esperava erro de caminho vazio")
	}
	if err := SalvarEstado("", estado); err == nil {
		t.Fatal("esperava erro ao salvar sem caminho")
	}
	ruim := filepath.Join(diretorio, "ruim.json")
	if err := os.WriteFile(ruim, []byte(`{"versao":99,"fontes":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CarregarEstado(ruim); err == nil {
		t.Fatal("esperava erro de versão")
	}
}

func TestClienteIssueAbreSemDuplicar(t *testing.T) {
	var criadas, listadas atomic.Int32
	var payloadRecebido struct {
		Titulo  string   `json:"title"`
		Corpo   string   `json:"body"`
		Rotulos []string `json:"labels"`
	}
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token" {
			t.Errorf("authorization=%q", r.Header.Get("Authorization"))
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/leo/calculadora-rtc/issues":
			listadas.Add(1)
			if criadas.Load() > 0 {
				_, _ = io.WriteString(w, `[{"number":9,"title":"[vigia-upstream] Mudanças detectadas no upstream"}]`)
				return
			}
			_, _ = io.WriteString(w, `[]`)
		case r.Method == http.MethodPost && r.URL.Path == "/repos/leo/calculadora-rtc/issues":
			if err := json.NewDecoder(r.Body).Decode(&payloadRecebido); err != nil {
				t.Errorf("decode: %v", err)
			}
			criadas.Add(1)
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"number":7}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer servidor.Close()

	cliente := &ClienteIssue{
		APIBase:     servidor.URL,
		Repositorio: "leo/calculadora-rtc",
		Token:       "token",
		Cliente:     servidor.Client(),
	}
	numero, criada, err := cliente.Abrir(context.Background(), TituloIssuePadrao, "corpo", []string{"upstream"})
	if err != nil || !criada || numero != 7 {
		t.Fatalf("abrir: numero=%d criada=%v err=%v", numero, criada, err)
	}
	if payloadRecebido.Titulo != TituloIssuePadrao || payloadRecebido.Corpo != "corpo" || len(payloadRecebido.Rotulos) != 1 {
		t.Fatalf("payload=%+v", payloadRecebido)
	}
	numero, criada, err = cliente.Abrir(context.Background(), TituloIssuePadrao, "corpo", nil)
	if err != nil || criada || numero != 9 {
		t.Fatalf("segunda abertura: numero=%d criada=%v err=%v", numero, criada, err)
	}
	if criadas.Load() != 1 || listadas.Load() != 2 {
		t.Fatalf("criadas=%d listadas=%d", criadas.Load(), listadas.Load())
	}
	if _, _, err := (&ClienteIssue{Repositorio: "invalido"}).Abrir(context.Background(), "t", "c", nil); err == nil {
		t.Fatal("esperava erro de repositório inválido")
	}
}

type fonteFake struct {
	nome    string
	valores map[string]string
	err     error
}

func (f *fonteFake) Nome() string { return f.nome }
func (f *fonteFake) Coletar(context.Context) (map[string]string, error) {
	return f.valores, f.err
}

func TestExecutarBaselineMudancaEGravarEstado(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "estado.json")
	fonte := &fonteFake{nome: "fake", valores: map[string]string{"repo:x": "sha1"}}
	op := Opcoes{EstadoPath: caminho, Fontes: []Fonte{fonte}, GravarEstado: true}

	resultado, err := Executar(context.Background(), op)
	if err != nil {
		t.Fatalf("baseline: %v", err)
	}
	if !resultado.Baseline || len(resultado.Mudancas) != 0 || !resultado.EstadoGravado {
		t.Fatalf("resultado baseline=%+v", resultado)
	}

	fonte.valores = map[string]string{"repo:x": "sha2"}
	resultado, err = Executar(context.Background(), op)
	if err != nil {
		t.Fatalf("mudança: %v", err)
	}
	if resultado.Baseline || len(resultado.Mudancas) != 1 || resultado.Mudancas[0].Tipo != "alterado" {
		t.Fatalf("resultado mudança=%+v", resultado)
	}
	lido, _, err := CarregarEstado(caminho)
	if err != nil || lido.Fontes["repo:x"] != "sha2" {
		t.Fatalf("estado após mudança=%+v err=%v", lido, err)
	}

	fonte.valores = map[string]string{"repo:x": "sha2"}
	resultado, err = Executar(context.Background(), op)
	if err != nil {
		t.Fatalf("sem mudança: %v", err)
	}
	if len(resultado.Mudancas) != 0 || resultado.EstadoGravado {
		t.Fatalf("resultado sem mudança=%+v", resultado)
	}

	fonte.err = errors.New("fora do ar")
	if _, err := Executar(context.Background(), op); err == nil {
		t.Fatal("esperava erro da fonte")
	}
	if _, err := Executar(context.Background(), Opcoes{Fontes: []Fonte{fonte}, AbrirIssue: true}); err == nil {
		t.Fatal("esperava erro da fonte")
	}
}

func TestExecutarAbreIssueApenasComMudanca(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "estado.json")
	if err := SalvarEstado(caminho, Estado{Fontes: map[string]string{"repo:x": "sha1"}}); err != nil {
		t.Fatal(err)
	}
	fonte := &fonteFake{nome: "fake", valores: map[string]string{"repo:x": "sha2"}}
	cliente := &ClienteIssue{APIBase: "http://127.0.0.1", Repositorio: "leo/rtc"}
	// Cliente com transporte de teste para não tocar a rede.
	var recebeuCorpo string
	cliente.Cliente = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		var corpo string
		if req.Method == http.MethodGet {
			corpo = `[]`
		} else {
			dados, _ := io.ReadAll(req.Body)
			recebeuCorpo = string(dados)
			return &http.Response{
				StatusCode: http.StatusCreated,
				Body:       io.NopCloser(strings.NewReader(`{"number":12}`)),
				Header:     http.Header{},
				Request:    req,
			}, nil
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(corpo)),
			Header:     http.Header{},
			Request:    req,
		}, nil
	})}
	resultado, err := Executar(context.Background(), Opcoes{
		EstadoPath:   caminho,
		Fontes:       []Fonte{fonte},
		ClienteIssue: cliente,
		AbrirIssue:   true,
		GravarEstado: true,
	})
	if err != nil {
		t.Fatalf("executar: %v", err)
	}
	if !resultado.IssueCriada || resultado.IssueNumero != 12 {
		t.Fatalf("issue=%+v", resultado)
	}
	if !strings.Contains(recebeuCorpo, TituloIssuePadrao) || !strings.Contains(recebeuCorpo, "repo:x") {
		t.Fatalf("corpo da issue=%s", recebeuCorpo)
	}
	fonte.valores = map[string]string{"repo:x": "sha3"}
	if _, err := Executar(context.Background(), Opcoes{EstadoPath: caminho, Fontes: []Fonte{fonte}, AbrirIssue: true}); err == nil {
		t.Fatal("esperava erro sem cliente de issue")
	}
	if _, err := Executar(context.Background(), Opcoes{}); err == nil {
		t.Fatal("esperava erro sem fontes")
	}
}
