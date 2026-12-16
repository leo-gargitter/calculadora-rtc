package diferencial

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// HTTPCliente é a fatia mínima de *http.Client usada pelo harness.
type HTTPCliente interface {
	Do(req *http.Request) (*http.Response, error)
}

var clientePadrao HTTPCliente = &http.Client{Timeout: 15 * time.Second}

func montarURL(base, caminho string, parametros map[string]string) (string, error) {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		return "", fmt.Errorf("URL base vazia")
	}
	caminho = strings.TrimSpace(caminho)
	if caminho == "" {
		caminho = "/"
	}
	restantes := make(map[string]string, len(parametros))
	for chave, valor := range parametros {
		restantes[chave] = valor
	}
	for chave, valor := range restantes {
		marcador := "{" + chave + "}"
		if strings.Contains(caminho, marcador) {
			caminho = strings.ReplaceAll(caminho, marcador, url.PathEscape(valor))
			delete(restantes, chave)
		}
	}
	if !strings.HasPrefix(caminho, "/") {
		caminho = "/" + caminho
	}
	if strings.HasSuffix(base, "/api") && strings.HasPrefix(caminho, "/api/") {
		caminho = strings.TrimPrefix(caminho, "/api")
	}
	u, err := url.Parse(base + caminho)
	if err != nil {
		return "", err
	}
	if len(restantes) > 0 {
		valores := url.Values{}
		chaves := make([]string, 0, len(restantes))
		for chave := range restantes {
			chaves = append(chaves, chave)
		}
		sort.Strings(chaves)
		for _, chave := range chaves {
			valores.Set(chave, restantes[chave])
		}
		u.RawQuery = valores.Encode()
	}
	return u.String(), nil
}

func executarHTTP(ctx context.Context, cliente HTTPCliente, base string, caso Caso) (Resposta, error) {
	if cliente == nil {
		cliente = clientePadrao
	}
	destino, err := montarURL(base, caso.Caminho, caso.Parametros)
	if err != nil {
		return Resposta{}, err
	}
	metodo := strings.ToUpper(strings.TrimSpace(caso.Metodo))
	if metodo == "" {
		metodo = http.MethodPost
	}
	var corpo io.Reader
	if len(bytes.TrimSpace(caso.Requisicao)) > 0 {
		corpo = bytes.NewReader(caso.Requisicao)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, destino, corpo)
	if err != nil {
		return Resposta{}, err
	}
	if corpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	resp, err := cliente.Do(req)
	if err != nil {
		return Resposta{}, err
	}
	defer resp.Body.Close()
	lidos, err := io.ReadAll(resp.Body)
	if err != nil {
		return Resposta{}, err
	}
	return Resposta{Status: resp.StatusCode, Corpo: lidos}, nil
}

func hashCurto(dados []byte) string {
	if len(dados) == 0 {
		return ""
	}
	soma := sha256.Sum256(dados)
	return hex.EncodeToString(soma[:8])
}

// ExecutarCasoOracle chama o oráculo Java no caminho do caso.
func ExecutarCasoOracle(ctx context.Context, cliente HTTPCliente, base string, caso Caso) (Resposta, error) {
	return executarHTTP(ctx, cliente, base, caso)
}
