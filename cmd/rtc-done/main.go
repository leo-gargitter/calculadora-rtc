package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/conclusao"
	"github.com/leo-gargitter/calculadora-rtc/internal/sombra"
)

func main() {
	os.Exit(executar(os.Args[1:], os.Stdout, os.Stderr))
}

func executar(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rtc-done", flag.ContinueOnError)
	fs.SetOutput(stderr)
	matriz := fs.String("matriz", "docs/paridade.md", "caminho da matriz de paridade")
	historico := fs.String("sombra-historico", "", "JSON com contagens diárias da sombra")
	fim := fs.String("fim-sombra", "", "último dia da janela (YYYY-MM-DD)")
	dias := fs.Int("dias-sombra", sombra.DiasJanelaPadrao, "tamanho da janela de sombra em dias")
	raceLimpo := fs.Bool("race-limpo", false, "confirma go test -race limpo")
	staticcheckLimpo := fs.Bool("staticcheck-limpo", false, "confirma staticcheck limpo")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *historico == "" {
		fmt.Fprintln(stderr, "erro: -sombra-historico obrigatório")
		return 2
	}
	if *fim == "" {
		fmt.Fprintln(stderr, "erro: -fim-sombra obrigatório")
		return 2
	}

	conteudoMatriz, err := os.ReadFile(*matriz)
	if err != nil {
		fmt.Fprintf(stderr, "erro: ler matriz: %v\n", err)
		return 2
	}
	conteudoHistorico, err := os.ReadFile(*historico)
	if err != nil {
		fmt.Fprintf(stderr, "erro: ler histórico de sombra: %v\n", err)
		return 2
	}
	var contagens []sombra.ContagemDiaria
	if err := json.Unmarshal(conteudoHistorico, &contagens); err != nil {
		fmt.Fprintf(stderr, "erro: histórico de sombra inválido: %v\n", err)
		return 2
	}
	dataFim, err := time.Parse("2006-01-02", *fim)
	if err != nil {
		fmt.Fprintf(stderr, "erro: -fim-sombra inválido: %v\n", err)
		return 2
	}

	resultado, err := conclusao.Verificar(conclusao.Entrada{
		MatrizMD:         string(conteudoMatriz),
		Sombra:           contagens,
		FimSombra:        dataFim,
		DiasSombra:       *dias,
		RaceLimpo:        *raceLimpo,
		StaticcheckLimpo: *staticcheckLimpo,
	})
	if err != nil {
		fmt.Fprintf(stderr, "erro: verificar DONE: %v\n", err)
		return 2
	}

	saida, err := json.MarshalIndent(resultado, "", "  ")
	if err != nil {
		fmt.Fprintf(stderr, "erro: serializar resultado: %v\n", err)
		return 2
	}
	fmt.Fprintln(stdout, string(saida))
	if !resultado.Aprovado {
		return 1
	}
	return 0
}
