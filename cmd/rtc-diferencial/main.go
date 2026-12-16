// Command rtc-diferencial executa o harness diferencial Go x Java: corpus
// curado e/ou gerado, comparação contra fixtures ou oráculos HTTP e relatório
// em JSON/Markdown. Não registra payload nem PII.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/diferencial"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rtc-diferencial", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, `Uso: rtc-diferencial [flags]

Executa o harness diferencial Go x Java e grava relatorios/diferencial.{json,md}.

Flags:
  -modo curado|gerado|completo     conjuntos do corpus (padrão: completo)
  -regular-url URL                 oráculo Java do regime regular (padrão: REGULAR_ORACLE_URL)
  -simples-url URL                 oráculo Java do Simples Nacional (padrão: SIMPLES_ORACLE_URL)
  -max-casos N                     tamanho do corpus gerado (padrão: 48)
  -limite-dimensao N               valores por eixo do gerador (padrão: 4)
  -base-dir DIR                    raiz do repositório para fixtures (padrão: .)
  -relatorio-dir DIR               diretório do relatório (padrão: relatorios)
  -falhar-em-divergencia           sai com código 1 quando houver divergência (padrão: true)
`)
	}
	modo := fs.String("modo", "completo", "curado, gerado ou completo")
	regularURL := fs.String("regular-url", os.Getenv("REGULAR_ORACLE_URL"), "URL base do oráculo Java do regime regular")
	simplesURL := fs.String("simples-url", os.Getenv("SIMPLES_ORACLE_URL"), "URL base do oráculo Java do Simples Nacional")
	maxCasos := fs.Int("max-casos", 48, "tamanho do corpus gerado")
	limiteDimensao := fs.Int("limite-dimensao", 4, "valores amostrados por dimensão")
	baseDir := fs.String("base-dir", ".", "raiz do repositório para fixtures")
	relatorioDir := fs.String("relatorio-dir", "relatorios", "diretório do relatório")
	falhar := fs.Bool("falhar-em-divergencia", true, "retorna código 1 se houver divergência")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "rtc-diferencial: argumento inesperado %q\n", fs.Arg(0))
		return 2
	}
	modoNormalizado := strings.ToLower(strings.TrimSpace(*modo))
	if modoNormalizado != "curado" && modoNormalizado != "gerado" && modoNormalizado != "completo" {
		fmt.Fprintf(stderr, "rtc-diferencial: modo inválido %q\n", *modo)
		return 2
	}

	ctx := context.Background()
	cat, err := catalogo.Abrir(ctx)
	if err != nil {
		fmt.Fprintln(stderr, "rtc-diferencial: catálogo:", err)
		return 1
	}
	defer cat.Close()

	casos := make([]diferencial.Caso, 0)
	if modoNormalizado == "curado" || modoNormalizado == "completo" {
		raiz, err := resolverBaseDir(*baseDir)
		if err != nil {
			fmt.Fprintln(stderr, "rtc-diferencial: fixtures:", err)
			return 1
		}
		curados, err := diferencial.CarregarCurados(raiz)
		if err != nil {
			fmt.Fprintln(stderr, "rtc-diferencial:", err)
			return 1
		}
		casos = append(casos, curados...)
	}
	if modoNormalizado == "gerado" || modoNormalizado == "completo" {
		gerados, err := diferencial.GerarCorpus(ctx, cat, diferencial.OpcoesGeracao{
			MaxCasos:          *maxCasos,
			LimitePorDimensao: *limiteDimensao,
		})
		if err != nil {
			fmt.Fprintln(stderr, "rtc-diferencial:", err)
			return 1
		}
		casos = append(casos, gerados...)
	}

	executor, err := diferencial.NovoExecutorLocal(cat)
	if err != nil {
		fmt.Fprintln(stderr, "rtc-diferencial:", err)
		return 1
	}
	defer executor.Close()

	rel := diferencial.Executar(ctx, casos, executor, diferencial.OpcoesRunner{
		URLRegular: strings.TrimSpace(*regularURL),
		URLSimples: strings.TrimSpace(*simplesURL),
		Agora:      time.Now,
	})
	rel.CatalogoVersao = cat.Info().Versao
	if err := diferencial.SalvarDiretorio(strings.TrimSpace(*relatorioDir), rel); err != nil {
		fmt.Fprintln(stderr, "rtc-diferencial: relatório:", err)
		return 1
	}
	fmt.Fprintf(stdout, "diferencial: total=%d iguais=%d divergentes=%d ignorados=%d catalogo=%s\n",
		rel.Total, rel.Iguais, rel.Divergentes, rel.Ignorados, rel.CatalogoVersao)
	for _, resumo := range rel.PorRegime {
		fmt.Fprintf(stdout, "  regime=%s total=%d iguais=%d divergentes=%d ignorados=%d\n",
			resumo.Chave, resumo.Total, resumo.Iguais, resumo.Divergentes, resumo.Ignorados)
	}
	if rel.Divergentes > 0 {
		dir := strings.TrimSpace(*relatorioDir)
		if dir == "" {
			dir = "."
		}
		fmt.Fprintf(stderr, "rtc-diferencial: %d divergência(s); relatório em %s\n",
			rel.Divergentes, filepath.Join(dir, "diferencial.md"))
		if *falhar {
			return 1
		}
	}
	return 0
}

func resolverBaseDir(base string) (string, error) {
	if strings.TrimSpace(base) == "" {
		base = "."
	}
	abs, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(abs, "internal", "regular", "testdata", "diferencial", "casos.json")); err == nil {
			return abs, nil
		}
		pai := filepath.Dir(abs)
		if pai == abs {
			break
		}
		abs = pai
	}
	return "", fmt.Errorf("fixtures diferenciais não encontrados a partir de %q", base)
}
