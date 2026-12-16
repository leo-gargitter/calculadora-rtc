package sombra

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// DiasJanelaPadrao é a janela mínima de sombra sem divergência para a virada.
const DiasJanelaPadrao = 7

// ContagemDiaria resume a execução em sombra de um dia (sem payload nem PII).
type ContagemDiaria struct {
	Dia          string `json:"dia"`
	Chamadas     int64  `json:"chamadas"`
	Divergencias int64  `json:"divergencias"`
}

// ResultadoJanela é a avaliação determinística de uma janela de sombra.
type ResultadoJanela struct {
	Aprovada        bool     `json:"aprovada"`
	DiasEsperados   int      `json:"dias_esperados"`
	DiasVerificados int      `json:"dias_verificados"`
	Divergencias    int64    `json:"divergencias"`
	Pendencias      []string `json:"pendencias,omitempty"`
}

// AvaliarJanela verifica se os últimos "dias" dias até "fim" tiveram execução
// em sombra com zero divergências. Dias ausentes ou sem chamadas não contam
// como zero: a janela precisa de observação em todos os dias consecutivos.
func AvaliarJanela(contagens []ContagemDiaria, fim time.Time, dias int) (ResultadoJanela, error) {
	if dias <= 0 {
		return ResultadoJanela{}, errors.New("janela de dias deve ser positiva")
	}
	if fim.IsZero() {
		return ResultadoJanela{}, errors.New("data final da janela obrigatória")
	}
	fim = time.Date(fim.Year(), fim.Month(), fim.Day(), 0, 0, 0, 0, time.UTC)

	porDia := make(map[string]ContagemDiaria, len(contagens))
	for _, contagem := range contagens {
		textoDia := strings.TrimSpace(contagem.Dia)
		data, err := time.Parse("2006-01-02", textoDia)
		if err != nil {
			return ResultadoJanela{}, fmt.Errorf("dia inválido %q: %w", contagem.Dia, err)
		}
		if contagem.Chamadas < 0 || contagem.Divergencias < 0 {
			return ResultadoJanela{}, fmt.Errorf("contagem negativa em %s", textoDia)
		}
		chave := data.Format("2006-01-02")
		if _, duplicado := porDia[chave]; duplicado {
			return ResultadoJanela{}, fmt.Errorf("dia duplicado: %s", chave)
		}
		porDia[chave] = contagem
	}

	resultado := ResultadoJanela{DiasEsperados: dias}
	for restante := dias - 1; restante >= 0; restante-- {
		dia := fim.AddDate(0, 0, -restante).Format("2006-01-02")
		contagem, ok := porDia[dia]
		if !ok {
			resultado.Pendencias = append(resultado.Pendencias, "dia sem observação: "+dia)
			continue
		}
		if contagem.Chamadas <= 0 {
			resultado.Pendencias = append(resultado.Pendencias, "dia sem execuções em sombra: "+dia)
			continue
		}
		resultado.DiasVerificados++
		resultado.Divergencias += contagem.Divergencias
		if contagem.Divergencias > 0 {
			resultado.Pendencias = append(resultado.Pendencias,
				fmt.Sprintf("%d divergência(s) em %s", contagem.Divergencias, dia))
		}
	}
	resultado.Aprovada = len(resultado.Pendencias) == 0 && resultado.DiasVerificados == dias
	return resultado, nil
}
