package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/aplicacao"
	"github.com/leo-gargitter/calculadora-rtc/internal/regular"
	"github.com/leo-gargitter/calculadora-rtc/internal/simples"
)

func main() {
	ctx, cancelar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelar()

	cat, err := catalogo.Abrir(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "rtc: catálogo:", err)
		os.Exit(1)
	}
	defer cat.Close()
	info := cat.Info()

	if err := aplicacao.Executar(ctx, aplicacao.Opcoes{
		Servico:           "rtc",
		Regular:           regular.NovoServico(cat),
		Simples:           simples.NovoServico(cat),
		CatalogoVersao:    info.Versao,
		CatalogoDescricao: info.Descricao,
		CatalogoData:      info.Data,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "rtc:", err)
		os.Exit(1)
	}
}
