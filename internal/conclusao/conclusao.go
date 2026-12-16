// Package conclusao valida os critérios de fechamento do marco DONE:
// matriz de paridade 100% verde, janela de 7 dias de sombra sem divergência e
// todos os marcos do NEXT.md marcados.
package conclusao

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/sombra"
)

// Entrada reúne as evidências versionadas avaliadas no fechamento.
type Entrada struct {
	Matriz   []byte
	Proximos []byte
	Janela   sombra.Arquivo
	Agora    time.Time
}

// Resultado resume as evidências aceitas.
type Resultado struct {
	RotasMatriz      int    `json:"rotas_matriz"`
	RotasVerdes      int    `json:"rotas_verdes"`
	MarcosConcluidos int    `json:"marcos_concluidos"`
	DiasSombra       int    `json:"dias_sombra"`
	UltimaDataSombra string `json:"ultima_data_sombra,omitempty"`
}

// AvaliarArquivos lê as evidências padrão do repositório e avalia o DONE.
func AvaliarArquivos(caminhoMatriz, caminhoNext, caminhoJanela string, agora time.Time) (Resultado, error) {
	matriz, err := os.ReadFile(caminhoMatriz)
	if err != nil {
		return Resultado{}, fmt.Errorf("ler matriz de paridade: %w", err)
	}
	proximos, err := os.ReadFile(caminhoNext)
	if err != nil {
		return Resultado{}, fmt.Errorf("ler NEXT.md: %w", err)
	}
	janela, err := sombra.LerArquivo(caminhoJanela)
	if err != nil {
		return Resultado{}, err
	}
	return Avaliar(Entrada{Matriz: matriz, Proximos: proximos, Janela: janela, Agora: agora})
}

// Avaliar executa todas as verificações e agrega os erros encontrados.
func Avaliar(e Entrada) (Resultado, error) {
	var (
		res  Resultado
		errs []error
	)

	total, verdes, err := AvaliarMatriz(e.Matriz)
	res.RotasMatriz = total
	res.RotasVerdes = verdes
	if err != nil {
		errs = append(errs, err)
	}

	marcos, err := AvaliarMarcos(e.Proximos)
	res.MarcosConcluidos = marcos
	if err != nil {
		errs = append(errs, err)
	}

	janelaRes, err := e.Janela.Validar(e.Agora)
	if err != nil {
		errs = append(errs, err)
	} else {
		res.DiasSombra = janelaRes.DiasConsecutivos
		res.UltimaDataSombra = janelaRes.UltimaData
	}

	if len(errs) > 0 {
		return res, errors.Join(errs...)
	}
	return res, nil
}

// AvaliarMatriz exige que toda linha da matriz de paridade esteja verde.
func AvaliarMatriz(conteudo []byte) (total, verdes int, err error) {
	var fora []string
	for numero, linha := range strings.Split(string(conteudo), "\n") {
		l := strings.TrimSpace(linha)
		if !strings.HasPrefix(l, "|") {
			continue
		}
		celulas := dividirLinhaTabela(l)
		if ehCabecalho(celulas) || ehSeparador(celulas) {
			continue
		}
		if len(celulas) < 6 {
			return total, verdes, fmt.Errorf("matriz de paridade: linha %d com colunas insuficientes", numero+1)
		}
		if _, err := strconv.Atoi(celulas[0]); err != nil {
			return total, verdes, fmt.Errorf("matriz de paridade: linha %d sem número de rota", numero+1)
		}
		total++
		estado := strings.ToLower(strings.TrimSpace(celulas[len(celulas)-1]))
		if estado == "verde" {
			verdes++
			continue
		}
		if estado == "" {
			estado = "vazio"
		}
		fora = append(fora, fmt.Sprintf("%s (%s)", strings.TrimSpace(celulas[2]), estado))
	}
	if total == 0 {
		return 0, 0, errors.New("matriz de paridade sem linhas de rota")
	}
	if len(fora) > 0 {
		amostra := fora
		if len(amostra) > 5 {
			amostra = amostra[:5]
		}
		return total, verdes, fmt.Errorf("matriz de paridade não está 100%% verde: %d de %d linha(s) fora de verde: %s",
			len(fora), total, strings.Join(amostra, ", "))
	}
	return total, verdes, nil
}

// AvaliarMarcos exige que não haja marco pendente e que o DONE esteja [x].
func AvaliarMarcos(conteudo []byte) (int, error) {
	var (
		concluidos int
		pendentes  []string
		temDone    bool
		errs       []error
	)
	for _, linha := range strings.Split(string(conteudo), "\n") {
		l := strings.TrimSpace(linha)
		switch {
		case strings.HasPrefix(l, "- [ ]"):
			rotulo := strings.TrimSpace(strings.TrimPrefix(l, "- [ ]"))
			if i := strings.Index(rotulo, " — "); i >= 0 {
				rotulo = rotulo[:i]
			}
			if rotulo == "" {
				rotulo = "sem rótulo"
			}
			pendentes = append(pendentes, rotulo)
		case strings.HasPrefix(l, "- [x]"), strings.HasPrefix(l, "- [X]"):
			concluidos++
			resto := strings.TrimSpace(l[len("- [x]"):])
			if strings.HasPrefix(resto, "DONE") {
				temDone = true
			}
		}
	}
	if len(pendentes) > 0 {
		errs = append(errs, fmt.Errorf("marcos pendentes no NEXT.md: %s", strings.Join(pendentes, ", ")))
	}
	if !temDone {
		errs = append(errs, errors.New("marco DONE não está marcado [x] no NEXT.md"))
	}
	if len(errs) > 0 {
		return concluidos, errors.Join(errs...)
	}
	return concluidos, nil
}

func dividirLinhaTabela(linha string) []string {
	l := strings.TrimSpace(linha)
	l = strings.TrimPrefix(l, "|")
	l = strings.TrimSuffix(l, "|")
	partes := strings.Split(l, "|")
	celulas := make([]string, len(partes))
	for i, parte := range partes {
		celulas[i] = strings.TrimSpace(parte)
	}
	return celulas
}

func ehCabecalho(celulas []string) bool {
	if len(celulas) == 0 {
		return false
	}
	return celulas[0] == "#" || strings.EqualFold(celulas[len(celulas)-1], "Estado")
}

func ehSeparador(celulas []string) bool {
	if len(celulas) == 0 {
		return false
	}
	for _, celula := range celulas {
		if celula == "" {
			return false
		}
		if strings.Trim(celula, "-: ") != "" {
			return false
		}
	}
	return true
}
