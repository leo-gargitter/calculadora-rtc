package vigia

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	urlGitHubPadrao     = "https://api.github.com"
	limiteRespostaAPI   = 1 << 20
	limitePaginaNT      = 4 << 20
	limitePDFPadrao     = 32 << 20
	limitePDFsPadrao    = 200
	timeoutHTTPPadrao   = 60 * time.Second
	userAgentPadrao     = "calculadora-rtc-vigia"
	chavePrefixoRepo    = "repo:"
	chavePrefixoNT      = "nt:"
	urlPortalNTPadrao   = "https://www.gov.br/nfse/pt-br/biblioteca/documentacao-tecnica/rtc"
	formatoCommitGitHub = "%s/repos/%s/commits?per_page=1"
)

var (
	hrefPDF = regexp.MustCompile(`(?i)href\s*=\s*["']([^"']+?\.pdf(?:\?[^"']*)?)["']`)
)

// FonteRepos coleta o commit mais recente de cada repositório Java no GitHub.
type FonteRepos struct {
	Repos   []string
	URLBase string
	Token   string
	Cliente *http.Client
}

// Nome identifica a fonte nos relatórios e no estado.
func (FonteRepos) Nome() string { return "repos-java" }

// Coletar consulta a API de commits (per_page=1) para cada repositório.
func (f FonteRepos) Coletar(ctx context.Context) (map[string]string, error) {
	if len(f.Repos) == 0 {
		return nil, errors.New("nenhum repositório configurado")
	}
	cliente := clienteHTTP(f.Cliente)
	base := strings.TrimRight(strings.TrimSpace(f.URLBase), "/")
	if base == "" {
		base = urlGitHubPadrao
	}
	assinaturas := make(map[string]string, len(f.Repos))
	for _, repo := range f.Repos {
		repo = strings.TrimSpace(repo)
		partes := strings.Split(repo, "/")
		if len(partes) != 2 || partes[0] == "" || partes[1] == "" {
			return nil, fmt.Errorf("repositório inválido: %q", repo)
		}
		endereco := fmt.Sprintf(formatoCommitGitHub, base, repo)
		requisicao, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco, nil)
		if err != nil {
			return nil, err
		}
		cabecalhosGitHub(requisicao, f.Token)
		corpo, status, err := executar(cliente, requisicao, limiteRespostaAPI)
		if err != nil {
			return nil, fmt.Errorf("consultar %s: %w", repo, err)
		}
		if status < http.StatusOK || status >= http.StatusMultipleChoices {
			return nil, fmt.Errorf("consultar %s: HTTP %d", repo, status)
		}
		var commits []struct {
			SHA string `json:"sha"`
		}
		if err := json.Unmarshal(corpo, &commits); err != nil {
			return nil, fmt.Errorf("resposta de commits inválida para %s: %w", repo, err)
		}
		if len(commits) == 0 || strings.TrimSpace(commits[0].SHA) == "" {
			return nil, fmt.Errorf("nenhum commit retornado para %s", repo)
		}
		assinaturas[chavePrefixoRepo+repo] = strings.TrimSpace(commits[0].SHA)
	}
	return assinaturas, nil
}

// FonteNTs coleta os PDFs das NTs publicados nas páginas do portal e usa o
// SHA-256 de cada arquivo como assinatura.
type FonteNTs struct {
	Paginas      []string
	Cliente      *http.Client
	LimitePagina int64
	LimitePDF    int64
	LimitePDFs   int
}

// Nome identifica a fonte nos relatórios e no estado.
func (FonteNTs) Nome() string { return "nts-portal" }

// Coletar baixa as páginas de listagem, descobre links .pdf e calcula o hash
// SHA-256 de cada PDF. Qualquer falha de rede, HTTP ou tamanho aborta a coleta.
func (f FonteNTs) Coletar(ctx context.Context) (map[string]string, error) {
	paginas := make([]string, 0, len(f.Paginas))
	for _, pagina := range f.Paginas {
		if pagina = strings.TrimSpace(pagina); pagina != "" {
			paginas = append(paginas, pagina)
		}
	}
	if len(paginas) == 0 {
		return nil, errors.New("nenhuma página de NT configurada")
	}
	cliente := clienteHTTP(f.Cliente)
	limitePagina := f.LimitePagina
	if limitePagina <= 0 {
		limitePagina = limitePaginaNT
	}
	limitePDF := f.LimitePDF
	if limitePDF <= 0 {
		limitePDF = limitePDFPadrao
	}
	limitePDFs := f.LimitePDFs
	if limitePDFs <= 0 {
		limitePDFs = limitePDFsPadrao
	}

	links := map[string]struct{}{}
	for _, pagina := range paginas {
		requisicao, err := http.NewRequestWithContext(ctx, http.MethodGet, pagina, nil)
		if err != nil {
			return nil, err
		}
		requisicao.Header.Set("Accept", "text/html,application/xhtml+xml")
		requisicao.Header.Set("User-Agent", userAgentPadrao)
		conteudo, status, err := executar(cliente, requisicao, limitePagina)
		if err != nil {
			return nil, fmt.Errorf("baixar página %s: %w", pagina, err)
		}
		if status < http.StatusOK || status >= http.StatusMultipleChoices {
			return nil, fmt.Errorf("baixar página %s: HTTP %d", pagina, status)
		}
		for _, link := range extrairLinksPDF(pagina, conteudo) {
			links[link] = struct{}{}
		}
	}
	if len(links) == 0 {
		return nil, errors.New("nenhum PDF de NT encontrado nas páginas configuradas")
	}
	if len(links) > limitePDFs {
		return nil, fmt.Errorf("limite de PDFs excedido: %d > %d", len(links), limitePDFs)
	}

	ordenados := make([]string, 0, len(links))
	for link := range links {
		ordenados = append(ordenados, link)
	}
	sort.Strings(ordenados)

	assinaturas := make(map[string]string, len(ordenados))
	for _, link := range ordenados {
		hash, err := f.hashPDF(ctx, cliente, link, limitePDF)
		if err != nil {
			return nil, fmt.Errorf("baixar PDF %s: %w", link, err)
		}
		assinaturas[chavePrefixoNT+link] = hash
	}
	return assinaturas, nil
}

func (f FonteNTs) hashPDF(ctx context.Context, cliente *http.Client, link string, limite int64) (string, error) {
	requisicao, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return "", err
	}
	requisicao.Header.Set("Accept", "application/pdf,*/*")
	requisicao.Header.Set("User-Agent", userAgentPadrao)
	corpo, status, err := executar(cliente, requisicao, limite)
	if err != nil {
		return "", err
	}
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return "", fmt.Errorf("HTTP %d", status)
	}
	if len(corpo) == 0 {
		return "", errors.New("PDF vazio")
	}
	soma := sha256.Sum256(corpo)
	return hex.EncodeToString(soma[:]), nil
}

func extrairLinksPDF(pagina string, conteudo []byte) []string {
	base, err := url.Parse(strings.TrimSpace(pagina))
	if err != nil {
		return nil
	}
	vistos := map[string]struct{}{}
	for _, encontrado := range hrefPDF.FindAllSubmatch(conteudo, -1) {
		if len(encontrado) < 2 {
			continue
		}
		bruto := strings.TrimSpace(html.UnescapeString(string(encontrado[1])))
		if bruto == "" {
			continue
		}
		referencia, err := url.Parse(bruto)
		if err != nil {
			continue
		}
		resolvida := base.ResolveReference(referencia)
		if resolvida.Scheme != "http" && resolvida.Scheme != "https" {
			continue
		}
		resolvida.Fragment = ""
		vistos[resolvida.String()] = struct{}{}
	}
	links := make([]string, 0, len(vistos))
	for link := range vistos {
		links = append(links, link)
	}
	sort.Strings(links)
	return links
}

func clienteHTTP(cliente *http.Client) *http.Client {
	if cliente != nil {
		return cliente
	}
	return &http.Client{Timeout: timeoutHTTPPadrao}
}

func cabecalhosGitHub(requisicao *http.Request, token string) {
	requisicao.Header.Set("Accept", "application/vnd.github+json")
	requisicao.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	requisicao.Header.Set("User-Agent", userAgentPadrao)
	if token = strings.TrimSpace(token); token != "" {
		requisicao.Header.Set("Authorization", "Bearer "+token)
	}
}

func executar(cliente *http.Client, requisicao *http.Request, limite int64) ([]byte, int, error) {
	resposta, err := cliente.Do(requisicao)
	if err != nil {
		return nil, 0, err
	}
	defer resposta.Body.Close()
	if limite > 0 {
		dados, err := io.ReadAll(io.LimitReader(resposta.Body, limite+1))
		if err != nil {
			return nil, resposta.StatusCode, err
		}
		if int64(len(dados)) > limite {
			return nil, resposta.StatusCode, fmt.Errorf("resposta excede limite de %d bytes", limite)
		}
		return dados, resposta.StatusCode, nil
	}
	dados, err := io.ReadAll(resposta.Body)
	if err != nil {
		return nil, resposta.StatusCode, err
	}
	return dados, resposta.StatusCode, nil
}

// PaginaNTPadrao devolve a página pública de documentação técnica RTC usada
// como fonte padrão quando nenhuma URL é configurada.
func PaginaNTPadrao() string { return urlPortalNTPadrao }
