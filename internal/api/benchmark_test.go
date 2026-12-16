package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

func BenchmarkRotas(b *testing.B) {
	resultado := regime.Resultado{
		Status:       http.StatusOK,
		Corpo:        json.RawMessage(`{"resultado":"ok"}`),
		TipoConteudo: echo.MIMEApplicationJSON,
	}
	e := echoTeste(Opcoes{
		Servico: "rtc",
		Regular: &regimeFake{resultado: resultado},
		Simples: &regimeFake{resultado: resultado},
	})
	for _, r := range rotas() {
		r := r
		b.Run(r.Operacao, func(b *testing.B) {
			caminho := caminhoBenchmark(r)
			corpo := ""
			if r.Metodo == http.MethodPost {
				corpo = "{}"
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				requisicao := httptest.NewRequest(r.Metodo, caminho, strings.NewReader(corpo))
				if corpo != "" {
					requisicao.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				}
				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, requisicao)
				if rec.Code >= http.StatusInternalServerError {
					b.Fatalf("%s %s -> %d body=%s", r.Metodo, caminho, rec.Code, rec.Body.String())
				}
			}
		})
	}
}

func caminhoBenchmark(r rota) string {
	caminho := r.Caminho
	for _, nome := range []string{"{idSituacaoTributaria}", "{cst}", "{cClassTrib}", "{siglaDfe}", "{codigo}"} {
		caminho = strings.ReplaceAll(caminho, nome, "1")
	}
	switch r.Operacao {
	case "consultarErroRegular":
		caminho += "?codigo=REG-020"
	case "consultarErroSimples":
		caminho += "?codigo=SIMPLES-001"
	}
	return caminho
}
