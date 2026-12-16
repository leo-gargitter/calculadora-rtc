package regular

import (
	"fmt"
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

// AvaliarExpressao avalia uma expressão aritmética com aritmética decimal
// exata e divisão de 34 dígitos significativos, equivalente ao avaliador do
// serviço Java.
func AvaliarExpressao(expressao string, variaveis map[string]tributo.Decimal) (tributo.Decimal, error) {
	expr := strings.TrimSpace(expressao)
	if v, ok := variaveis[expr]; ok {
		return v, nil
	}
	tokens, err := tokenizarExpressao(expr)
	if err != nil {
		return tributo.Decimal{}, err
	}
	p := &parserExpressao{tokens: tokens, variaveis: variaveis}
	resultado, err := p.parseExpressao()
	if err != nil {
		return tributo.Decimal{}, err
	}
	if p.pos < len(p.tokens) {
		return tributo.Decimal{}, fmt.Errorf("expressão inválida: token inesperado %q", p.tokens[p.pos].texto)
	}
	return resultado, nil
}

type tipoToken int

const (
	tokenNumero tipoToken = iota
	tokenIdentificador
	tokenOperador
	tokenAbre
	tokenFecha
)

type tokenExpressao struct {
	tipo   tipoToken
	texto  string
	numero tributo.Decimal
}

func tokenizarExpressao(expr string) ([]tokenExpressao, error) {
	var tokens []tokenExpressao
	i := 0
	for i < len(expr) {
		c := expr[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case c == '(':
			tokens = append(tokens, tokenExpressao{tipo: tokenAbre, texto: "("})
			i++
		case c == ')':
			tokens = append(tokens, tokenExpressao{tipo: tokenFecha, texto: ")"})
			i++
		case c == '+' || c == '-' || c == '*' || c == '/':
			tokens = append(tokens, tokenExpressao{tipo: tokenOperador, texto: string(c)})
			i++
		case c >= '0' && c <= '9' || c == '.':
			inicio := i
			ponto := false
			for i < len(expr) && ((expr[i] >= '0' && expr[i] <= '9') || (expr[i] == '.' && !ponto)) {
				if expr[i] == '.' {
					ponto = true
				}
				i++
			}
			texto := expr[inicio:i]
			num, err := tributo.Parse(texto)
			if err != nil {
				return nil, fmt.Errorf("número inválido na expressão %q: %w", texto, err)
			}
			tokens = append(tokens, tokenExpressao{tipo: tokenNumero, texto: texto, numero: num})
		case c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z'):
			inicio := i
			for i < len(expr) && (expr[i] == '_' || (expr[i] >= 'a' && expr[i] <= 'z') || (expr[i] >= 'A' && expr[i] <= 'Z') || (expr[i] >= '0' && expr[i] <= '9')) {
				i++
			}
			tokens = append(tokens, tokenExpressao{tipo: tokenIdentificador, texto: expr[inicio:i]})
		default:
			return nil, fmt.Errorf("caractere inválido na expressão: %q", c)
		}
	}
	return tokens, nil
}

type parserExpressao struct {
	tokens    []tokenExpressao
	pos       int
	variaveis map[string]tributo.Decimal
}

func (p *parserExpressao) atual() (tokenExpressao, bool) {
	if p.pos >= len(p.tokens) {
		return tokenExpressao{}, false
	}
	return p.tokens[p.pos], true
}

func (p *parserExpressao) consumir() tokenExpressao {
	t := p.tokens[p.pos]
	p.pos++
	return t
}

func (p *parserExpressao) parseExpressao() (tributo.Decimal, error) {
	valor, err := p.parseTermo()
	if err != nil {
		return tributo.Decimal{}, err
	}
	for {
		t, ok := p.atual()
		if !ok || t.tipo != tokenOperador || (t.texto != "+" && t.texto != "-") {
			break
		}
		p.consumir()
		direita, err := p.parseTermo()
		if err != nil {
			return tributo.Decimal{}, err
		}
		if t.texto == "+" {
			valor = valor.Somar(direita)
		} else {
			valor = valor.Subtrair(direita)
		}
	}
	return valor, nil
}

func (p *parserExpressao) parseTermo() (tributo.Decimal, error) {
	valor, err := p.parseFator()
	if err != nil {
		return tributo.Decimal{}, err
	}
	for {
		t, ok := p.atual()
		if !ok || t.tipo != tokenOperador || (t.texto != "*" && t.texto != "/") {
			break
		}
		p.consumir()
		direita, err := p.parseFator()
		if err != nil {
			return tributo.Decimal{}, err
		}
		if t.texto == "*" {
			valor = valor.Multiplicar(direita)
		} else {
			valor, err = valor.DividirContexto(direita, 34)
			if err != nil {
				return tributo.Decimal{}, err
			}
		}
	}
	return valor, nil
}

func (p *parserExpressao) parseFator() (tributo.Decimal, error) {
	t, ok := p.atual()
	if !ok {
		return tributo.Decimal{}, fmt.Errorf("expressão incompleta")
	}
	if t.tipo == tokenOperador && (t.texto == "+" || t.texto == "-") {
		p.consumir()
		valor, err := p.parseFator()
		if err != nil {
			return tributo.Decimal{}, err
		}
		if t.texto == "-" {
			return valor.Neg(), nil
		}
		return valor, nil
	}
	if t.tipo == tokenAbre {
		p.consumir()
		valor, err := p.parseExpressao()
		if err != nil {
			return tributo.Decimal{}, err
		}
		fecha, ok := p.atual()
		if !ok || fecha.tipo != tokenFecha {
			return tributo.Decimal{}, fmt.Errorf("parêntese não fechado")
		}
		p.consumir()
		return valor, nil
	}
	if t.tipo == tokenNumero {
		p.consumir()
		return t.numero, nil
	}
	if t.tipo == tokenIdentificador {
		p.consumir()
		valor, ok := p.variaveis[t.texto]
		if !ok {
			return tributo.Decimal{}, fmt.Errorf("variável não definida na expressão: %s", t.texto)
		}
		return valor, nil
	}
	return tributo.Decimal{}, fmt.Errorf("token inesperado na expressão: %q", t.texto)
}
