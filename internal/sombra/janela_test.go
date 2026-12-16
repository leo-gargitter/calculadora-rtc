package sombra

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func dataRef() time.Time {
	return time.Date(2026, 12, 16, 15, 30, 0, 0, time.UTC)
}

func registro(dia int, requisicoes, divergencias int) RegistroDia {
	return RegistroDia{
		Data:         time.Date(2026, 12, dia, 0, 0, 0, 0, time.UTC).Format(layoutData),
		Requisicoes:  requisicoes,
		Divergencias: divergencias,
	}
}

func janelaValida() []RegistroDia {
	return []RegistroDia{
		registro(9, 100, 0),
		registro(10, 110, 0),
		registro(11, 120, 0),
		registro(12, 130, 0),
		registro(13, 140, 0),
		registro(14, 150, 0),
		registro(15, 160, 0),
	}
}

func TestValidarRegistrosSeteDiasConsecutivos(t *testing.T) {
	res, err := ValidarRegistros(janelaValida(), 7, dataRef())
	if err != nil {
		t.Fatalf("janela válida rejeitada: %v", err)
	}
	if res.DiasConsecutivos != 7 || res.TotalRegistros != 7 || res.UltimaData != "2026-12-15" {
		t.Fatalf("resultado inesperado: %+v", res)
	}
}

func TestValidarRegistrosAceitaDiaCorrente(t *testing.T) {
	registros := append(janelaValida(), registro(16, 170, 0))
	res, err := ValidarRegistros(registros, 7, dataRef())
	if err != nil {
		t.Fatalf("janela até hoje rejeitada: %v", err)
	}
	if res.DiasConsecutivos != 8 {
		t.Fatalf("dias consecutivos=%d, esperado 8", res.DiasConsecutivos)
	}
}

func TestValidarRegistrosIgnoraSequenciaAnteriorComDivergencia(t *testing.T) {
	registros := []RegistroDia{
		registro(8, 100, 3),
	}
	registros = append(registros, janelaValida()...)
	res, err := ValidarRegistros(registros, 7, dataRef())
	if err != nil {
		t.Fatalf("sequência posterior limpa deveria fechar: %v", err)
	}
	if res.DiasConsecutivos != 7 {
		t.Fatalf("dias consecutivos=%d, esperado 7", res.DiasConsecutivos)
	}
}

func TestValidarRegistrosRejeitaDivergenciaNaJanela(t *testing.T) {
	registros := janelaValida()
	registros[3].Divergencias = 1
	if _, err := ValidarRegistros(registros, 7, dataRef()); err == nil {
		t.Fatal("divergência na janela deveria falhar")
	}
}

func TestValidarRegistrosRejeitaMenosDeSeteDias(t *testing.T) {
	registros := janelaValida()[1:]
	_, err := ValidarRegistros(registros, 7, dataRef())
	if err == nil || !strings.Contains(err.Error(), "mínimo 7") {
		t.Fatalf("esperava erro de janela curta, obtive %v", err)
	}
}

func TestValidarRegistrosRejeitaBuracoDeDia(t *testing.T) {
	registros := append(janelaValida()[:3], janelaValida()[4:]...)
	if _, err := ValidarRegistros(registros, 7, dataRef()); err == nil {
		t.Fatal("buraco de dia deveria quebrar a consecutividade")
	}
}

func TestValidarRegistrosRejeitaDuplicata(t *testing.T) {
	registros := append(janelaValida(), registro(15, 1, 0))
	if _, err := ValidarRegistros(registros, 7, dataRef()); err == nil {
		t.Fatal("data duplicada deveria falhar")
	}
}

func TestValidarRegistrosRejeitaDataInvalida(t *testing.T) {
	registros := janelaValida()
	registros[0].Data = "15/12/2026"
	if _, err := ValidarRegistros(registros, 7, dataRef()); err == nil {
		t.Fatal("data inválida deveria falhar")
	}
}

func TestValidarRegistrosRejeitaNegativosEVazio(t *testing.T) {
	registros := janelaValida()
	registros[0].Requisicoes = -1
	if _, err := ValidarRegistros(registros, 7, dataRef()); err == nil {
		t.Fatal("requisições negativas deveriam falhar")
	}
	registros = janelaValida()
	registros[0].Divergencias = -1
	if _, err := ValidarRegistros(registros, 7, dataRef()); err == nil {
		t.Fatal("divergências negativas deveriam falhar")
	}
	if _, err := ValidarRegistros(nil, 7, dataRef()); err == nil {
		t.Fatal("histórico vazio deveria falhar")
	}
}

func TestValidarRegistrosRejeitaDiaSemExecucoes(t *testing.T) {
	for _, indice := range []int{0, 3, 6} {
		registros := janelaValida()
		registros[indice].Requisicoes = 0
		_, err := ValidarRegistros(registros, 7, dataRef())
		if err == nil || !strings.Contains(err.Error(), "sem execuções") {
			t.Fatalf("dia %d com zero requisições deveria falhar: %v", indice, err)
		}
	}
}

func TestValidarRegistrosImpoeMinimoDeSeteDias(t *testing.T) {
	if _, err := ValidarRegistros(janelaValida(), 1, dataRef()); err == nil {
		t.Fatal("janela_dias menor que 7 deveria ser rejeitada")
	}
	if _, err := ValidarRegistros(janelaValida()[:1], 1, dataRef()); err == nil {
		t.Fatal("um único dia não pode fechar o DONE")
	}
}

func TestArquivoValidarRejeitaJanelaDiasMenorQueSete(t *testing.T) {
	arquivo := Arquivo{Fonte: "calculadora-rtc-mcp", JanelaDias: 1, Registros: janelaValida()}
	if _, err := arquivo.Validar(dataRef()); err == nil {
		t.Fatal("janela_dias=1 não pode reduzir o mínimo de 7 dias")
	}
	arquivo.Registros = janelaValida()[:1]
	if _, err := arquivo.Validar(dataRef()); err == nil {
		t.Fatal("janela de 1 dia deveria ser rejeitada")
	}
	arquivo = Arquivo{Fonte: "calculadora-rtc-mcp", JanelaDias: 7, Registros: janelaValida()}
	arquivo.Registros[0].Requisicoes = 0
	if _, err := arquivo.Validar(dataRef()); err == nil {
		t.Fatal("janela com dia sem requisições deveria ser rejeitada")
	}
}

func TestValidarRegistrosRejeitaJanelaAntigaEFutura(t *testing.T) {
	if _, err := ValidarRegistros(janelaValida(), 7, dataRef().AddDate(0, 0, 2)); err == nil {
		t.Fatal("janela desatualizada deveria falhar")
	}
	registros := janelaValida()
	registros = append(registros, registro(16, 1, 0), registro(17, 1, 0))
	if _, err := ValidarRegistros(registros, 7, dataRef()); err == nil {
		t.Fatal("data futura deveria falhar")
	}
	if _, err := ValidarRegistros(janelaValida(), 7, time.Time{}); err == nil {
		t.Fatal("relógio zero deveria falhar")
	}
}

func TestArquivoValidarEJanelaPadrao(t *testing.T) {
	arquivo := Arquivo{Fonte: "calculadora-rtc-mcp", Registros: janelaValida()}
	res, err := arquivo.Validar(dataRef())
	if err != nil {
		t.Fatalf("arquivo válido rejeitado: %v", err)
	}
	if res.DiasConsecutivos != 7 {
		t.Fatalf("dias consecutivos=%d", res.DiasConsecutivos)
	}
	semFonte := Arquivo{Registros: janelaValida()}
	if _, err := semFonte.Validar(dataRef()); err == nil {
		t.Fatal("arquivo sem fonte deveria falhar")
	}
}

func TestLerArquivo(t *testing.T) {
	dir := t.TempDir()
	caminho := filepath.Join(dir, "janela.json")
	conteudo := `{
  "fonte": "calculadora-rtc-mcp",
  "janela_dias": 7,
  "registros": [
    {"data": "2026-12-09", "requisicoes": 10, "divergencias": 0}
  ]
}`
	if err := os.WriteFile(caminho, []byte(conteudo), 0o600); err != nil {
		t.Fatalf("escrever fixture: %v", err)
	}
	arquivo, err := LerArquivo(caminho)
	if err != nil {
		t.Fatalf("ler arquivo: %v", err)
	}
	if arquivo.Fonte != "calculadora-rtc-mcp" || len(arquivo.Registros) != 1 {
		t.Fatalf("arquivo inesperado: %+v", arquivo)
	}
	if _, err := LerArquivo(filepath.Join(dir, "ausente.json")); err == nil {
		t.Fatal("arquivo ausente deveria falhar")
	}
	invalido := filepath.Join(dir, "invalido.json")
	if err := os.WriteFile(invalido, []byte("{"), 0o600); err != nil {
		t.Fatalf("escrever inválido: %v", err)
	}
	if _, err := LerArquivo(invalido); err == nil {
		t.Fatal("JSON inválido deveria falhar")
	}
}
