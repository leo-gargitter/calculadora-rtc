package diferencial

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strings"
)

// OpcoesComparacao permite ignorar campos voláteis além dos padrões
// (timestamp e instance).
type OpcoesComparacao struct {
	IgnorarCampos []string
}

var (
	reCodigoSimples = regexp.MustCompile(`^(?:VSN|SIMPLES)-(\d+)$`)
	reCodigoURI     = regexp.MustCompile(`codigo=(?:VSN|SIMPLES)-(\d+)`)
	reDecimal       = regexp.MustCompile(`^-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?$`)
)

// CompararJSON compara dois documentos JSON com deep-equal, tolerando apenas
// diferenças de formatação decimal e diferenças conhecidas de código
// VSN/SIMPLES. Devolve nil quando equivalentes.
func CompararJSON(obtido, esperado []byte, opts OpcoesComparacao) (*Diferenca, error) {
	a, err := decodificarJSON(obtido)
	if err != nil {
		return nil, fmt.Errorf("JSON obtido inválido: %w", err)
	}
	b, err := decodificarJSON(esperado)
	if err != nil {
		return nil, fmt.Errorf("JSON esperado inválido: %w", err)
	}
	ignorar := mapaIgnorados(opts)
	return compararValores(a, b, "$", ignorar), nil
}

func decodificarJSON(dados []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return normalizarEstrutura(v), nil
}

func normalizarEstrutura(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[k] = normalizarEstrutura(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = normalizarEstrutura(val)
		}
		return out
	case string:
		return normalizarTexto(x)
	default:
		return v
	}
}

func normalizarTexto(texto string) string {
	if m := reCodigoSimples.FindStringSubmatch(texto); m != nil {
		return "CODIGO-" + m[1]
	}
	if reCodigoURI.MatchString(texto) {
		return reCodigoURI.ReplaceAllString(texto, "codigo=CODIGO-$1")
	}
	return texto
}

func mapaIgnorados(opts OpcoesComparacao) map[string]bool {
	m := map[string]bool{"timestamp": true, "instance": true}
	for _, campo := range opts.IgnorarCampos {
		if campo = strings.TrimSpace(campo); campo != "" {
			m[campo] = true
		}
	}
	return m
}

func compararValores(a, b any, caminho string, ignorar map[string]bool) *Diferenca {
	if a == nil && b == nil {
		return nil
	}
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok {
			return &Diferenca{Caminho: caminho, Motivo: "tipo diferente: objeto x " + tipoDe(b)}
		}
		chavesX := chavesOrdenadas(x)
		for _, chave := range chavesX {
			if ignorar[chave] {
				continue
			}
			valorA := x[chave]
			valorB, existe := y[chave]
			filho := caminho + "." + chave
			if !existe {
				return &Diferenca{Caminho: filho, Motivo: "campo ausente no esperado"}
			}
			if diff := compararValores(valorA, valorB, filho, ignorar); diff != nil {
				return diff
			}
		}
		for _, chave := range chavesOrdenadas(y) {
			if ignorar[chave] {
				continue
			}
			if _, existe := x[chave]; !existe {
				return &Diferenca{Caminho: caminho + "." + chave, Motivo: "campo extra no obtido"}
			}
		}
		return nil
	case []any:
		y, ok := b.([]any)
		if !ok {
			return &Diferenca{Caminho: caminho, Motivo: "tipo diferente: lista x " + tipoDe(b)}
		}
		if len(x) != len(y) {
			return &Diferenca{Caminho: caminho, Motivo: fmt.Sprintf("tamanho diferente: %d x %d", len(x), len(y))}
		}
		for i := range x {
			if diff := compararValores(x[i], y[i], fmt.Sprintf("%s[%d]", caminho, i), ignorar); diff != nil {
				return diff
			}
		}
		return nil
	case string:
		switch y := b.(type) {
		case string:
			if canonicoDecimal(x) != "" && canonicoDecimal(y) != "" {
				if canonicoDecimal(x) == canonicoDecimal(y) {
					return nil
				}
				return &Diferenca{Caminho: caminho, Motivo: "decimal diferente"}
			}
			if x != y {
				return &Diferenca{Caminho: caminho, Motivo: "texto diferente"}
			}
			return nil
		case json.Number:
			if canonicoDecimal(x) != "" && canonicoDecimal(y.String()) != "" {
				if canonicoDecimal(x) == canonicoDecimal(y.String()) {
					return nil
				}
				return &Diferenca{Caminho: caminho, Motivo: "decimal diferente"}
			}
			return &Diferenca{Caminho: caminho, Motivo: "tipo diferente: texto x número"}
		default:
			return &Diferenca{Caminho: caminho, Motivo: "tipo diferente: texto x " + tipoDe(b)}
		}
	case json.Number:
		switch y := b.(type) {
		case json.Number:
			if canonicoDecimal(x.String()) == canonicoDecimal(y.String()) {
				return nil
			}
			return &Diferenca{Caminho: caminho, Motivo: "decimal diferente"}
		case string:
			if canonicoDecimal(x.String()) != "" && canonicoDecimal(y) != "" {
				if canonicoDecimal(x.String()) == canonicoDecimal(y) {
					return nil
				}
				return &Diferenca{Caminho: caminho, Motivo: "decimal diferente"}
			}
			return &Diferenca{Caminho: caminho, Motivo: "tipo diferente: número x texto"}
		default:
			return &Diferenca{Caminho: caminho, Motivo: "tipo diferente: número x " + tipoDe(b)}
		}
	case bool:
		y, ok := b.(bool)
		if !ok || x != y {
			return &Diferenca{Caminho: caminho, Motivo: "booleano diferente"}
		}
		return nil
	default:
		if fmt.Sprintf("%v", a) != fmt.Sprintf("%v", b) {
			return &Diferenca{Caminho: caminho, Motivo: "valor diferente"}
		}
		return nil
	}
}

func chavesOrdenadas(m map[string]any) []string {
	chaves := make([]string, 0, len(m))
	for chave := range m {
		chaves = append(chaves, chave)
	}
	sort.Strings(chaves)
	return chaves
}

func tipoDe(v any) string {
	switch v.(type) {
	case nil:
		return "nulo"
	case map[string]any:
		return "objeto"
	case []any:
		return "lista"
	case string:
		return "texto"
	case json.Number:
		return "número"
	case bool:
		return "booleano"
	default:
		return fmt.Sprintf("%T", v)
	}
}

func canonicoDecimal(texto string) string {
	if !reDecimal.MatchString(texto) {
		return ""
	}
	rat, ok := new(big.Rat).SetString(texto)
	if !ok {
		return ""
	}
	return rat.RatString()
}
