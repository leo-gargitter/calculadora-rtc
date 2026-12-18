// Package regimebase reúne o estado comum aos serviços de regime tributário.
package regimebase

import "github.com/leo-gargitter/calculadora-rtc/internal/catalogo"

// Base contém o catálogo oficial compartilhado pelos serviços de regime.
type Base struct {
	Catalogo *catalogo.Catalogo
}

// Novo cria a base comum com o catálogo informado.
func Novo(cat *catalogo.Catalogo) Base {
	return Base{Catalogo: cat}
}

// Pronto informa se a base tem catálogo disponível.
func (b Base) Pronto() bool {
	return b.Catalogo != nil
}
