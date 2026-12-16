package versao

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMontarStatusOfflineComparaComoJava(t *testing.T) {
	verdadeiro := true
	casos := []struct {
		nome          string
		local         Dados
		remota        *Dados
		app, db, data bool
		semRemota     bool
	}{
		{
			nome:  "remota mais nova mantém banco e data iguais",
			local: Dados{VersaoApp: "1.0.2", VersaoDB: "V0074", DataVersaoDB: "2026-11-26"},
			remota: &Dados{
				VersaoApp: "1.7.3-a286b4b3", VersaoDB: "V0074", DataVersaoDB: "2026-11-26",
			},
			app: false, db: verdadeiro, data: verdadeiro,
		},
		{
			nome:  "semver ignora sufixo da versão remota",
			local: Dados{VersaoApp: "1.7.2-c7512f9a", VersaoDB: "V0073", DataVersaoDB: "2026-11-09"},
			remota: &Dados{
				VersaoApp: "1.7.2-abcdef12", VersaoDB: "V0074", DataVersaoDB: "2026-11-26",
			},
			app: verdadeiro, db: false, data: false,
		},
		{
			nome:   "semver local sem sufixo e remota com sufixo são iguais",
			local:  Dados{VersaoApp: "1.0.2", VersaoDB: "V0074", DataVersaoDB: "2026-11-26"},
			remota: &Dados{VersaoApp: "1.0.2-SNAPSHOT", VersaoDB: "V0074", DataVersaoDB: "2026-11-26"},
			app:    verdadeiro, db: verdadeiro, data: verdadeiro,
		},
		{
			nome:   "sem semver compara texto",
			local:  Dados{VersaoApp: "dev", VersaoDB: "V1", DataVersaoDB: "2026-01-01"},
			remota: &Dados{VersaoApp: "dev", VersaoDB: "V1", DataVersaoDB: "2026-01-01"},
			app:    verdadeiro, db: verdadeiro, data: verdadeiro,
		},
		{
			nome:   "sem remota todos os indicadores ficam falsos",
			local:  Dados{VersaoApp: "1.0.2", VersaoDB: "V0074", DataVersaoDB: "2026-11-26"},
			remota: nil,
			app:    false, db: false, data: false, semRemota: verdadeiro,
		},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			status := MontarStatusOffline(caso.local, caso.remota)
			if status.AplicacaoAtualizada != caso.app || status.DBAtualizada != caso.db ||
				status.DataDBAtualizada != caso.data {
				t.Fatalf("indicadores inesperados: %+v", status)
			}
			if status.VersaoAplicacaoLocal != caso.local.VersaoApp || status.VersaoDBLocal != caso.local.VersaoDB ||
				status.DataDBLocal != caso.local.DataVersaoDB {
				t.Fatalf("locais inesperados: %+v", status)
			}
			if caso.semRemota {
				if status.VersaoAplicacaoRemota != nil || status.VersaoDBRemota != nil || status.DataDBRemota != nil {
					t.Fatalf("remotas deveriam estar ausentes: %+v", status)
				}
				return
			}
			if status.VersaoAplicacaoRemota == nil || *status.VersaoAplicacaoRemota != caso.remota.VersaoApp ||
				status.VersaoDBRemota == nil || *status.VersaoDBRemota != caso.remota.VersaoDB ||
				status.DataDBRemota == nil || *status.DataDBRemota != caso.remota.DataVersaoDB {
				t.Fatalf("remotas inesperadas: %+v", status)
			}
		})
	}
}

func TestConsultaHTTPLeRespostaRemota(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("Accept=%q", r.Header.Get("Accept"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"versaoApp":"1.7.3-a286b4b3","versaoDb":"V0074","dataVersaoDb":"2026-11-26","campoFuturo":{"a":1}}`))
	}))
	defer servidor.Close()

	dados, err := NovaConsultaHTTP(servidor.URL).Consultar(context.Background())
	if err != nil {
		t.Fatalf("consulta falhou: %v", err)
	}
	if dados.VersaoApp != "1.7.3-a286b4b3" || dados.VersaoDB != "V0074" || dados.DataVersaoDB != "2026-11-26" {
		t.Fatalf("dados inesperados: %+v", dados)
	}
}

func TestConsultaHTTPFalhas(t *testing.T) {
	casos := []struct {
		nome     string
		status   int
		corpo    string
		tipo     string
		urlVazia bool
	}{
		{nome: "erro 500", status: http.StatusInternalServerError, corpo: `{}`},
		{nome: "rota inexistente", status: http.StatusNotFound, corpo: `{}`},
		{nome: "html", status: http.StatusOK, corpo: `<html></html>`, tipo: "text/html"},
		{nome: "json incompleto", status: http.StatusOK, corpo: `{"versaoApp":`, tipo: "application/json"},
		{nome: "json de outro formato", status: http.StatusOK, corpo: `[1,2,3]`, tipo: "application/json"},
		{nome: "url vazia", urlVazia: true},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			url := ""
			if !caso.urlVazia {
				servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					if caso.tipo != "" {
						w.Header().Set("Content-Type", caso.tipo)
					}
					w.WriteHeader(caso.status)
					_, _ = w.Write([]byte(caso.corpo))
				}))
				defer servidor.Close()
				url = servidor.URL
			}
			if _, err := NovaConsultaHTTP(url).Consultar(context.Background()); err == nil {
				t.Fatal("esperava erro")
			}
		})
	}
}

func TestConsultaHTTPConexaoRecusada(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := servidor.URL
	servidor.Close()
	if _, err := NovaConsultaHTTP(url).Consultar(context.Background()); err == nil {
		t.Fatal("esperava erro de conexão")
	}
}

func TestConsultaHTTPRespeitaContexto(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer servidor.Close()
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	_, err := NovaConsultaHTTP(servidor.URL).Consultar(ctx)
	if err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("erro inesperado: %v", err)
	}
}
