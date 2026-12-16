// Package erros mantém o catálogo estável de códigos de erro da API.
package erros

import (
	"errors"
	"net/http"
	"sort"
	"strings"
)

// ErrCodigoDesconhecido indica consulta a um código fora do catálogo.
var ErrCodigoDesconhecido = errors.New("erro: código desconhecido")

// Descricao é a entrada do catálogo de erros exposta pela API.
type Descricao struct {
	Codigo    string `json:"codigo"`
	Titulo    string `json:"titulo"`
	Descricao string `json:"descricao"`
	Status    int    `json:"-"`
}

// Falha representa um erro de negócio já traduzido para o código estável.
type Falha struct {
	Codigo   string
	Status   int
	Mensagem string
	Detalhes []string
}

// Error devolve o código e a mensagem da falha.
func (f Falha) Error() string {
	return f.Codigo + ": " + f.Mensagem
}

// Buscar devolve a descrição catalogada do código.
func Buscar(codigo string) (Descricao, bool) {
	d, ok := catalogo[codigo]
	if ok {
		return d, true
	}
	if strings.HasPrefix(codigo, "VSN-") {
		d, ok = catalogo["SIMPLES-"+strings.TrimPrefix(codigo, "VSN-")]
	}
	return d, ok
}

// DoCodigo devolve a descrição ou ErrCodigoDesconhecido.
func DoCodigo(codigo string) (Descricao, error) {
	d, ok := Buscar(codigo)
	if !ok {
		return Descricao{}, ErrCodigoDesconhecido
	}
	return d, nil
}

// NovaFalha monta uma Falha a partir do catálogo; código desconhecido vira 500.
func NovaFalha(codigo string, detalhes ...string) Falha {
	d, ok := Buscar(codigo)
	if !ok {
		d = Descricao{Codigo: codigo, Titulo: "Erro interno do sistema", Status: http.StatusInternalServerError}
	}
	return Falha{Codigo: d.Codigo, Status: d.Status, Mensagem: d.Titulo, Detalhes: detalhes}
}

// Listar devolve todas as descrições em ordem estável de código.
func Listar() []Descricao {
	codigos := make([]string, 0, len(catalogo))
	for codigo := range catalogo {
		codigos = append(codigos, codigo)
	}
	sort.Strings(codigos)
	out := make([]Descricao, 0, len(codigos))
	for _, codigo := range codigos {
		out = append(out, catalogo[codigo])
	}
	return out
}
