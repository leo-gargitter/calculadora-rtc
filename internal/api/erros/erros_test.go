package erros

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestCatalogoEstavel(t *testing.T) {
	descricoes := Listar()
	if len(descricoes) < 80 {
		t.Fatalf("catálogo pequeno demais: %d", len(descricoes))
	}
	visto := make(map[string]bool, len(descricoes))
	for i, d := range descricoes {
		if !strings.HasPrefix(d.Codigo, "REG-") && !strings.HasPrefix(d.Codigo, "SIMPLES-") && !strings.HasPrefix(d.Codigo, "CAL-") && !strings.HasPrefix(d.Codigo, "VAL-") {
			t.Fatalf("prefixo inválido: %q", d.Codigo)
		}
		if visto[d.Codigo] {
			t.Fatalf("código duplicado: %q", d.Codigo)
		}
		visto[d.Codigo] = true
		if i > 0 && descricoes[i-1].Codigo >= d.Codigo {
			t.Fatalf("ordem instável: %q antes de %q", descricoes[i-1].Codigo, d.Codigo)
		}
		if d.Titulo == "" || d.Descricao == "" {
			t.Fatalf("descrição incompleta para %q", d.Codigo)
		}
		if d.Status < 400 {
			t.Fatalf("status inválido para %q: %d", d.Codigo, d.Status)
		}
		if armazenado, ok := catalogo[d.Codigo]; !ok || armazenado.Codigo != d.Codigo {
			t.Fatalf("chave e código divergem para %q", d.Codigo)
		}
	}
	for _, codigo := range []string{
		"REG-001", "REG-020", "REG-038", "REG-039", "REG-040", "REG-041", "REG-042", "REG-043", "REG-044", "REG-090", "REG-099",
		"SIMPLES-001", "SIMPLES-051", "SIMPLES-090", "SIMPLES-099", "SIMPLES-999", "VAL-010", "VAL-013",
	} {
		if !visto[codigo] {
			t.Fatalf("código obrigatório ausente: %q", codigo)
		}
	}
}

func TestBuscarDoCodigoENovaFalha(t *testing.T) {
	d, ok := Buscar("REG-020")
	if !ok || d.Titulo != "UF não encontrada" || d.Status != http.StatusUnprocessableEntity {
		t.Fatalf("REG-020 inesperado: %+v ok=%v", d, ok)
	}
	if _, err := DoCodigo("NAO-EXISTE"); !errors.Is(err, ErrCodigoDesconhecido) {
		t.Fatalf("erro=%v", err)
	}
	if d, err := DoCodigo("SIMPLES-001"); err != nil || d.Codigo != "SIMPLES-001" {
		t.Fatalf("SIMPLES-001 inesperado: %+v err=%v", d, err)
	}

	falha := NovaFalha("REG-001", "ncm", "nbs")
	if falha.Codigo != "REG-001" || falha.Status != http.StatusUnprocessableEntity || len(falha.Detalhes) != 2 {
		t.Fatalf("falha inesperada: %+v", falha)
	}
	if got := falha.Error(); !strings.Contains(got, "REG-001") {
		t.Fatalf("Error()=%q", got)
	}

	desconhecido := NovaFalha("REG-777")
	if desconhecido.Codigo != "REG-777" || desconhecido.Status != http.StatusInternalServerError {
		t.Fatalf("código desconhecido inesperado: %+v", desconhecido)
	}
}
