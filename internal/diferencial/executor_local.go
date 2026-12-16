package diferencial

import (
	"context"
	"fmt"
	"net/http/httptest"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/leo-gargitter/calculadora-rtc/internal/api"
	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/regular"
	"github.com/leo-gargitter/calculadora-rtc/internal/simples"
)

// ExecutorLocal sobe a API Go em memória com os dois regimes e executa casos
// pelo contrato HTTP real, sem rede externa.
type ExecutorLocal struct {
	servidor *httptest.Server
	cliente  HTTPCliente
}

// NovoExecutorLocal monta o servidor HTTP local com o catálogo informado.
func NovoExecutorLocal(cat *catalogo.Catalogo) (*ExecutorLocal, error) {
	if cat == nil {
		return nil, fmt.Errorf("catálogo obrigatório")
	}
	info := cat.Info()
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	api.Registrar(e, api.Opcoes{
		Servico:           "rtc",
		Regular:           regular.NovoServico(cat),
		Simples:           simples.NovoServico(cat),
		CatalogoVersao:    info.Versao,
		CatalogoDescricao: info.Descricao,
		CatalogoData:      info.Data,
	})
	srv := httptest.NewServer(e)
	cliente := srv.Client()
	cliente.Timeout = 15 * time.Second
	return &ExecutorLocal{servidor: srv, cliente: cliente}, nil
}

// Executar executa o caso contra o servidor Go local.
func (e *ExecutorLocal) Executar(ctx context.Context, caso Caso) (Resposta, error) {
	if e == nil || e.servidor == nil {
		return Resposta{}, fmt.Errorf("executor local não inicializado")
	}
	return executarHTTP(ctx, e.cliente, e.servidor.URL+"/api", caso)
}

// Close encerra o servidor HTTP local.
func (e *ExecutorLocal) Close() {
	if e != nil && e.servidor != nil {
		e.servidor.Close()
	}
}
