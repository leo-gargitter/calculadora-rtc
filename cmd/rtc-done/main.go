// Command rtc-done valida os critérios de fechamento do marco DONE:
// matriz de paridade 100% verde, 7 dias consecutivos de sombra sem
// divergência e marcos do NEXT.md concluídos. Não registra payload nem PII.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/conclusao"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, time.Now))
}

func run(args []string, stdout, stderr io.Writer, agora func() time.Time) int {
	fs := flag.NewFlagSet("rtc-done", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, `Uso: rtc-done [flags]

Valida o marco DONE: matriz de paridade 100% verde, janela de 7 dias de
sombra sem divergências e todos os marcos do NEXT.md marcados [x].

Flags:
  -matriz ARQUIVO            matriz de paridade (padrão: docs/paridade.md)
  -next ARQUIVO              marcos do projeto (padrão: NEXT.md)
  -janela ARQUIVO            histórico diário da sombra (padrão: docs/sombra-janela.json)
  -data-referencia DATA      data de referência YYYY-MM-DD ou RFC3339 (padrão: agora)
`)
	}
	caminhoMatriz := fs.String("matriz", "docs/paridade.md", "matriz de paridade")
	caminhoNext := fs.String("next", "NEXT.md", "arquivo de marcos NEXT.md")
	caminhoJanela := fs.String("janela", "docs/sombra-janela.json", "histórico diário da sombra")
	dataReferencia := fs.String("data-referencia", "", "data de referência (YYYY-MM-DD ou RFC3339)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "rtc-done: argumento inesperado %q\n", fs.Arg(0))
		return 2
	}
	referencia, err := resolverReferencia(*dataReferencia, agora)
	if err != nil {
		fmt.Fprintf(stderr, "rtc-done: %v\n", err)
		return 2
	}

	res, err := conclusao.AvaliarArquivos(*caminhoMatriz, *caminhoNext, *caminhoJanela, referencia)
	if err != nil {
		fmt.Fprintf(stderr, "rtc-done: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "done: matriz=%d/%d verde sombra=%d dias sem divergencia (ultima %s) marcos=%d\n",
		res.RotasVerdes, res.RotasMatriz, res.DiasSombra, res.UltimaDataSombra, res.MarcosConcluidos)
	return 0
}

func resolverReferencia(valor string, agora func() time.Time) (time.Time, error) {
	v := strings.TrimSpace(valor)
	if v == "" {
		if agora == nil {
			return time.Now().UTC(), nil
		}
		return agora().UTC(), nil
	}
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", v); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, fmt.Errorf("data de referência inválida %q (use YYYY-MM-DD ou RFC3339)", v)
}
