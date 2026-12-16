package sombra

import (
	"testing"
	"time"
)

func contagensJanela(dias int, chamadas, divergencias int64) []ContagemDiaria {
	fim := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	contagens := make([]ContagemDiaria, 0, dias)
	for restante := dias - 1; restante >= 0; restante-- {
		contagens = append(contagens, ContagemDiaria{
			Dia:          fim.AddDate(0, 0, -restante).Format("2006-01-02"),
			Chamadas:     chamadas,
			Divergencias: divergencias,
		})
	}
	return contagens
}

func TestAvaliarJanelaSeteDiasSemDivergencia(t *testing.T) {
	fim := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	resultado, err := AvaliarJanela(contagensJanela(DiasJanelaPadrao, 10, 0), fim, DiasJanelaPadrao)
	if err != nil {
		t.Fatalf("avaliar janela: %v", err)
	}
	if !resultado.Aprovada || resultado.DiasVerificados != DiasJanelaPadrao || resultado.Divergencias != 0 {
		t.Fatalf("janela deveria ser aprovada: %+v", resultado)
	}
}

func TestAvaliarJanelaRejeitaDiaFaltante(t *testing.T) {
	fim := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	contagens := contagensJanela(DiasJanelaPadrao-1, 5, 0)
	resultado, err := AvaliarJanela(contagens, fim, DiasJanelaPadrao)
	if err != nil {
		t.Fatalf("avaliar janela: %v", err)
	}
	if resultado.Aprovada || len(resultado.Pendencias) != 1 {
		t.Fatalf("dia faltante deveria reprovar: %+v", resultado)
	}
}

func TestAvaliarJanelaRejeitaDivergenciaEDiaSemChamadas(t *testing.T) {
	fim := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	contagens := contagensJanela(DiasJanelaPadrao, 5, 0)
	contagens[0].Divergencias = 2
	contagens[3].Chamadas = 0
	resultado, err := AvaliarJanela(contagens, fim, DiasJanelaPadrao)
	if err != nil {
		t.Fatalf("avaliar janela: %v", err)
	}
	if resultado.Aprovada {
		t.Fatalf("janela com divergência/não observada deveria reprovar: %+v", resultado)
	}
	if resultado.Divergencias != 2 || len(resultado.Pendencias) != 2 {
		t.Fatalf("pendências inesperadas: %+v", resultado)
	}
}

func TestAvaliarJanelaValidaEntrada(t *testing.T) {
	fim := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	casos := []struct {
		nome      string
		contagens []ContagemDiaria
		fim       time.Time
		dias      int
	}{
		{nome: "janela zero", contagens: nil, fim: fim, dias: 0},
		{nome: "fim zero", contagens: nil, fim: time.Time{}, dias: 7},
		{nome: "dia inválido", contagens: []ContagemDiaria{{Dia: "15/12/2026"}}, fim: fim, dias: 7},
		{nome: "contagem negativa", contagens: []ContagemDiaria{{Dia: "2026-12-15", Divergencias: -1}}, fim: fim, dias: 7},
		{nome: "dia duplicado", contagens: []ContagemDiaria{{Dia: "2026-12-15"}, {Dia: "2026-12-15"}}, fim: fim, dias: 7},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			if _, err := AvaliarJanela(caso.contagens, caso.fim, caso.dias); err == nil {
				t.Fatal("erro esperado")
			}
		})
	}
}
