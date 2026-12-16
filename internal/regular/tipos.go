package regular

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

// TextoDecimal aceita número JSON ou string decimal, como o Jackson aceita
// BigDecimal nos serviços Java.
type TextoDecimal string

func (t *TextoDecimal) UnmarshalJSON(dados []byte) error {
	bruto := bytes.TrimSpace(dados)
	if len(bruto) == 0 || bytes.Equal(bruto, []byte("null")) {
		*t = ""
		return nil
	}
	if bruto[0] == '"' {
		var texto string
		if err := json.Unmarshal(bruto, &texto); err != nil {
			return err
		}
		*t = TextoDecimal(strings.TrimSpace(texto))
		return nil
	}
	*t = TextoDecimal(string(bruto))
	return nil
}

func (t *TextoDecimal) Decimal() (tributo.Decimal, error) {
	if t == nil || strings.TrimSpace(string(*t)) == "" {
		return tributo.Decimal{}, fmt.Errorf("valor decimal ausente")
	}
	return decTexto(string(*t))
}

// OperacaoEntrada é o contrato de entrada dos endpoints de cálculo regular.
type OperacaoEntrada struct {
	ID              string                    `json:"id"`
	Versao          string                    `json:"versao"`
	DhFatoGerador   string                    `json:"dhFatoGerador"`
	DataHoraEmissao string                    `json:"dataHoraEmissao"`
	Municipio       *int64                    `json:"municipio"`
	UF              string                    `json:"uf"`
	TpDoc           *int                      `json:"tpDoc"`
	GCompraGov      *CompraGovernamentalInput `json:"gCompraGov"`
	Itens           []ItemEntrada             `json:"itens"`

	idPresente     bool
	versaoPresente bool
}

func (o *OperacaoEntrada) UnmarshalJSON(dados []byte) error {
	type alias OperacaoEntrada
	var aux alias
	if err := json.Unmarshal(dados, &aux); err != nil {
		return err
	}
	*o = OperacaoEntrada(aux)
	var campos map[string]json.RawMessage
	if err := json.Unmarshal(dados, &campos); err != nil {
		return err
	}
	o.idPresente = valorJSONPresente(campos["id"])
	o.versaoPresente = valorJSONPresente(campos["versao"])
	return nil
}

func valorJSONPresente(bruto json.RawMessage) bool {
	if len(bruto) == 0 {
		return false
	}
	return !bytes.Equal(bytes.TrimSpace(bruto), []byte("null"))
}

type CompraGovernamentalInput struct {
	TpEnteGov *int `json:"tpEnteGov"`
	TpOperGov *int `json:"tpOperGov"`
}

type ItemEntrada struct {
	Numero            *int                         `json:"numero"`
	NCM               string                       `json:"ncm"`
	NBS               string                       `json:"nbs"`
	CST               string                       `json:"cst"`
	CClassTrib        string                       `json:"cClassTrib"`
	BaseCalculo       *TextoDecimal                `json:"baseCalculo"`
	Quantidade        *TextoDecimal                `json:"quantidade"`
	Unidade           string                       `json:"unidade"`
	ImpostoSeletivo   *ImpostoSeletivoEntrada      `json:"impostoSeletivo"`
	TributacaoRegular *TributacaoRegularInput      `json:"tributacaoRegular"`
	AliquotasNominais *AliquotasNominaisInput      `json:"aliquotasNominais"`
	GComponentesBC    *ComponentesBaseCalculoInput `json:"gComponentesBC,omitempty"`
}

type TributacaoRegularInput struct {
	CST        string `json:"cst"`
	CClassTrib string `json:"cClassTrib"`
}

type ImpostoSeletivoEntrada struct {
	CST              string        `json:"cst"`
	CClassTrib       string        `json:"cClassTrib"`
	BaseCalculo      *TextoDecimal `json:"baseCalculo"`
	Quantidade       *TextoDecimal `json:"quantidade"`
	Unidade          string        `json:"unidade"`
	ImpostoInformado *TextoDecimal `json:"impostoInformado"`
}

type AliquotasNominaisInput struct {
	CBS             *TextoDecimal                     `json:"cbs"`
	IBSEstadual     *TextoDecimal                     `json:"ibsEstadual"`
	IBSMunicipal    *TextoDecimal                     `json:"ibsMunicipal"`
	ImpostoSeletivo *AliquotasNominaisImpostoSeletivo `json:"impostoSeletivo"`
}

type AliquotasNominaisImpostoSeletivo struct {
	AdValorem *TextoDecimal `json:"adValorem"`
	AdRem     *TextoDecimal `json:"adRem"`
}

// ─── Saída ──────────────────────────────────────────────────────────────────

type ROCSaida struct {
	Oper    *OperacaoConsumoSaida `json:"oper,omitempty"`
	Objetos []ObjetoRegularSaida  `json:"objetos,omitempty"`
	Total   *ValoresTotaisSaida   `json:"total,omitempty"`
}

type ObservabilidadeROCSaida struct {
	Oper    *OperacaoConsumoSaida   `json:"oper,omitempty"`
	Objetos []ObjetoObservabilidade `json:"objetos,omitempty"`
	Total   *ValoresTotaisSaida     `json:"total,omitempty"`
}

type OperacaoConsumoSaida struct {
	GCompraGov *CompraGovernamentalSaida `json:"gCompraGov,omitempty"`
}

type CompraGovernamentalSaida struct {
	TpEnteGov *int    `json:"tpEnteGov,omitempty"`
	PRedutor  *string `json:"pRedutor,omitempty"`
	TpOperGov *int    `json:"tpOperGov,omitempty"`
}

type ObjetoRegularSaida struct {
	NObj            int          `json:"nObj"`
	TribCalc        *TributosOut `json:"tribCalc,omitempty"`
	CalculoSimulado bool         `json:"calculoSimulado"`
}

type ObjetoObservabilidade struct {
	NObj       int                `json:"nObj"`
	EstadoItem string             `json:"estadoItem"`
	TribCalc   *TributosOut       `json:"tribCalc,omitempty"`
	Erros      []ErroDetalheSaida `json:"erros,omitempty"`
}

type ErroDetalheSaida struct {
	Type    string `json:"type"`
	Title   string `json:"title"`
	Code    string `json:"code"`
	Pointer string `json:"pointer"`
	Detail  string `json:"detail"`
}

type TributosOut struct {
	IS     *ImpostoSeletivoSaida `json:"IS,omitempty"`
	IBSCBS *IBSCBSSaida          `json:"IBSCBS,omitempty"`
}

type ImpostoSeletivoSaida struct {
	CSTIS          string  `json:"CSTIS,omitempty"`
	CClassTribIS   string  `json:"cClassTribIS,omitempty"`
	VBCIS          *string `json:"vBCIS,omitempty"`
	PIS            *string `json:"pIS,omitempty"`
	PISEspec       *string `json:"pISEspec,omitempty"`
	AdRemIS        *string `json:"adRemIS,omitempty"`
	UTrib          *string `json:"uTrib,omitempty"`
	QTrib          *string `json:"qTrib,omitempty"`
	VIS            *string `json:"vIS,omitempty"`
	MemoriaCalculo *string `json:"memoriaCalculo,omitempty"`
}

type IBSCBSSaida struct {
	CST            string                         `json:"CST,omitempty"`
	CClassTrib     string                         `json:"cClassTrib,omitempty"`
	IndDoacao      *int                           `json:"indDoacao,omitempty"`
	GIBSCBS        *GrupoIBSCBSSaida              `json:"gIBSCBS,omitempty"`
	GIBSCBSMono    *MonofasiaSaida                `json:"gIBSCBSMono,omitempty"`
	GCredPresOper  *CreditoPresumidoOperacaoSaida `json:"gCredPresOper,omitempty"`
	MemoriaCalculo *MemoriaCalculoSaida           `json:"memoriaCalculo,omitempty"`
}

type GrupoIBSCBSSaida struct {
	VBC            *string                             `json:"vBC,omitempty"`
	GIBSUF         *IBSUFSaida                         `json:"gIBSUF,omitempty"`
	GIBSMun        *IBSMunSaida                        `json:"gIBSMun,omitempty"`
	VIBS           *string                             `json:"vIBS,omitempty"`
	GCBS           *CBSSaida                           `json:"gCBS,omitempty"`
	GTribRegular   *TributacaoRegularSaida             `json:"gTribRegular,omitempty"`
	GTribCompraGov *TributacaoCompraGovernamentalSaida `json:"gTribCompraGov,omitempty"`
}

type IBSUFSaida struct {
	PIBSUF   string                  `json:"pIBSUF"`
	GDif     *DiferimentoSaida       `json:"gDif,omitempty"`
	GDevTrib *DevolucaoTributosSaida `json:"gDevTrib,omitempty"`
	GRed     *ReducaoAliquotaSaida   `json:"gRed,omitempty"`
	VIBSUF   string                  `json:"vIBSUF"`
}

type IBSMunSaida struct {
	PIBSMun  string                  `json:"pIBSMun"`
	GDif     *DiferimentoSaida       `json:"gDif,omitempty"`
	GDevTrib *DevolucaoTributosSaida `json:"gDevTrib,omitempty"`
	GRed     *ReducaoAliquotaSaida   `json:"gRed,omitempty"`
	VIBSMun  string                  `json:"vIBSMun"`
}

type CBSSaida struct {
	PCBS     string                  `json:"pCBS"`
	GDif     *DiferimentoSaida       `json:"gDif,omitempty"`
	GDevTrib *DevolucaoTributosSaida `json:"gDevTrib,omitempty"`
	GRed     *ReducaoAliquotaSaida   `json:"gRed,omitempty"`
	VCBS     string                  `json:"vCBS"`
}

type DevolucaoTributosSaida struct {
	VDevTrib string `json:"vDevTrib"`
}

type ReducaoAliquotaSaida struct {
	PRedAliq  *string `json:"pRedAliq,omitempty"`
	PAliqEfet *string `json:"pAliqEfet,omitempty"`
}

type DiferimentoSaida struct {
	PDif string  `json:"pDif"`
	VDif *string `json:"vDif,omitempty"`
}

type TributacaoRegularSaida struct {
	CSTReg             string `json:"CSTReg"`
	CClassTribReg      string `json:"cClassTribReg"`
	PAliqEfetRegIBSUF  string `json:"pAliqEfetRegIBSUF"`
	VTribRegIBSUF      string `json:"vTribRegIBSUF"`
	PAliqEfetRegIBSMun string `json:"pAliqEfetRegIBSMun"`
	VTribRegIBSMun     string `json:"vTribRegIBSMun"`
	PAliqEfetRegCBS    string `json:"pAliqEfetRegCBS"`
	VTribRegCBS        string `json:"vTribRegCBS"`
}

type TributacaoCompraGovernamentalSaida struct {
	PAliqIBSUF  string `json:"pAliqIBSUF"`
	VTribIBSUF  string `json:"vTribIBSUF"`
	PAliqIBSMun string `json:"pAliqIBSMun"`
	VTribIBSMun string `json:"vTribIBSMun"`
	PAliqCBS    string `json:"pAliqCBS"`
	VTribCBS    string `json:"vTribCBS"`
}

type MonofasiaSaida struct {
	VTotIBSMonoItem *string `json:"vTotIBSMonoItem,omitempty"`
	VTotCBSMonoItem *string `json:"vTotCBSMonoItem,omitempty"`
}

type MemoriaCalculoSaida struct {
	CBS    *string `json:"cbs,omitempty"`
	IBSUF  *string `json:"ibsUF,omitempty"`
	IBSMun *string `json:"ibsMun,omitempty"`
}

type ValoresTotaisSaida struct {
	TribCalc *TributosTotaisSaida `json:"tribCalc,omitempty"`
}

type TributosTotaisSaida struct {
	ISTot     *ImpostoSeletivoTotalSaida `json:"ISTot,omitempty"`
	IBSCBSTot *IBSCBSTotalSaida          `json:"IBSCBSTot,omitempty"`
}

type ImpostoSeletivoTotalSaida struct {
	VIS string `json:"vIS"`
}

type IBSCBSTotalSaida struct {
	VBCIBSCBS *string              `json:"vBCIBSCBS,omitempty"`
	GIBS      *IBSTotalSaida       `json:"gIBS,omitempty"`
	GCBS      *CBSTotalSaida       `json:"gCBS,omitempty"`
	GMono     *MonofasiaTotalSaida `json:"gMono,omitempty"`
}

type IBSTotalSaida struct {
	GIBSUF           *IBSUFTotalSaida  `json:"gIBSUF,omitempty"`
	GIBSMun          *IBSMunTotalSaida `json:"gIBSMun,omitempty"`
	VIBS             string            `json:"vIBS"`
	VCredPres        string            `json:"vCredPres"`
	VCredPresCondSus string            `json:"vCredPresCondSus"`
}

type IBSUFTotalSaida struct {
	VDif     string `json:"vDif"`
	VDevTrib string `json:"vDevTrib"`
	VIBSUF   string `json:"vIBSUF"`
}

type IBSMunTotalSaida struct {
	VDif     string `json:"vDif"`
	VDevTrib string `json:"vDevTrib"`
	VIBSMun  string `json:"vIBSMun"`
}

type CBSTotalSaida struct {
	VDif             string `json:"vDif"`
	VDevTrib         string `json:"vDevTrib"`
	VCBS             string `json:"vCBS"`
	VCredPres        string `json:"vCredPres"`
	VCredPresCondSus string `json:"vCredPresCondSus"`
}

type MonofasiaTotalSaida struct {
	VIBSMono      string `json:"vIBSMono"`
	VCBSMono      string `json:"vCBSMono"`
	VIBSMonoReten string `json:"vIBSMonoReten"`
	VCBSMonoReten string `json:"vCBSMonoReten"`
	VIBSMonoRet   string `json:"vIBSMonoRet"`
	VCBSMonoRet   string `json:"vCBSMonoRet"`
}
