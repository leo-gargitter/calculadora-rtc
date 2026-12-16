package aplicacao

import (
	"context"
	"testing"
)

func TestExecutarRejeitaConfigInvalida(t *testing.T) {
	t.Setenv("LOG_LEVEL", "invalido")
	if err := Executar(context.Background(), Opcoes{Servico: "rtc"}); err == nil {
		t.Fatal("esperava erro de configuração")
	}
}

func TestExecutarRejeitaServicoVazio(t *testing.T) {
	if err := Executar(context.Background(), Opcoes{}); err == nil {
		t.Fatal("esperava erro de serviço vazio")
	}
}
