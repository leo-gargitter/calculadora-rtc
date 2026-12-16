package tributo

import (
	"fmt"
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
)

// Tributo identifica um dos tributos do consumo do catálogo oficial.
// O IBS é representado pelas duas parcelas oficiais: IBSUF (estadual) e
// IBSMun (municipal).
type Tributo string

const (
	IS     Tributo = "IS"
	CBS    Tributo = "CBS"
	IBSUF  Tributo = "IBSUF"
	IBSMun Tributo = "IBSMun"
)

// ID retorna o identificador oficial do tributo no catálogo.
func (t Tributo) ID() int64 {
	switch t {
	case IS:
		return catalogo.TributoIS
	case CBS:
		return catalogo.TributoCBS
	case IBSUF:
		return catalogo.TributoIBSUF
	case IBSMun:
		return catalogo.TributoIBSMun
	default:
		return 0
	}
}

// Sigla retorna a sigla oficial do tributo.
func (t Tributo) Sigla() string {
	if t.Validar() != nil {
		return ""
	}
	return string(t)
}

// Nome retorna o nome oficial do tributo.
func (t Tributo) Nome() string {
	switch t {
	case IS:
		return "Imposto Seletivo"
	case CBS:
		return "Contribuição Social sobre Bens e Serviços"
	case IBSUF, IBSMun:
		return "Imposto sobre Bens e Serviços"
	default:
		return ""
	}
}

// Validar confirma que o tributo é suportado pelo núcleo.
func (t Tributo) Validar() error {
	if t.ID() <= 0 {
		return fmt.Errorf("%w: %q", ErrTributoInvalido, string(t))
	}
	return nil
}

// ParseTributo interpreta a sigla de um tributo oficial.
func ParseTributo(valor string) (Tributo, error) {
	switch strings.ToUpper(strings.TrimSpace(valor)) {
	case "IS":
		return IS, nil
	case "CBS":
		return CBS, nil
	case "IBSUF", "IBS_UF", "IBS-UF", "IBS-ESTADUAL":
		return IBSUF, nil
	case "IBSMUN", "IBS_MUN", "IBS-MUN", "IBS-MUNICIPAL":
		return IBSMun, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrTributoInvalido, valor)
	}
}

// TributoDeCatalogo resolve o tributo a partir do ID e da sigla vindos do
// catálogo, preservando a compatibilidade com ambos os campos.
func TributoDeCatalogo(id int64, sigla string) (Tributo, error) {
	if t, err := ParseTributo(sigla); err == nil {
		return t, nil
	}
	switch id {
	case catalogo.TributoIS:
		return IS, nil
	case catalogo.TributoCBS:
		return CBS, nil
	case catalogo.TributoIBSUF:
		return IBSUF, nil
	case catalogo.TributoIBSMun:
		return IBSMun, nil
	default:
		return "", fmt.Errorf("%w: id %d, sigla %q", ErrTributoInvalido, id, sigla)
	}
}
