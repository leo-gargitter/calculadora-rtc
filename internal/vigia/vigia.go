package vigia

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Executar coleta as fontes, compara com a linha de base, abre issue quando há
// mudanças e grava o novo estado conforme as opções.
func Executar(ctx context.Context, op Opcoes) (Resultado, error) {
	if len(op.Fontes) == 0 {
		return Resultado{}, errors.New("nenhuma fonte configurada")
	}
	anterior := EstadoNovo()
	if caminho := strings.TrimSpace(op.EstadoPath); caminho != "" {
		estado, _, err := CarregarEstado(caminho)
		if err != nil {
			return Resultado{}, err
		}
		anterior = estado
	}

	atual := map[string]string{}
	for _, fonte := range op.Fontes {
		if fonte == nil {
			return Resultado{}, errors.New("fonte nula")
		}
		assinaturas, err := fonte.Coletar(ctx)
		if err != nil {
			return Resultado{}, fmt.Errorf("coletar %s: %w", fonte.Nome(), err)
		}
		for chave, hash := range assinaturas {
			if chave = strings.TrimSpace(chave); chave == "" || strings.TrimSpace(hash) == "" {
				return Resultado{}, fmt.Errorf("assinatura vazia em %s", fonte.Nome())
			}
			if _, duplicada := atual[chave]; duplicada {
				return Resultado{}, fmt.Errorf("assinatura duplicada: %s", chave)
			}
			atual[chave] = hash
		}
	}
	if len(atual) == 0 {
		return Resultado{}, errors.New("nenhuma assinatura coletada")
	}

	resultado := Resultado{
		Estado:   Estado{Versao: VersaoEstado, Fontes: atual},
		Baseline: len(anterior.Fontes) == 0,
	}
	if !resultado.Baseline {
		resultado.Mudancas = Comparar(anterior.Fontes, atual)
	}

	if len(resultado.Mudancas) > 0 && op.AbrirIssue {
		if op.ClienteIssue == nil {
			return Resultado{}, errors.New("cliente de issue obrigatório para abrir issue")
		}
		titulo := strings.TrimSpace(op.TituloIssue)
		if titulo == "" {
			titulo = TituloIssuePadrao
		}
		numero, criada, err := op.ClienteIssue.Abrir(ctx, titulo, CorpoIssue(resultado.Mudancas), nil)
		if err != nil {
			return Resultado{}, err
		}
		resultado.IssueNumero = numero
		resultado.IssueCriada = criada
	}

	if op.GravarEstado && strings.TrimSpace(op.EstadoPath) != "" && (resultado.Baseline || len(resultado.Mudancas) > 0) {
		if err := SalvarEstado(op.EstadoPath, resultado.Estado); err != nil {
			return Resultado{}, err
		}
		resultado.EstadoGravado = true
	}
	return resultado, nil
}
