// Package log concentra o logger estruturado (slog JSON) e helpers de privacidade.
package log

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"time"
)

// Campos são os atributos fixos presentes em toda linha de log.
type Campos struct {
	Servico        string
	Version        string
	CatalogoVersao string
}

// Novo cria um logger slog em JSON com os campos fixos da plataforma.
func Novo(campos Campos, nivel slog.Level, saida io.Writer) *slog.Logger {
	opcoes := &slog.HandlerOptions{
		Level: nivel,
		ReplaceAttr: func(_ []string, atributo slog.Attr) slog.Attr {
			switch atributo.Key {
			case slog.TimeKey:
				if instante, ok := atributo.Value.Any().(time.Time); ok {
					return slog.String("ts", instante.UTC().Format(time.RFC3339Nano))
				}
			case slog.MessageKey:
				return slog.String("msg", atributo.Value.String())
			}
			return atributo
		},
	}
	handler := slog.NewJSONHandler(saida, opcoes)
	return slog.New(handler).With(
		slog.String("service", campos.Servico),
		slog.String("version", campos.Version),
		slog.String("catalogo_versao", campos.CatalogoVersao),
	)
}

// Hash devolve um identificador curto e irreversível para correlacionar valores sensíveis.
func Hash(valor string) string {
	soma := sha256.Sum256([]byte(valor))
	return "sha256:" + hex.EncodeToString(soma[:8])
}

// Safe substitui qualquer documento ou identificador por seu hash curto, sem expor PII.
func Safe(documento string) string {
	return Hash(documento)
}
