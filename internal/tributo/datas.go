package tributo

import (
	"fmt"
	"time"
)

const layoutDataISO = "2006-01-02"

// DataISO interpreta uma data civil no formato AAAA-MM-DD, exigindo exatamente
// 10 caracteres e representação canônica.
func DataISO(texto string) (time.Time, error) {
	if len(texto) != 10 {
		return time.Time{}, fmt.Errorf("%w: %q", ErrDataInvalida, texto)
	}
	d, err := time.Parse(layoutDataISO, texto)
	if err != nil || d.Format(layoutDataISO) != texto {
		return time.Time{}, fmt.Errorf("%w: %q", ErrDataInvalida, texto)
	}
	return d, nil
}
