package simples

import (
	"encoding/json"

	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

// OperacaoEntrada é o contrato comum das duas rotas de cálculo do Simples
// Nacional (clássico e não assistido). Campos do vocabulário NFS-e e CRT
// convivem aqui e são validados conforme o documento.
type OperacaoEntrada struct {
	ID                string             `json:"id"`
	Versao            string             `json:"versao"`
	Data              string             `json:"data"`
	TpDoc             string             `json:"tpDoc"`
	CRT               string             `json:"CRT"`
	TpRegimeIBSCBS    string             `json:"tpRegimeIBSCBS"`
	OpSimpNac         string             `json:"opSimpNac"`
	RegApIBSCBSSN     string             `json:"regApIBSCBSSN"`
	RegApTribSN       string             `json:"regApTribSN"`
	TpEnteGov         string             `json:"tpEnteGov"`
	AliquotasEfetivas *AliquotasEfetivas `json:"aliquotasEfetivas"`
	Itens             []ItemEntrada      `json:"itens"`
}

// ItemEntrada é o item recebido nas duas rotas.
type ItemEntrada struct {
	Numero               *int   `json:"numero"`
	CAtivSN              string `json:"cAtivSN"`
	CClassTrib           string `json:"cClassTrib"`
	NBS                  string `json:"NBS"`
	NCM                  string `json:"NCM"`
	BaseCalculo          string `json:"baseCalculo"`
	ValorImpostoSeletivo string `json:"valorImpostoSeletivo"`
	PIBSSN               string `json:"pIBSSN"`
	PCBSSN               string `json:"pCBSSN"`
	TribISSQN            string `json:"tribISSQN"`
	TpRetISSQN           string `json:"tpRetISSQN"`
	TpBM                 string `json:"tpBM"`
}

// UnmarshalJSON aceita os aliases ncm/NCM e nbs/NBS usados pelos Java.
func (i *ItemEntrada) UnmarshalJSON(dados []byte) error {
	type alias ItemEntrada
	aux := struct {
		*alias
		NCMAlt string `json:"ncm"`
		NBSAlt string `json:"nbs"`
	}{alias: (*alias)(i)}
	if err := json.Unmarshal(dados, &aux); err != nil {
		return err
	}
	if i.NCM == "" {
		i.NCM = aux.NCMAlt
	}
	if i.NBS == "" {
		i.NBS = aux.NBSAlt
	}
	return nil
}

// AliquotasEfetivas é a linha de alíquotas do contribuinte no cálculo não
// assistido.
type AliquotasEfetivas struct {
	FatorR               *bool          `json:"fatorR"`
	ImpedimentoSublimite *bool          `json:"impedimentoSublimite"`
	AnexoI               *AnexoParUnico `json:"anexoI"`
	AnexoII              *AnexoParUnico `json:"anexoII"`
	AnexoIII             *AnexoComIss   `json:"anexoIII"`
	AnexoIV              *AnexoComIss   `json:"anexoIV"`
	AnexoV               *AnexoComIss   `json:"anexoV"`
}

type AnexoParUnico struct {
	PCBSSN string `json:"pCBSSN"`
	PIBSSN string `json:"pIBSSN"`
}

type AnexoComIss struct {
	PCBSSN               string        `json:"pCBSSN"`
	PIBSSN               string        `json:"pIBSSN"`
	SemRedistribuicaoISS *ParAliquotas `json:"semRedistribuicaoISS"`
}

type ParAliquotas struct {
	PCBSSN string `json:"pCBSSN"`
	PIBSSN string `json:"pIBSSN"`
}

type OperacaoSaida struct {
	Oper               OperacaoOut            `json:"oper"`
	ResolucaoAliquotas *ResolucaoAliquotasOut `json:"resolucaoAliquotas,omitempty"`
	Objetos            []ObjetoOut            `json:"objetos"`
	Total              *TotalOut              `json:"total,omitempty"`
}

type OperacaoOut struct {
	Data           string  `json:"data,omitempty"`
	TpDoc          string  `json:"tpDoc,omitempty"`
	CRT            string  `json:"CRT,omitempty"`
	TpRegimeIBSCBS *string `json:"tpRegimeIBSCBS,omitempty"`
	OpSimpNac      *string `json:"opSimpNac,omitempty"`
	RegApIBSCBSSN  *string `json:"regApIBSCBSSN,omitempty"`
	RegApTribSN    *string `json:"regApTribSN,omitempty"`
	TpEnteGov      *string `json:"tpEnteGov,omitempty"`
	RegimeApuracao *string `json:"regimeApuracao,omitempty"`
}

type ResolucaoAliquotasOut struct {
	FatorR       *bool              `json:"fatorR"`
	IndSublimite bool               `json:"indSublimite"`
	Itens        []ResolucaoItemOut `json:"itens"`
	Avisos       []string           `json:"avisos"`
}

type ResolucaoItemOut struct {
	Numero        *int     `json:"numero"`
	CAtivSN       *string  `json:"cAtivSN"`
	AnexoAplicado *string  `json:"anexoAplicado"`
	TipoAliquota  *string  `json:"tipoAliquota"`
	RegraAliquota *string  `json:"regraAliquota"`
	PIBSSN        *string  `json:"pIBSSN"`
	PCBSSN        *string  `json:"pCBSSN"`
	Motivo        string   `json:"motivo"`
	Avisos        []string `json:"avisos"`
}

type ObjetoOut struct {
	NObj         int              `json:"nObj"`
	EstadoItem   string           `json:"estadoItem"`
	MotivoEstado *MotivoEstadoOut `json:"motivoEstado,omitempty"`
	TribCalc     *TributosOut     `json:"tribCalc,omitempty"`
	Erros        []detalheErro    `json:"erros,omitempty"`
}

type MotivoEstadoOut struct {
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
}

type TributosOut struct {
	VRBSNitem       string           `json:"vRBSNitem"`
	TpRBSN          int              `json:"tpRBSN"`
	TpRBSNDescricao string           `json:"tpRBSNDescricao"`
	VBC             *string          `json:"vBC,omitempty"`
	PIBSSN          *string          `json:"pIBSSN,omitempty"`
	VIBSSN          *string          `json:"vIBSSN,omitempty"`
	VIBSPendSusp    *string          `json:"vIBSPendSusp,omitempty"`
	PCBSSN          *string          `json:"pCBSSN,omitempty"`
	VCBSSN          *string          `json:"vCBSSN,omitempty"`
	VCBSPendSusp    *string          `json:"vCBSPendSusp,omitempty"`
	IS              *ImpostoSeletivo `json:"IS,omitempty"`
	TotalItem       *string          `json:"totalItem,omitempty"`
	MemoriaCalculo  *MemoriaOut      `json:"memoriaCalculo,omitempty"`
}

type ImpostoSeletivo struct {
	Valor string `json:"valor"`
}

type MemoriaOut struct {
	CBS string `json:"cbs,omitempty"`
	IBS string `json:"ibs,omitempty"`
}

type TotalOut struct {
	VRBSNtot          *string `json:"vRBSNtot,omitempty"`
	VBC               *string `json:"vBC,omitempty"`
	VIBSSNtot         *string `json:"vIBSSNtot,omitempty"`
	VIBSSNtotPendSusp *string `json:"vIBSSNtotPendSusp,omitempty"`
	VCBSSNtot         *string `json:"vCBSSNtot,omitempty"`
	VCBSSNtotPendSusp *string `json:"vCBSSNtotPendSusp,omitempty"`
	TotalIs           *string `json:"totalIs,omitempty"`
	TotalTributos     *string `json:"totalTributos,omitempty"`
}

func resultadoJSON(status int, corpo any) (regime.Resultado, error) {
	return regime.ResultadoJSON(status, corpo)
}
