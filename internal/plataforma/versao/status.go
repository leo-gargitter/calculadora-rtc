package versao

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	// URLVersaoRemotaPadrao é o endpoint online usado pelo comparador de versões,
	// o mesmo padrão do serviço Java no perfil offline.
	URLVersaoRemotaPadrao = "https://piloto-cbs.tributos.gov.br/servico/calculadora-consumo/api/calculadora/dados-abertos/versao"
	timeoutConexaoPadrao  = 5 * time.Second
	timeoutLeituraPadrao  = 10 * time.Second
	limiteCorpoRemoto     = 1 << 20
)

var semverPadrao = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)`)

// Dados reúne os campos de versão usados na comparação local × remota.
type Dados struct {
	VersaoApp    string `json:"versaoApp"`
	VersaoDB     string `json:"versaoDb"`
	DataVersaoDB string `json:"dataVersaoDb"`
}

// StatusOffline é o contrato de saída de GET /api/versao/status.
type StatusOffline struct {
	AplicacaoAtualizada   bool    `json:"aplicacaoAtualizada"`
	DBAtualizada          bool    `json:"dbAtualizada"`
	DataDBAtualizada      bool    `json:"dataDbAtualizada"`
	VersaoAplicacaoLocal  string  `json:"versaoAplicacaoLocal"`
	VersaoAplicacaoRemota *string `json:"versaoAplicacaoRemota,omitempty"`
	VersaoDBLocal         string  `json:"versaoDbLocal"`
	VersaoDBRemota        *string `json:"versaoDbRemota,omitempty"`
	DataDBLocal           string  `json:"dataDbLocal"`
	DataDBRemota          *string `json:"dataDbRemota,omitempty"`
}

// ConsultaHTTP busca a versão publicada pela instalação online.
type ConsultaHTTP struct {
	URL     string
	Cliente *http.Client
}

// NovaConsultaHTTP monta o cliente com os mesmos tempos limite do serviço Java.
func NovaConsultaHTTP(url string) *ConsultaHTTP {
	transporte := http.DefaultTransport.(*http.Transport).Clone()
	transporte.DialContext = (&net.Dialer{Timeout: timeoutConexaoPadrao}).DialContext
	transporte.ResponseHeaderTimeout = timeoutLeituraPadrao
	return &ConsultaHTTP{
		URL: strings.TrimSpace(url),
		Cliente: &http.Client{
			Transport: transporte,
			Timeout:   timeoutLeituraPadrao,
		},
	}
}

// Consultar lê o JSON de versão remota; qualquer falha de rede, HTTP ou JSON é erro.
func (c *ConsultaHTTP) Consultar(ctx context.Context) (*Dados, error) {
	if c == nil || strings.TrimSpace(c.URL) == "" {
		return nil, errors.New("url da versão remota não configurada")
	}
	cliente := c.Cliente
	if cliente == nil {
		cliente = http.DefaultClient
	}
	requisicao, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSpace(c.URL), nil)
	if err != nil {
		return nil, err
	}
	requisicao.Header.Set("Accept", "application/json")
	resposta, err := cliente.Do(requisicao)
	if err != nil {
		return nil, err
	}
	defer resposta.Body.Close()
	if resposta.StatusCode < http.StatusOK || resposta.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("consulta da versão remota respondeu HTTP %d", resposta.StatusCode)
	}
	var dados Dados
	decodificador := json.NewDecoder(io.LimitReader(resposta.Body, limiteCorpoRemoto))
	if err := decodificador.Decode(&dados); err != nil {
		return nil, fmt.Errorf("resposta da versão remota inválida: %w", err)
	}
	return &dados, nil
}

// MontarStatusOffline compara as versões locais com as remotas como o serviço Java:
// sem versão remota, os campos remotos ficam ausentes e os indicadores falsos.
func MontarStatusOffline(local Dados, remota *Dados) StatusOffline {
	status := StatusOffline{
		VersaoAplicacaoLocal: local.VersaoApp,
		VersaoDBLocal:        local.VersaoDB,
		DataDBLocal:          local.DataVersaoDB,
	}
	if remota == nil {
		return status
	}
	status.VersaoAplicacaoRemota = textoRemoto(remota.VersaoApp)
	status.VersaoDBRemota = textoRemoto(remota.VersaoDB)
	status.DataDBRemota = textoRemoto(remota.DataVersaoDB)
	status.AplicacaoAtualizada = versoesAplicacaoIguais(local.VersaoApp, remota.VersaoApp)
	status.DBAtualizada = textoIgual(local.VersaoDB, remota.VersaoDB)
	status.DataDBAtualizada = textoIgual(local.DataVersaoDB, remota.DataVersaoDB)
	return status
}

func textoRemoto(valor string) *string {
	if valor == "" {
		return nil
	}
	copia := valor
	return &copia
}

func textoIgual(local, remota string) bool {
	return local != "" && local == remota
}

func versoesAplicacaoIguais(local, remota string) bool {
	if local == "" || remota == "" {
		return false
	}
	semverLocal := extrairSemver(local)
	semverRemota := extrairSemver(remota)
	if semverLocal != "" && semverRemota != "" {
		return semverLocal == semverRemota
	}
	return local == remota
}

func extrairSemver(versao string) string {
	if versao == "" {
		return ""
	}
	return semverPadrao.FindString(versao)
}
