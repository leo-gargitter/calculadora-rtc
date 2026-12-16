// Command rtc-vigia monitora os repositórios Java oficiais e os PDFs das NTs,
// compara com a linha de base e abre issue quando detecta mudanças.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/vigia"
)

func main() {
	os.Exit(executar(context.Background(), os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

func executar(ctx context.Context, args []string, obter func(string) string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rtc-vigia", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, `Uso: rtc-vigia [flags]

Monitora os repositórios Java da Receita e os PDFs das NTs e abre issue quando algo muda.

Flags:
  -estado ARQUIVO          linha de base (padrão: VIGIA_ESTADO ou .github/vigia/estado.json)
  -gravar-estado           grava a linha de base ao final (padrão: VIGIA_GRAVAR_ESTADO)
  -abrir-issue             abre issue no GitHub quando houver mudança (padrão: VIGIA_ABRIR_ISSUE)
  -repos LISTA             repositórios owner/repo separados por vírgula
  -nt-paginas LISTA        páginas HTML com links de PDFs das NTs separadas por vírgula
  -github-api URL          base da API do GitHub (padrão: GITHUB_API_URL ou https://api.github.com)
  -repositorio OWNER/REPO  repositório onde a issue será aberta (padrão: GITHUB_REPOSITORY)
  -token TOKEN             token do GitHub (padrão: GITHUB_TOKEN)
`)
	}
	estadoPadrao := valorOu(obter, "VIGIA_ESTADO", ".github/vigia/estado.json")
	reposPadrao := valorOu(obter, "VIGIA_REPOS", "ReceitaFederal/calculadora-rtc,ReceitaFederal/calculadora-simples")
	paginasPadrao := valorOu(obter, "VIGIA_NT_PAGINAS", vigia.PaginaNTPadrao())
	apiPadrao := valorOu(obter, "GITHUB_API_URL", "https://api.github.com")
	repositorioPadrao := strings.TrimSpace(obter("GITHUB_REPOSITORY"))
	tokenPadrao := strings.TrimSpace(obter("GITHUB_TOKEN"))

	estado := fs.String("estado", estadoPadrao, "arquivo da linha de base")
	gravar := fs.Bool("gravar-estado", booleanoOu(obter, "VIGIA_GRAVAR_ESTADO", false), "grava o estado")
	abrirIssue := fs.Bool("abrir-issue", booleanoOu(obter, "VIGIA_ABRIR_ISSUE", false), "abre issue quando houver mudança")
	repos := fs.String("repos", reposPadrao, "repositórios Java separados por vírgula")
	paginas := fs.String("nt-paginas", paginasPadrao, "páginas de NTs separadas por vírgula")
	api := fs.String("github-api", apiPadrao, "base da API do GitHub")
	repositorio := fs.String("repositorio", repositorioPadrao, "repositório da issue")
	token := fs.String("token", tokenPadrao, "token do GitHub")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "rtc-vigia: argumento inesperado %q\n", fs.Arg(0))
		return 2
	}

	clienteHTTP := &http.Client{Timeout: 60 * time.Second}
	fontes := []vigia.Fonte{
		vigia.FonteRepos{
			Repos:   separarLista(*repos),
			URLBase: *api,
			Token:   *token,
			Cliente: clienteHTTP,
		},
		vigia.FonteNTs{
			Paginas: separarLista(*paginas),
			Cliente: clienteHTTP,
		},
	}

	opcoes := vigia.Opcoes{
		EstadoPath:   *estado,
		Fontes:       fontes,
		AbrirIssue:   *abrirIssue,
		GravarEstado: *gravar,
	}
	if *abrirIssue {
		opcoes.ClienteIssue = &vigia.ClienteIssue{
			APIBase:     *api,
			Repositorio: *repositorio,
			Token:       *token,
			Cliente:     clienteHTTP,
		}
	}

	resultado, err := vigia.Executar(ctx, opcoes)
	if err != nil {
		fmt.Fprintf(stderr, "rtc-vigia: %v\n", err)
		return 1
	}
	if resultado.Baseline {
		fmt.Fprintf(stdout, "vigia: linha de base registrada com %d assinaturas\n", len(resultado.Estado.Fontes))
	} else if len(resultado.Mudancas) == 0 {
		fmt.Fprintln(stdout, "vigia: nenhuma mudança detectada")
	} else {
		for _, mudanca := range resultado.Mudancas {
			fmt.Fprintf(stdout, "vigia: %s %s\n", mudanca.Tipo, mudanca.Chave)
		}
	}
	if resultado.IssueNumero > 0 {
		situacao := "já existia"
		if resultado.IssueCriada {
			situacao = "criada"
		}
		fmt.Fprintf(stdout, "vigia: issue #%d %s\n", resultado.IssueNumero, situacao)
	}
	if resultado.EstadoGravado {
		fmt.Fprintf(stdout, "vigia: estado gravado em %s\n", *estado)
	}
	return 0
}

func separarLista(valor string) []string {
	var itens []string
	for _, parte := range strings.Split(valor, ",") {
		if parte = strings.TrimSpace(parte); parte != "" {
			itens = append(itens, parte)
		}
	}
	return itens
}

func valorOu(obter func(string) string, chave, padrao string) string {
	if valor := strings.TrimSpace(obter(chave)); valor != "" {
		return valor
	}
	return padrao
}

func booleanoOu(obter func(string) string, chave string, padrao bool) bool {
	valor := strings.ToLower(strings.TrimSpace(obter(chave)))
	if valor == "" {
		return padrao
	}
	switch valor {
	case "sim", "on", "yes":
		return true
	case "nao", "off", "no":
		return false
	}
	interpretado, err := strconv.ParseBool(valor)
	if err != nil {
		return padrao
	}
	return interpretado
}
