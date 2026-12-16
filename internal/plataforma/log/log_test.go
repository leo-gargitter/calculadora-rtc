package log

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestSafeNaoExpoeValor(t *testing.T) {
	documento := "123.456.789-09"
	primeiro := Safe(documento)
	segundo := Safe(documento)

	if !strings.HasPrefix(primeiro, "sha256:") {
		t.Fatalf("formato inesperado: %q", primeiro)
	}
	if primeiro != segundo {
		t.Fatal("hash deveria ser determinístico")
	}
	if strings.Contains(primeiro, documento) || len(primeiro) > 40 {
		t.Fatalf("hash expõe valor ou é longo demais: %q", primeiro)
	}
	if Safe("outro documento") == primeiro {
		t.Fatal("documentos diferentes deveriam gerar hashes diferentes")
	}
}

func TestNovoEmiteJSONComCamposFixos(t *testing.T) {
	var saida bytes.Buffer
	logger := Novo(Campos{Servico: "rtc", Version: "1.0.0", CatalogoVersao: "2026.1"}, slog.LevelInfo, &saida)

	logger.Info("requisicao", "rota", "/health/live", "status", 200)

	var linha map[string]any
	if err := json.Unmarshal(saida.Bytes(), &linha); err != nil {
		t.Fatalf("log não é JSON válido: %v (%q)", err, saida.String())
	}
	for _, chave := range []string{"ts", "level", "msg", "service", "version", "catalogo_versao", "rota", "status"} {
		if _, existe := linha[chave]; !existe {
			t.Fatalf("campo %q ausente em %v", chave, linha)
		}
	}
	if _, existe := linha["time"]; existe {
		t.Fatalf("campo time deveria ter sido renomeado para ts: %v", linha)
	}
	if _, err := time.Parse(time.RFC3339Nano, linha["ts"].(string)); err != nil {
		t.Fatalf("ts inválido: %v", err)
	}
	if linha["service"] != "rtc" || linha["msg"] != "requisicao" {
		t.Fatalf("valores inesperados: %v", linha)
	}
}

func TestNivelMinimo(t *testing.T) {
	var saida bytes.Buffer
	logger := Novo(Campos{Servico: "rtc"}, slog.LevelWarn, &saida)

	logger.Info("ignorado")
	if saida.Len() != 0 {
		t.Fatalf("info deveria ser filtrado em nível warn: %q", saida.String())
	}
	logger.Warn("mantido")
	if saida.Len() == 0 {
		t.Fatal("warn deveria ser emitido")
	}
}
