package regular

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"
)

type httpClientTimeout struct {
	timeout time.Duration
}

func (c *httpClientTimeout) postJSON(url string, corpo []byte) ([]byte, int, error) {
	cliente := &http.Client{Timeout: c.timeout}
	resp, err := cliente.Post(url, "application/json", bytes.NewReader(corpo))
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	dados, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("ler resposta: %w", err)
	}
	return dados, resp.StatusCode, nil
}
