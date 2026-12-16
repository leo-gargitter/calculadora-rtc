package sombra

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"time"
)

// DiasJanelaPadrao é a janela mínima de sombra sem divergência exigida para o
// fechamento do marco DONE (7 dias corridos).
const DiasJanelaPadrao = 7

const layoutData = "2006-01-02"

// RegistroDia resume um dia de execução em sombra no calculadora-rtc-mcp.
// Apenas contagens são persistidas: nunca corpo, documento ou PII.
type RegistroDia struct {
	Data         string `json:"data"`
	Requisicoes  int    `json:"requisicoes"`
	Divergencias int    `json:"divergencias"`
}

// Arquivo é o formato persistido do histórico diário da sombra.
type Arquivo struct {
	Fonte      string        `json:"fonte"`
	JanelaDias int           `json:"janela_dias"`
	Registros  []RegistroDia `json:"registros"`
}

// Resultado da validação da janela de sombra.
type Resultado struct {
	DiasConsecutivos int    `json:"dias_consecutivos"`
	TotalRegistros   int    `json:"total_registros"`
	UltimaData       string `json:"ultima_data"`
}

// LerArquivo lê e decodifica o histórico da sombra a partir de um arquivo JSON.
func LerArquivo(caminho string) (Arquivo, error) {
	conteudo, err := os.ReadFile(caminho)
	if err != nil {
		return Arquivo{}, fmt.Errorf("ler janela de sombra: %w", err)
	}
	var arquivo Arquivo
	if err := json.Unmarshal(conteudo, &arquivo); err != nil {
		return Arquivo{}, fmt.Errorf("decodificar janela de sombra: %w", err)
	}
	return arquivo, nil
}

// Validar verifica a janela persistida usando o relógio injetado. O campo
// janela_dias não pode reduzir o mínimo de 7 dias exigido pelo marco DONE.
func (a Arquivo) Validar(agora time.Time) (Resultado, error) {
	if a.Fonte == "" {
		return Resultado{}, errors.New("janela de sombra sem fonte")
	}
	dias := a.JanelaDias
	if dias == 0 {
		dias = DiasJanelaPadrao
	}
	return ValidarRegistros(a.Registros, dias, agora)
}

// ValidarRegistros exige pelo menos "dias" dias corridos consecutivos com zero
// divergências e execuções reais (> 0 requisições por dia), terminando hoje ou
// ontem em relação a agora. Datas inválidas, duplicadas, futuras, negativas,
// dias sem execuções ou uma janela antiga são rejeitados. O mínimo de 7 dias é
// sempre imposto, mesmo que o chamador peça uma janela menor.
func ValidarRegistros(registros []RegistroDia, dias int, agora time.Time) (Resultado, error) {
	if dias <= 0 {
		dias = DiasJanelaPadrao
	}
	if dias < DiasJanelaPadrao {
		return Resultado{}, fmt.Errorf("janela de sombra deve ter no mínimo %d dias (recebido %d)", DiasJanelaPadrao, dias)
	}
	if agora.IsZero() {
		return Resultado{}, errors.New("relógio inválido para validar a janela de sombra")
	}
	if len(registros) == 0 {
		return Resultado{}, errors.New("histórico de sombra vazio")
	}

	ordenados := make([]struct {
		data time.Time
		reg  RegistroDia
	}, 0, len(registros))
	vistas := make(map[string]bool, len(registros))
	for _, reg := range registros {
		d, err := time.Parse(layoutData, reg.Data)
		if err != nil {
			return Resultado{}, fmt.Errorf("data inválida na janela de sombra: %q", reg.Data)
		}
		d = d.UTC()
		chave := d.Format(layoutData)
		if vistas[chave] {
			return Resultado{}, fmt.Errorf("data duplicada na janela de sombra: %s", chave)
		}
		vistas[chave] = true
		if reg.Divergencias < 0 {
			return Resultado{}, fmt.Errorf("divergências negativas em %s", chave)
		}
		if reg.Requisicoes < 0 {
			return Resultado{}, fmt.Errorf("requisições negativas em %s", chave)
		}
		if reg.Requisicoes == 0 {
			return Resultado{}, fmt.Errorf("dia sem execuções em sombra: %s", chave)
		}
		ordenados = append(ordenados, struct {
			data time.Time
			reg  RegistroDia
		}{data: d, reg: reg})
	}
	sort.Slice(ordenados, func(i, j int) bool {
		return ordenados[i].data.Before(ordenados[j].data)
	})

	consecutivos := 0
	var anterior time.Time
	var ultima time.Time
	for _, item := range ordenados {
		if !anterior.IsZero() && !item.data.Equal(anterior.AddDate(0, 0, 1)) {
			consecutivos = 0
		}
		if item.reg.Divergencias == 0 {
			consecutivos++
		} else {
			consecutivos = 0
		}
		anterior = item.data
		ultima = item.data
	}

	hojeUTC := time.Date(agora.UTC().Year(), agora.UTC().Month(), agora.UTC().Day(), 0, 0, 0, 0, time.UTC)
	diasDesdeUltima := int(hojeUTC.Sub(ultima).Hours() / 24)
	if diasDesdeUltima < 0 {
		return Resultado{}, fmt.Errorf("janela de sombra com data futura: %s", ultima.Format(layoutData))
	}
	if diasDesdeUltima > 1 {
		return Resultado{}, fmt.Errorf("janela de sombra desatualizada: última data %s", ultima.Format(layoutData))
	}
	if consecutivos < dias {
		return Resultado{}, fmt.Errorf("sombra sem divergência por apenas %d dia(s) consecutivos; mínimo %d", consecutivos, dias)
	}

	return Resultado{
		DiasConsecutivos: consecutivos,
		TotalRegistros:   len(ordenados),
		UltimaData:       ultima.Format(layoutData),
	}, nil
}
