package erros

import (
	"errors"
	"net/http"
	"sort"
	"strings"
)

type Tipo struct {
	Codigo    string
	Titulo    string
	Descricao string
	Status    int
}

type Descricao struct {
	Codigo    string `json:"codigo"`
	Titulo    string `json:"titulo"`
	Descricao string `json:"descricao"`
}

type Erro struct {
	Codigo     string   `json:"codigo"`
	Mensagem   string   `json:"mensagem"`
	Detalhes   []string `json:"detalhes,omitempty"`
	StatusCode int      `json:"-"`
}

func (e *Erro) Error() string {
	if e == nil {
		return ""
	}
	if e.Mensagem == "" {
		return e.Codigo
	}
	return e.Codigo + ": " + e.Mensagem
}

func (e *Erro) StatusHTTP() int {
	if e == nil || e.StatusCode == 0 {
		return http.StatusInternalServerError
	}
	return e.StatusCode
}

func (e *Erro) CodigoErro() string {
	if e == nil {
		return ""
	}
	return e.Codigo
}

func (e *Erro) MensagemErro() string {
	if e == nil {
		return ""
	}
	return e.Mensagem
}

func (e *Erro) DetalhesErro() []string {
	if e == nil {
		return nil
	}
	return append([]string(nil), e.Detalhes...)
}

var catalogo = func() map[string]Tipo {
	indice := make(map[string]Tipo, len(listaCatalogo))
	for _, tipo := range listaCatalogo {
		indice[tipo.Codigo] = tipo
	}
	return indice
}()

func normalizarCodigo(codigo string) string {
	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	if strings.HasPrefix(codigo, "VSN-") {
		return "SIMPLES-" + strings.TrimPrefix(codigo, "VSN-")
	}
	return codigo
}

func Buscar(codigo string) (Tipo, bool) {
	tipo, ok := catalogo[normalizarCodigo(codigo)]
	return tipo, ok
}

func Descrever(codigo string) (Descricao, bool) {
	tipo, ok := Buscar(codigo)
	if !ok {
		return Descricao{}, false
	}
	return Descricao{Codigo: tipo.Codigo, Titulo: tipo.Titulo, Descricao: tipo.Descricao}, true
}

func Todos() []Tipo {
	todos := make([]Tipo, 0, len(listaCatalogo))
	todos = append(todos, listaCatalogo...)
	sort.Slice(todos, func(i, j int) bool {
		return todos[i].Codigo < todos[j].Codigo
	})
	return todos
}

func Novo(codigo, mensagem string, detalhes ...string) *Erro {
	status := http.StatusUnprocessableEntity
	if tipo, ok := Buscar(codigo); ok {
		status = tipo.Status
		if mensagem == "" {
			mensagem = tipo.Descricao
		}
	}
	return NovoComStatus(codigo, status, mensagem, detalhes...)
}

func NovoComStatus(codigo string, status int, mensagem string, detalhes ...string) *Erro {
	if status <= 0 {
		status = http.StatusInternalServerError
	}
	return &Erro{
		Codigo:     codigo,
		Mensagem:   mensagem,
		Detalhes:   append([]string(nil), detalhes...),
		StatusCode: status,
	}
}

func De(err error) *Erro {
	if err == nil {
		return nil
	}
	var estruturado *Erro
	if errors.As(err, &estruturado) {
		return estruturado
	}
	return NovoComStatus("HTTP-500", http.StatusInternalServerError, "erro interno")
}
