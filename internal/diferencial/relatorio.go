package diferencial

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// EscreverJSON grava o relatório completo em JSON determinístico.
func EscreverJSON(w io.Writer, rel Relatorio) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(rel)
}

// EscreverMarkdown grava um resumo legível do relatório. Nenhum payload ou
// valor sensível é incluído: divergências trazem apenas caminho, motivo e hashes.
func EscreverMarkdown(w io.Writer, rel Relatorio) error {
	var b strings.Builder
	b.WriteString("# Relatório diferencial Go x Java\n\n")
	fmt.Fprintf(&b, "- Gerado em: %s\n", rel.GeradoEm)
	if rel.CatalogoVersao != "" {
		fmt.Fprintf(&b, "- Catálogo: %s\n", rel.CatalogoVersao)
	}
	fmt.Fprintf(&b, "- Total: %d\n- Iguais: %d\n- Divergentes: %d\n- Ignorados: %d\n\n",
		rel.Total, rel.Iguais, rel.Divergentes, rel.Ignorados)

	b.WriteString("## Por regime\n\n")
	b.WriteString("| Regime | Total | Iguais | Divergentes | Ignorados |\n")
	b.WriteString("|---|---:|---:|---:|---:|\n")
	for _, r := range rel.PorRegime {
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d |\n", r.Chave, r.Total, r.Iguais, r.Divergentes, r.Ignorados)
	}
	b.WriteString("\n## Por fonte\n\n")
	b.WriteString("| Fonte | Total | Iguais | Divergentes | Ignorados |\n")
	b.WriteString("|---|---:|---:|---:|---:|\n")
	for _, r := range rel.PorFonte {
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d |\n", r.Chave, r.Total, r.Iguais, r.Divergentes, r.Ignorados)
	}

	b.WriteString("\n## Divergências\n\n")
	if len(rel.Divergencias) == 0 {
		b.WriteString("Nenhuma divergência registrada.\n")
	} else {
		b.WriteString("| Caso | Regime | Fonte | Caminho | Motivo | Hash Go | Hash esperado |\n")
		b.WriteString("|---|---|---|---|---|---|---|\n")
		for _, d := range rel.Divergencias {
			caminho, motivo := "", ""
			if d.Diferenca != nil {
				caminho = d.Diferenca.Caminho
				motivo = d.Diferenca.Motivo
			}
			fmt.Fprintf(&b, "| %s | %s | %s | `%s` | %s | `%s` | `%s` |\n",
				d.Nome, d.Regime, d.Fonte, caminho, motivo, d.HashGo, d.HashEsperado)
		}
		if rel.Truncado {
			b.WriteString("\n_Lista truncada._\n")
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// SalvarDiretorio grava diferencial.json e diferencial.md no diretório.
func SalvarDiretorio(dir string, rel Relatorio) error {
	if strings.TrimSpace(dir) == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	arquivoJSON, err := os.Create(filepath.Join(dir, "diferencial.json"))
	if err != nil {
		return err
	}
	if err := EscreverJSON(arquivoJSON, rel); err != nil {
		arquivoJSON.Close()
		return err
	}
	if err := arquivoJSON.Close(); err != nil {
		return err
	}
	arquivoMD, err := os.Create(filepath.Join(dir, "diferencial.md"))
	if err != nil {
		return err
	}
	if err := EscreverMarkdown(arquivoMD, rel); err != nil {
		arquivoMD.Close()
		return err
	}
	return arquivoMD.Close()
}
