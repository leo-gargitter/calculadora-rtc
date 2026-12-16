package regular

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
)

type tipoDocumentoXML struct {
	Mnemonico         string `json:"mnemonico"`
	Nome              string `json:"nome"`
	VersaoNotaTecnica string `json:"versaoNotaTecnica"`
	Geracao           bool   `json:"-"`
	Validacao         bool   `json:"-"`
}

var tiposDocumentoXML = []tipoDocumentoXML{
	{Mnemonico: "nfe", Nome: "NFe", VersaoNotaTecnica: "v1.36", Geracao: true, Validacao: true},
	{Mnemonico: "nfce", Nome: "NFCe", VersaoNotaTecnica: "v1.36", Geracao: true, Validacao: true},
	{Mnemonico: "nfse", Nome: "NFSe", VersaoNotaTecnica: "v1.01.03 - NT004", Geracao: false, Validacao: true},
	{Mnemonico: "cte", Nome: "CTe", VersaoNotaTecnica: "v1.14a", Geracao: true, Validacao: true},
	{Mnemonico: "cte-simplificado", Nome: "CTe Simplificado", VersaoNotaTecnica: "v1.14a", Geracao: true, Validacao: true},
	{Mnemonico: "bpe", Nome: "BPe", VersaoNotaTecnica: "v1.14a", Geracao: true, Validacao: true},
	{Mnemonico: "bpe-tm", Nome: "BPeTM", VersaoNotaTecnica: "v1.14a", Geracao: true, Validacao: true},
	{Mnemonico: "nf3e", Nome: "NF3E", VersaoNotaTecnica: "v1.14a", Geracao: true, Validacao: true},
}

func buscarTipoDocumentoXML(mnemonico string) (tipoDocumentoXML, bool) {
	for _, t := range tiposDocumentoXML {
		if strings.EqualFold(t.Mnemonico, strings.TrimSpace(mnemonico)) {
			return t, true
		}
	}
	return tipoDocumentoXML{}, false
}

func (s *Servico) processarXML(ctx context.Context, req regime.Requisicao) (regime.Resultado, error) {
	switch req.Operacao {
	case "listarDocumentosGeracao":
		out := make([]tipoDocumentoXML, 0)
		for _, t := range tiposDocumentoXML {
			if t.Geracao {
				out = append(out, t)
			}
		}
		return resultadoJSON(http.StatusOK, out)
	case "listarDocumentosValidacao":
		out := make([]tipoDocumentoXML, 0)
		for _, t := range tiposDocumentoXML {
			if t.Validacao {
				out = append(out, t)
			}
		}
		return resultadoJSON(http.StatusOK, out)
	case "gerarXml":
		return s.gerarXML(req)
	case "validarXml":
		return s.validarXML(req)
	default:
		return regime.Resultado{}, novoErro("REG-090", "", titulosErro["REG-090"])
	}
}

func (s *Servico) gerarXML(req regime.Requisicao) (regime.Resultado, error) {
	tipo, ok := buscarTipoDocumentoXML(req.Parametros["tipo"])
	if !ok {
		return regime.Resultado{}, erroCampoInvalido("Tipo de documento inválido")
	}
	if !tipo.Geracao {
		return regime.Resultado{}, erroCampoInvalido("Tipo de documento não suportado para geração: " + tipo.Mnemonico)
	}
	var roc ROCSaida
	if err := decodeJSON(req.Corpo, &roc); err != nil {
		return regime.Resultado{}, erroCampoInvalido("corpo da requisição inválido")
	}
	xmlTexto, err := gerarXMLDocumento(roc, tipo.Mnemonico)
	if err != nil {
		return regime.Resultado{}, err
	}
	return regime.Resultado{
		Status:       http.StatusOK,
		Corpo:        []byte(xmlTexto),
		TipoConteudo: "application/xml",
	}, nil
}

func (s *Servico) validarXML(req regime.Requisicao) (regime.Resultado, error) {
	tipo, ok := buscarTipoDocumentoXML(req.Parametros["tipo"])
	if !ok {
		return regime.Resultado{}, erroCampoInvalido("Tipo de documento inválido")
	}
	if !tipo.Validacao {
		return regime.Resultado{}, erroCampoInvalido("Tipo de documento não suportado para validação: " + tipo.Mnemonico)
	}
	subtipo := strings.ToLower(strings.TrimSpace(req.Parametros["subtipo"]))
	if subtipo != "grupo" && subtipo != "nota" {
		return regime.Resultado{}, erroCampoInvalido("Tipo de XML inválido")
	}
	if len(bytes.TrimSpace(req.Corpo)) == 0 {
		return regime.Resultado{}, erroCampoInvalido("XML vazio")
	}
	esperado := raizEsperadaXML(tipo.Mnemonico)
	if err := validarEstruturaXML(req.Corpo, esperado); err != nil {
		return regime.Resultado{}, erroCampoInvalido(err.Error())
	}
	return resultadoJSON(http.StatusOK, true)
}

func raizEsperadaXML(mnemonico string) string {
	switch mnemonico {
	case "nfe", "nfce":
		return "infNFe"
	case "cte", "cte-simplificado":
		return "infCte"
	case "bpe", "bpe-tm":
		return "infBPe"
	case "nf3e":
		return "infNF3e"
	case "nfse":
		return "infDPS"
	default:
		return ""
	}
}

func validarEstruturaXML(dados []byte, raizEsperada string) error {
	dec := xml.NewDecoder(bytes.NewReader(dados))
	dec.Strict = true
	profundidade := 0
	achouEsperada := false
	achouElemento := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("XML malformado: %v", err)
		}
		switch t := tok.(type) {
		case xml.Directive:
			return fmt.Errorf("XML contém diretiva não permitida")
		case xml.StartElement:
			achouElemento = true
			if profundidade == 0 {
				// raiz aceita: elemento esperado, wrapper de documento ou lote
				if !raizXMLPermitida(t.Name.Local, raizEsperada) {
					return fmt.Errorf("elemento raiz inesperado: %s", t.Name.Local)
				}
			}
			if t.Name.Local == raizEsperada {
				achouEsperada = true
			}
			profundidade++
		case xml.EndElement:
			profundidade--
		}
	}
	if !achouElemento {
		return fmt.Errorf("XML vazio")
	}
	if !achouEsperada {
		return fmt.Errorf("elemento %s não encontrado", raizEsperada)
	}
	return nil
}

func raizXMLPermitida(raiz, esperada string) bool {
	if raiz == esperada {
		return true
	}
	aceitas := map[string]map[string]bool{
		"infNFe":  {"NFe": true, "enviNFe": true, "nfeProc": true, "infNFe": true},
		"infCte":  {"CTe": true, "cteProc": true, "enviCTe": true, "infCte": true, "GTVe": true, "cteOS": true},
		"infBPe":  {"BPe": true, "bpeProc": true, "infBPe": true},
		"infNF3e": {"NF3e": true, "nf3eProc": true, "infNF3e": true},
		"infDPS":  {"DPS": true, "infDPS": true},
	}
	return aceitas[esperada][raiz]
}

// ─── Estruturas XML de geração ───────────────────────────────────────────────

type xmlCompraGov struct {
	TpEnteGov string `xml:"tpEnteGov,omitempty"`
	PRedutor  string `xml:"pRedutor,omitempty"`
	TpOperGov string `xml:"tpOperGov,omitempty"`
}

type xmlIS struct {
	CSTIS        string `xml:"CSTIS,omitempty"`
	CClassTribIS string `xml:"cClassTribIS,omitempty"`
	VBCIS        string `xml:"vBCIS,omitempty"`
	PIS          string `xml:"pIS,omitempty"`
	PISEspec     string `xml:"pISEspec,omitempty"`
	ADRemIS      string `xml:"adRemIS,omitempty"`
	UTrib        string `xml:"uTrib,omitempty"`
	QTrib        string `xml:"qTrib,omitempty"`
	VIS          string `xml:"vIS,omitempty"`
}

type xmlRed struct {
	PRedAliq  string `xml:"pRedAliq,omitempty"`
	PAliqEfet string `xml:"pAliqEfet,omitempty"`
}

type xmlDif struct {
	PDif string `xml:"pDif,omitempty"`
	VDif string `xml:"vDif,omitempty"`
}

type xmlDevTrib struct {
	VDevTrib string `xml:"vDevTrib,omitempty"`
}

type xmlIBSUF struct {
	PIBSUF   string      `xml:"pIBSUF,omitempty"`
	GDif     *xmlDif     `xml:"gDif,omitempty"`
	GDevTrib *xmlDevTrib `xml:"gDevTrib,omitempty"`
	GRed     *xmlRed     `xml:"gRed,omitempty"`
	VIBSUF   string      `xml:"vIBSUF,omitempty"`
}

type xmlIBSMun struct {
	PIBSMun  string      `xml:"pIBSMun,omitempty"`
	GDif     *xmlDif     `xml:"gDif,omitempty"`
	GDevTrib *xmlDevTrib `xml:"gDevTrib,omitempty"`
	GRed     *xmlRed     `xml:"gRed,omitempty"`
	VIBSMun  string      `xml:"vIBSMun,omitempty"`
}

type xmlCBS struct {
	PCBS     string      `xml:"pCBS,omitempty"`
	GDif     *xmlDif     `xml:"gDif,omitempty"`
	GDevTrib *xmlDevTrib `xml:"gDevTrib,omitempty"`
	GRed     *xmlRed     `xml:"gRed,omitempty"`
	VCBS     string      `xml:"vCBS,omitempty"`
}

type xmlTribRegular struct {
	CSTReg             string `xml:"CSTReg,omitempty"`
	CClassTribReg      string `xml:"cClassTribReg,omitempty"`
	PAliqEfetRegIBSUF  string `xml:"pAliqEfetRegIBSUF,omitempty"`
	VTribRegIBSUF      string `xml:"vTribRegIBSUF,omitempty"`
	PAliqEfetRegIBSMun string `xml:"pAliqEfetRegIBSMun,omitempty"`
	VTribRegIBSMun     string `xml:"vTribRegIBSMun,omitempty"`
	PAliqEfetRegCBS    string `xml:"pAliqEfetRegCBS,omitempty"`
	VTribRegCBS        string `xml:"vTribRegCBS,omitempty"`
}

type xmlTribCompraGov struct {
	PAliqIBSUF  string `xml:"pAliqIBSUF,omitempty"`
	VTribIBSUF  string `xml:"vTribIBSUF,omitempty"`
	PAliqIBSMun string `xml:"pAliqIBSMun,omitempty"`
	VTribIBSMun string `xml:"vTribIBSMun,omitempty"`
	PAliqCBS    string `xml:"pAliqCBS,omitempty"`
	VTribCBS    string `xml:"vTribCBS,omitempty"`
}

type xmlCIBS struct {
	VBC            string            `xml:"vBC,omitempty"`
	GIBSUF         *xmlIBSUF         `xml:"gIBSUF,omitempty"`
	GIBSMun        *xmlIBSMun        `xml:"gIBSMun,omitempty"`
	VIBS           string            `xml:"vIBS,omitempty"`
	GCBS           *xmlCBS           `xml:"gCBS,omitempty"`
	GTribRegular   *xmlTribRegular   `xml:"gTribRegular,omitempty"`
	GTribCompraGov *xmlTribCompraGov `xml:"gTribCompraGov,omitempty"`
}

type xmlMono struct {
	VTotIBSMonoItem string `xml:"vTotIBSMonoItem,omitempty"`
	VTotCBSMonoItem string `xml:"vTotCBSMonoItem,omitempty"`
}

type xmlIBSCBS struct {
	CST         string   `xml:"CST,omitempty"`
	CClassTrib  string   `xml:"cClassTrib,omitempty"`
	IndDoacao   string   `xml:"indDoacao,omitempty"`
	GIBSCBS     *xmlCIBS `xml:"gIBSCBS,omitempty"`
	GIBSCBSMono *xmlMono `xml:"gIBSCBSMono,omitempty"`
}

type xmlImposto struct {
	IS     *xmlIS     `xml:"IS,omitempty"`
	IBSCBS *xmlIBSCBS `xml:"IBSCBS,omitempty"`
}

type xmlDetNFe struct {
	NItem   string     `xml:"nItem,attr"`
	Imposto xmlImposto `xml:"imposto"`
}

type xmlISTot struct {
	VIS string `xml:"vIS,omitempty"`
}

type xmlIBSUFTot struct {
	VDif     string `xml:"vDif,omitempty"`
	VDevTrib string `xml:"vDevTrib,omitempty"`
	VIBSUF   string `xml:"vIBSUF,omitempty"`
}

type xmlIBSMunTot struct {
	VDif     string `xml:"vDif,omitempty"`
	VDevTrib string `xml:"vDevTrib,omitempty"`
	VIBSMun  string `xml:"vIBSMun,omitempty"`
}

type xmlIBSTot struct {
	GIBSUF           *xmlIBSUFTot  `xml:"gIBSUF,omitempty"`
	GIBSMun          *xmlIBSMunTot `xml:"gIBSMun,omitempty"`
	VIBS             string        `xml:"vIBS,omitempty"`
	VCredPres        string        `xml:"vCredPres,omitempty"`
	VCredPresCondSus string        `xml:"vCredPresCondSus,omitempty"`
}

type xmlCBSTot struct {
	VDif             string `xml:"vDif,omitempty"`
	VDevTrib         string `xml:"vDevTrib,omitempty"`
	VCBS             string `xml:"vCBS,omitempty"`
	VCredPres        string `xml:"vCredPres,omitempty"`
	VCredPresCondSus string `xml:"vCredPresCondSus,omitempty"`
}

type xmlMonoTot struct {
	VIBSMono      string `xml:"vIBSMono,omitempty"`
	VCBSMono      string `xml:"vCBSMono,omitempty"`
	VIBSMonoReten string `xml:"vIBSMonoReten,omitempty"`
	VCBSMonoReten string `xml:"vCBSMonoReten,omitempty"`
	VIBSMonoRet   string `xml:"vIBSMonoRet,omitempty"`
	VCBSMonoRet   string `xml:"vCBSMonoRet,omitempty"`
}

type xmlIBSCBSTot struct {
	VBCIBSCBS string      `xml:"vBCIBSCBS,omitempty"`
	GIBS      *xmlIBSTot  `xml:"gIBS,omitempty"`
	GCBS      *xmlCBSTot  `xml:"gCBS,omitempty"`
	GMono     *xmlMonoTot `xml:"gMono,omitempty"`
}

type xmlIde struct {
	GCompraGov *xmlCompraGov `xml:"gCompraGov,omitempty"`
}

type xmlNFe struct {
	XMLName xml.Name    `xml:"infNFe"`
	XMLNS   string      `xml:"xmlns,attr,omitempty"`
	Ide     *xmlIde     `xml:"ide,omitempty"`
	Det     []xmlDetNFe `xml:"det"`
	Total   *xmlTotal   `xml:"total,omitempty"`
}

type xmlTotal struct {
	ISTot     *xmlISTot     `xml:"ISTot,omitempty"`
	IBSCBSTot *xmlIBSCBSTot `xml:"IBSCBSTot,omitempty"`
}

type xmlCTE struct {
	XMLName xml.Name `xml:"infCte"`
	XMLNS   string   `xml:"xmlns,attr,omitempty"`
	Ide     *xmlIde  `xml:"ide,omitempty"`
	Imp     *xmlImp  `xml:"imp,omitempty"`
}

type xmlImp struct {
	IBSCBS *xmlIBSCBS `xml:"IBSCBS,omitempty"`
}

type xmlBPE struct {
	XMLName  xml.Name     `xml:"infBPe"`
	XMLNS    string       `xml:"xmlns,attr,omitempty"`
	Ide      *xmlIde      `xml:"ide,omitempty"`
	Imp      *xmlImp      `xml:"imp,omitempty"`
	DetBPeTM *xmlDetBPeTM `xml:"detBPeTM,omitempty"`
	Total    *xmlBPeTotal `xml:"total,omitempty"`
}

type xmlBPeTotal struct {
	IBSCBSTot *xmlIBSCBSTotSimples `xml:"IBSCBSTot,omitempty"`
}

type xmlIBSCBSTotSimples struct {
	VBCIBSCBS string            `xml:"vBCIBSCBS,omitempty"`
	GIBS      *xmlIBSTotSimples `xml:"gIBS,omitempty"`
	GCBS      *xmlCBSTotSimples `xml:"gCBS,omitempty"`
}

type xmlIBSTotSimples struct {
	GIBSUF  *xmlIBSUFTot  `xml:"gIBSUF,omitempty"`
	GIBSMun *xmlIBSMunTot `xml:"gIBSMun,omitempty"`
	VIBS    string        `xml:"vIBS,omitempty"`
}

type xmlCBSTotSimples struct {
	VDif     string `xml:"vDif,omitempty"`
	VDevTrib string `xml:"vDevTrib,omitempty"`
	VCBS     string `xml:"vCBS,omitempty"`
}

func totalXMLSimples(v *ValoresTotaisSaida) *xmlIBSCBSTotSimples {
	if v == nil || v.TribCalc == nil || v.TribCalc.IBSCBSTot == nil {
		return nil
	}
	it := v.TribCalc.IBSCBSTot
	x := &xmlIBSCBSTotSimples{VBCIBSCBS: textoPtrXML(it.VBCIBSCBS)}
	if it.GIBS != nil {
		g := it.GIBS
		x.GIBS = &xmlIBSTotSimples{VIBS: g.VIBS}
		if g.GIBSUF != nil {
			x.GIBS.GIBSUF = &xmlIBSUFTot{VDif: g.GIBSUF.VDif, VDevTrib: g.GIBSUF.VDevTrib, VIBSUF: g.GIBSUF.VIBSUF}
		}
		if g.GIBSMun != nil {
			x.GIBS.GIBSMun = &xmlIBSMunTot{VDif: g.GIBSMun.VDif, VDevTrib: g.GIBSMun.VDevTrib, VIBSMun: g.GIBSMun.VIBSMun}
		}
	}
	if it.GCBS != nil {
		x.GCBS = &xmlCBSTotSimples{VDif: it.GCBS.VDif, VDevTrib: it.GCBS.VDevTrib, VCBS: it.GCBS.VCBS}
	}
	return x
}

type xmlDetBPeTM struct {
	Det []xmlDetBPeTMItem `xml:"det"`
}

type xmlDetBPeTMItem struct {
	NViagem string  `xml:"nViagem,attr"`
	Imp     *xmlImp `xml:"imp,omitempty"`
}

type xmlNF3E struct {
	XMLName xml.Name     `xml:"infNF3e"`
	XMLNS   string       `xml:"xmlns,attr,omitempty"`
	Ide     *xmlIde      `xml:"ide,omitempty"`
	NFdet   *xmlNF3EDet  `xml:"NFdet,omitempty"`
	Total   *xmlBPeTotal `xml:"total,omitempty"`
}

type xmlNF3EDet struct {
	Det []xmlNF3EDetItem `xml:"det"`
}

type xmlNF3EDetItem struct {
	NItem   string            `xml:"nItem,attr"`
	DetItem xmlNF3EDetItemDet `xml:"detItem"`
}

type xmlNF3EDetItemDet struct {
	Imposto xmlImposto `xml:"imposto"`
}

func textoPtrXML(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func textoIntXML(v *int) string {
	if v == nil {
		return ""
	}
	return strconv.Itoa(*v)
}

func compraGovXML(c *CompraGovernamentalSaida) *xmlCompraGov {
	if c == nil {
		return nil
	}
	return &xmlCompraGov{
		TpEnteGov: textoIntXML(c.TpEnteGov),
		PRedutor:  textoPtrXML(c.PRedutor),
		TpOperGov: textoIntXML(c.TpOperGov),
	}
}

func redXML(r *ReducaoAliquotaSaida) *xmlRed {
	if r == nil {
		return nil
	}
	return &xmlRed{PRedAliq: textoPtrXML(r.PRedAliq), PAliqEfet: textoPtrXML(r.PAliqEfet)}
}

func difXML(d *DiferimentoSaida) *xmlDif {
	if d == nil {
		return nil
	}
	return &xmlDif{PDif: d.PDif, VDif: textoPtrXML(d.VDif)}
}

func devTribXML(d *DevolucaoTributosSaida) *xmlDevTrib {
	if d == nil {
		return nil
	}
	return &xmlDevTrib{VDevTrib: d.VDevTrib}
}

func iBSXML(s *IBSCBSSaida) *xmlIBSCBS {
	if s == nil {
		return nil
	}
	out := &xmlIBSCBS{
		CST:        s.CST,
		CClassTrib: s.CClassTrib,
		IndDoacao:  textoIntXML(s.IndDoacao),
	}
	if s.GIBSCBS != nil {
		g := s.GIBSCBS
		ci := &xmlCIBS{
			VBC:  textoPtrXML(g.VBC),
			VIBS: textoPtrXML(g.VIBS),
		}
		if g.GIBSUF != nil {
			ci.GIBSUF = &xmlIBSUF{
				PIBSUF: g.GIBSUF.PIBSUF, VIBSUF: g.GIBSUF.VIBSUF,
				GDif: difXML(g.GIBSUF.GDif), GDevTrib: devTribXML(g.GIBSUF.GDevTrib), GRed: redXML(g.GIBSUF.GRed),
			}
		}
		if g.GIBSMun != nil {
			ci.GIBSMun = &xmlIBSMun{
				PIBSMun: g.GIBSMun.PIBSMun, VIBSMun: g.GIBSMun.VIBSMun,
				GDif: difXML(g.GIBSMun.GDif), GDevTrib: devTribXML(g.GIBSMun.GDevTrib), GRed: redXML(g.GIBSMun.GRed),
			}
		}
		if g.GCBS != nil {
			ci.GCBS = &xmlCBS{
				PCBS: g.GCBS.PCBS, VCBS: g.GCBS.VCBS,
				GDif: difXML(g.GCBS.GDif), GDevTrib: devTribXML(g.GCBS.GDevTrib), GRed: redXML(g.GCBS.GRed),
			}
		}
		if g.GTribRegular != nil {
			r := g.GTribRegular
			ci.GTribRegular = &xmlTribRegular{
				CSTReg: r.CSTReg, CClassTribReg: r.CClassTribReg,
				PAliqEfetRegIBSUF: r.PAliqEfetRegIBSUF, VTribRegIBSUF: r.VTribRegIBSUF,
				PAliqEfetRegIBSMun: r.PAliqEfetRegIBSMun, VTribRegIBSMun: r.VTribRegIBSMun,
				PAliqEfetRegCBS: r.PAliqEfetRegCBS, VTribRegCBS: r.VTribRegCBS,
			}
		}
		if g.GTribCompraGov != nil {
			c := g.GTribCompraGov
			ci.GTribCompraGov = &xmlTribCompraGov{
				PAliqIBSUF: c.PAliqIBSUF, VTribIBSUF: c.VTribIBSUF,
				PAliqIBSMun: c.PAliqIBSMun, VTribIBSMun: c.VTribIBSMun,
				PAliqCBS: c.PAliqCBS, VTribCBS: c.VTribCBS,
			}
		}
		out.GIBSCBS = ci
	}
	if s.GIBSCBSMono != nil {
		out.GIBSCBSMono = &xmlMono{
			VTotIBSMonoItem: textoPtrXML(s.GIBSCBSMono.VTotIBSMonoItem),
			VTotCBSMonoItem: textoPtrXML(s.GIBSCBSMono.VTotCBSMonoItem),
		}
	}
	return out
}

func impostoXML(t *TributosOut) xmlImposto {
	if t == nil {
		return xmlImposto{}
	}
	out := xmlImposto{IBSCBS: iBSXML(t.IBSCBS)}
	if t.IS != nil {
		i := t.IS
		out.IS = &xmlIS{
			CSTIS: i.CSTIS, CClassTribIS: i.CClassTribIS,
			VBCIS: textoPtrXML(i.VBCIS), PIS: textoPtrXML(i.PIS), PISEspec: textoPtrXML(i.PISEspec),
			ADRemIS: textoPtrXML(i.AdRemIS), UTrib: textoPtrXML(i.UTrib), QTrib: textoPtrXML(i.QTrib),
			VIS: textoPtrXML(i.VIS),
		}
	}
	return out
}

func totalXML(v *ValoresTotaisSaida) *xmlTotal {
	if v == nil || v.TribCalc == nil {
		return nil
	}
	t := v.TribCalc
	out := &xmlTotal{}
	if t.ISTot != nil {
		out.ISTot = &xmlISTot{VIS: t.ISTot.VIS}
	}
	if t.IBSCBSTot != nil {
		it := t.IBSCBSTot
		x := &xmlIBSCBSTot{VBCIBSCBS: textoPtrXML(it.VBCIBSCBS)}
		if it.GIBS != nil {
			g := it.GIBS
			x.GIBS = &xmlIBSTot{VIBS: g.VIBS, VCredPres: g.VCredPres, VCredPresCondSus: g.VCredPresCondSus}
			if g.GIBSUF != nil {
				x.GIBS.GIBSUF = &xmlIBSUFTot{VDif: g.GIBSUF.VDif, VDevTrib: g.GIBSUF.VDevTrib, VIBSUF: g.GIBSUF.VIBSUF}
			}
			if g.GIBSMun != nil {
				x.GIBS.GIBSMun = &xmlIBSMunTot{VDif: g.GIBSMun.VDif, VDevTrib: g.GIBSMun.VDevTrib, VIBSMun: g.GIBSMun.VIBSMun}
			}
		}
		if it.GCBS != nil {
			x.GCBS = &xmlCBSTot{VDif: it.GCBS.VDif, VDevTrib: it.GCBS.VDevTrib, VCBS: it.GCBS.VCBS,
				VCredPres: it.GCBS.VCredPres, VCredPresCondSus: it.GCBS.VCredPresCondSus}
		}
		if it.GMono != nil {
			m := it.GMono
			x.GMono = &xmlMonoTot{VIBSMono: m.VIBSMono, VCBSMono: m.VCBSMono,
				VIBSMonoReten: m.VIBSMonoReten, VCBSMonoReten: m.VCBSMonoReten,
				VIBSMonoRet: m.VIBSMonoRet, VCBSMonoRet: m.VCBSMonoRet}
		}
		out.IBSCBSTot = x
	}
	return out
}

func gerarXMLDocumento(roc ROCSaida, mnemonico string) (string, error) {
	if len(roc.Objetos) == 0 {
		return "", erroCampoInvalido("ROC deve conter ao menos um objeto")
	}
	var ide *xmlIde
	if roc.Oper != nil && roc.Oper.GCompraGov != nil {
		ide = &xmlIde{GCompraGov: compraGovXML(roc.Oper.GCompraGov)}
	}
	nfeIde := ide
	if mnemonico == "nfce" {
		nfeIde = nil
	}

	var corpo any
	switch mnemonico {
	case "nfe", "nfce":
		if roc.Total == nil || roc.Total.TribCalc == nil {
			return "", erroCampoInvalido("Total do ROC não informado")
		}
		dets := make([]xmlDetNFe, 0, len(roc.Objetos))
		for _, o := range roc.Objetos {
			dets = append(dets, xmlDetNFe{NItem: strconv.Itoa(o.NObj), Imposto: impostoXML(o.TribCalc)})
		}
		corpo = xmlNFe{XMLNS: "http://www.portalfiscal.inf.br/nfe", Ide: nfeIde, Det: dets, Total: totalXML(roc.Total)}
	case "cte", "cte-simplificado":
		if len(roc.Objetos) != 1 {
			return "", erroCampoInvalido("ROC deve conter um item")
		}
		var ibs *xmlIBSCBS
		if roc.Objetos[0].TribCalc != nil {
			ibs = iBSXML(roc.Objetos[0].TribCalc.IBSCBS)
		}
		corpo = xmlCTE{XMLNS: "http://www.portalfiscal.inf.br/cte", Ide: ide, Imp: &xmlImp{IBSCBS: ibs}}
	case "bpe":
		if len(roc.Objetos) != 1 {
			return "", erroCampoInvalido("ROC deve conter um item")
		}
		var ibs *xmlIBSCBS
		if roc.Objetos[0].TribCalc != nil {
			ibs = iBSXML(roc.Objetos[0].TribCalc.IBSCBS)
		}
		corpo = xmlBPE{XMLNS: "http://www.portalfiscal.inf.br/bpe", Ide: ide, Imp: &xmlImp{IBSCBS: ibs}}
	case "bpe-tm":
		if len(roc.Objetos) != 1 {
			return "", erroCampoInvalido("ROC deve conter um item")
		}
		if roc.Total == nil || roc.Total.TribCalc == nil {
			return "", erroCampoInvalido("Total do ROC não informado")
		}
		var ibs *xmlIBSCBS
		nViagem := "1"
		if roc.Objetos[0].TribCalc != nil {
			ibs = iBSXML(roc.Objetos[0].TribCalc.IBSCBS)
		}
		nViagem = strconv.Itoa(roc.Objetos[0].NObj)
		total := &xmlBPeTotal{IBSCBSTot: totalXMLSimples(roc.Total)}
		corpo = xmlBPE{
			XMLNS: "http://www.portalfiscal.inf.br/bpe", Ide: ide,
			DetBPeTM: &xmlDetBPeTM{Det: []xmlDetBPeTMItem{{NViagem: nViagem, Imp: &xmlImp{IBSCBS: ibs}}}},
			Total:    total,
		}
	case "nf3e":
		if roc.Total == nil || roc.Total.TribCalc == nil {
			return "", erroCampoInvalido("Total do ROC não informado")
		}
		dets := make([]xmlNF3EDetItem, 0, len(roc.Objetos))
		for _, o := range roc.Objetos {
			var ibs *xmlIBSCBS
			if o.TribCalc != nil {
				ibs = iBSXML(o.TribCalc.IBSCBS)
			}
			dets = append(dets, xmlNF3EDetItem{
				NItem:   strconv.Itoa(o.NObj),
				DetItem: xmlNF3EDetItemDet{Imposto: xmlImposto{IBSCBS: ibs}},
			})
		}
		total := &xmlBPeTotal{IBSCBSTot: totalXMLSimples(roc.Total)}
		corpo = xmlNF3E{XMLNS: "http://www.portalfiscal.inf.br/nf3e", Ide: ide,
			NFdet: &xmlNF3EDet{Det: dets}, Total: total}
	default:
		return "", erroCampoInvalido("Tipo de documento não suportado: " + mnemonico)
	}
	dados, err := xml.MarshalIndent(corpo, "", "    ")
	if err != nil {
		return "", erroInterno("falha ao gerar XML")
	}
	return "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?>\n" + string(dados) + "\n", nil
}
