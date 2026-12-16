// Package conclusao verifica os critérios finais do marco DONE: matriz de
// paridade 100% verde, janela de sombra sem divergências e verificações limpas.
package conclusao

import (
	"strings"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/sombra"
)

// ResultadoMatriz resume a leitura da matriz de paridade.
type ResultadoMatriz struct {
	Aprovada   bool     `json:"aprovada"`
	Total      int      `json:"total"`
	Verdes     int      `json:"verdes"`
	Pendencias []string `json:"pendencias,omitempty"`
}

// Entrada reúne os insumos da verificação final.
type Entrada struct {
	MatrizMD         string
	Sombra           []sombra.ContagemDiaria
	FimSombra        time.Time
	DiasSombra       int
	RaceLimpo        bool
	StaticcheckLimpo bool
}

// Resultado é o parecer final do marco DONE.
type Resultado struct {
	Aprovado   bool                   `json:"aprovado"`
	Matriz     ResultadoMatriz        `json:"matriz"`
	Sombra     sombra.ResultadoJanela `json:"sombra"`
	Pendencias []string               `json:"pendencias,omitempty"`
}

// AvaliarMatriz exige que toda linha de dados da matriz esteja com estado
// "verde". Linhas de cabeçalho e separadores são ignorados.
func AvaliarMatriz(conteudo string) ResultadoMatriz {
	var resultado ResultadoMatriz
	for _, linha := range strings.Split(conteudo, "\n") {
		linha = strings.TrimSpace(linha)
		if !strings.HasPrefix(linha, "|") {
			continue
		}
		colunas := strings.Split(linha, "|")
		if len(colunas) < 4 {
			continue
		}
		for i := range colunas {
			colunas[i] = strings.TrimSpace(colunas[i])
		}
		numero := colunas[1]
		rota := colunas[3]
		if numero == "" || numero == "#" || strings.Trim(numero, "-:") == "" {
			continue
		}
		if rota == "" || rota == "Rota / operação" {
			continue
		}
		estado := colunas[len(colunas)-2]
		resultado.Total++
		if estado == "verde" {
			resultado.Verdes++
			continue
		}
		resultado.Pendencias = append(resultado.Pendencias,
			"linha "+numero+" não está verde: "+rota+" ("+estado+")")
	}
	if resultado.Total == 0 {
		resultado.Pendencias = append(resultado.Pendencias, "matriz de paridade sem linhas de dados")
	}
	resultado.Aprovada = resultado.Total > 0 && len(resultado.Pendencias) == 0
	return resultado
}

// Verificar combina matriz, janela de sombra e limpeza de race/staticcheck.
func Verificar(entrada Entrada) (Resultado, error) {
	dias := entrada.DiasSombra
	if dias == 0 {
		dias = sombra.DiasJanelaPadrao
	}
	resultadoSombra, err := sombra.AvaliarJanela(entrada.Sombra, entrada.FimSombra, dias)
	if err != nil {
		return Resultado{}, err
	}

	resultado := Resultado{
		Matriz: AvaliarMatriz(entrada.MatrizMD),
		Sombra: resultadoSombra,
	}
	if !resultado.Matriz.Aprovada {
		resultado.Pendencias = append(resultado.Pendencias, "matriz de paridade com pendências")
	}
	if !resultado.Sombra.Aprovada {
		resultado.Pendencias = append(resultado.Pendencias, "janela de sombra sem 7 dias consecutivos zerados")
	}
	if !entrada.RaceLimpo {
		resultado.Pendencias = append(resultado.Pendencias, "go test -race não confirmado limpo")
	}
	if !entrada.StaticcheckLimpo {
		resultado.Pendencias = append(resultado.Pendencias, "staticcheck não confirmado limpo")
	}
	resultado.Aprovado = len(resultado.Pendencias) == 0
	return resultado, nil
}
