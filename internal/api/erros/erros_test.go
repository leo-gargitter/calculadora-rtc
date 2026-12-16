package erros

import (
	"errors"
	"net/http"
	"testing"
)

func TestCatalogoTemCodigosEstaveis(t *testing.T) {
	esperados := []string{
		"REG-001", "REG-011", "REG-024", "REG-028", "REG-029", "REG-038",
		"SIMPLES-001", "SIMPLES-011", "SIMPLES-027", "SIMPLES-051", "SIMPLES-999",
	}
	for _, codigo := range esperados {
		tipo, ok := Buscar(codigo)
		if !ok {
			t.Fatalf("código %s ausente no catálogo", codigo)
		}
		if tipo.Titulo == "" || tipo.Descricao == "" || tipo.Status < 400 || tipo.Status > 599 {
			t.Fatalf("entrada inválida para %s: %+v", codigo, tipo)
		}
	}

	vistos := make(map[string]bool)
	for _, tipo := range Todos() {
		if vistos[tipo.Codigo] {
			t.Fatalf("código duplicado: %s", tipo.Codigo)
		}
		vistos[tipo.Codigo] = true
		if len(tipo.Codigo) != len("REG-000") && len(tipo.Codigo) != len("SIMPLES-000") {
			t.Fatalf("formato inesperado: %s", tipo.Codigo)
		}
	}
}

func TestBuscarNormalizaEAceitaAliasVSN(t *testing.T) {
	tipo, ok := Buscar(" reg-011 ")
	if !ok || tipo.Codigo != "REG-011" || tipo.Status != http.StatusUnprocessableEntity {
		t.Fatalf("REG-011 inesperado: %+v ok=%v", tipo, ok)
	}
	if tipo, ok := Buscar("REG-024"); !ok || tipo.Status != http.StatusBadRequest {
		t.Fatalf("REG-024 deveria ser 400: %+v ok=%v", tipo, ok)
	}
	simples, ok := Buscar("SIMPLES-011")
	if !ok || simples.Titulo != "Lista de itens vazia" {
		t.Fatalf("SIMPLES-011 inesperado: %+v ok=%v", simples, ok)
	}
	alias, ok := Buscar("VSN-011")
	if !ok || alias.Codigo != "SIMPLES-011" {
		t.Fatalf("alias VSN-011 inesperado: %+v ok=%v", alias, ok)
	}
	if _, ok := Buscar("NAO-EXISTE"); ok {
		t.Fatal("código inexistente não deveria ser encontrado")
	}
}

func TestDescreverENovo(t *testing.T) {
	descricao, ok := Descrever("REG-011")
	if !ok || descricao.Codigo != "REG-011" || descricao.Titulo != "NCM não vinculada" || descricao.Descricao == "" {
		t.Fatalf("descrição inesperada: %+v ok=%v", descricao, ok)
	}

	erro := Novo("REG-011", "")
	if erro.StatusHTTP() != http.StatusUnprocessableEntity || erro.Mensagem != descricao.Descricao {
		t.Fatalf("Novo(REG-011) inesperado: %+v", erro)
	}
	detalhes := []string{"campo ncm"}
	erro = Novo("REG-029", "mensagem customizada", detalhes...)
	detalhes[0] = "mutado"
	if erro.Mensagem != "mensagem customizada" || len(erro.Detalhes) != 1 || erro.Detalhes[0] != "campo ncm" {
		t.Fatalf("detalhes/mensagem inesperados: %+v", erro)
	}

	if De(nil) != nil {
		t.Fatal("De(nil) deveria ser nil")
	}
	generico := De(errors.New("CPF 12345678909"))
	if generico.Codigo != "HTTP-500" || generico.StatusHTTP() != http.StatusInternalServerError || generico.Mensagem != "erro interno" {
		t.Fatalf("erro genérico inesperado: %+v", generico)
	}
	estruturado := De(erro)
	if estruturado != erro {
		t.Fatalf("De deveria preservar erro estruturado: %+v", estruturado)
	}
}
