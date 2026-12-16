// Package versao reúne os dados de versão do binário, preenchidos em build.
package versao

import "runtime"

var (
	// Version é a versão do binário (tag ou "dev").
	Version = "dev"
	// Commit é o hash curto do commit de origem.
	Commit = "unknown"
	// DataBuild é a data do build em RFC3339.
	DataBuild = "unknown"
	// CatalogoVersao é a versão do catálogo embutido.
	CatalogoVersao = "nao-embutido"
)

// Info é a resposta de GET /version.
type Info struct {
	Version        string `json:"version"`
	Commit         string `json:"commit"`
	DataBuild      string `json:"data_build"`
	Go             string `json:"go"`
	CatalogoVersao string `json:"catalogo_versao"`
}

// Atual devolve a versão corrente do processo.
func Atual() Info {
	return Info{
		Version:        Version,
		Commit:         Commit,
		DataBuild:      DataBuild,
		Go:             runtime.Version(),
		CatalogoVersao: CatalogoVersao,
	}
}
