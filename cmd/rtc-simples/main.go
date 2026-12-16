package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v4"

	"github.com/leo-gargitter/calculadora-rtc/internal/api"
	"github.com/leo-gargitter/calculadora-rtc/internal/plataforma/aplicacao"
)

func main() {
	ctx, cancelar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelar()

	if err := aplicacao.Executar(ctx, aplicacao.Opcoes{
		Servico: "rtc-simples",
		ConfigurarRotas: func(e *echo.Echo) {
			api.Novo(api.Opcoes{Rotas: api.RotasSimples()}).Registrar(e)
		},
	}); err != nil {
		fmt.Fprintln(os.Stderr, "rtc-simples:", err)
		os.Exit(1)
	}
}
