package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/aplicacao"
)

func main() {
	ctx, cancelar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelar()

	if err := aplicacao.Executar(ctx, aplicacao.Opcoes{Servico: "rtc-regular"}); err != nil {
		fmt.Fprintln(os.Stderr, "rtc-regular:", err)
		os.Exit(1)
	}
}
