package regular

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

// NumeroJSON publica um decimal como número JSON, sem aspas e sem expoente.
type NumeroJSON string

func (n NumeroJSON) MarshalJSON() ([]byte, error) {
	if strings.TrimSpace(string(n)) == "" {
		return []byte("null"), nil
	}
	return []byte(n), nil
}

// UnmarshalJSON aceita número JSON ou texto decimal.
func (n *NumeroJSON) UnmarshalJSON(dados []byte) error {
	bruto := strings.TrimSpace(string(dados))
	if bruto == "null" || bruto == "" {
		*n = ""
		return nil
	}
	if strings.HasPrefix(bruto, "\"") {
		var texto string
		if err := json.Unmarshal(dados, &texto); err != nil {
			return err
		}
		*n = NumeroJSON(strings.TrimSpace(texto))
		return nil
	}
	*n = NumeroJSON(bruto)
	return nil
}

// InteiroFlex aceita inteiro JSON ou string contendo inteiro (como o Jackson
// aceita enums numéricos serializados como texto).
type InteiroFlex int

func (i *InteiroFlex) UnmarshalJSON(dados []byte) error {
	bruto := strings.TrimSpace(string(dados))
	if bruto == "null" || bruto == "" {
		return nil
	}
	if strings.HasPrefix(bruto, "\"") {
		var texto string
		if err := json.Unmarshal(dados, &texto); err != nil {
			return err
		}
		bruto = strings.TrimSpace(texto)
	}
	v, err := strconv.Atoi(bruto)
	if err != nil {
		return fmt.Errorf("inteiro inválido: %s", bruto)
	}
	*i = InteiroFlex(v)
	return nil
}

// ComponentesBaseCalculoInput reúne os componentes monetários usados nas bases
// unificadas e no grupo gComponentesBC do item.
type ComponentesBaseCalculoInput struct {
	VProd       *TextoDecimal `json:"vProd"`
	VFrete      *TextoDecimal `json:"vFrete"`
	VSeg        *TextoDecimal `json:"vSeg"`
	VOutro      *TextoDecimal `json:"vOutro"`
	VII         *TextoDecimal `json:"vII"`
	VIS         *TextoDecimal `json:"vIS"`
	VDesc       *TextoDecimal `json:"vDesc"`
	VPIS        *TextoDecimal `json:"vPIS"`
	VCOFINS     *TextoDecimal `json:"vCOFINS"`
	VICMS       *TextoDecimal `json:"vICMS"`
	VICMSUFDest *TextoDecimal `json:"vICMSUFDest"`
	VFCP        *TextoDecimal `json:"vFCP"`
	VFCPUFDest  *TextoDecimal `json:"vFCPUFDest"`
	VICMSMono   *TextoDecimal `json:"vICMSMono"`
	VISSQN      *TextoDecimal `json:"vISSQN"`
}

func (c *ComponentesBaseCalculoInput) possuiComponentes() bool {
	if c == nil {
		return false
	}
	return c.VProd != nil || c.VFrete != nil || c.VSeg != nil || c.VOutro != nil ||
		c.VII != nil || c.VIS != nil || c.VDesc != nil || c.VPIS != nil || c.VCOFINS != nil ||
		c.VICMS != nil || c.VICMSUFDest != nil || c.VFCP != nil || c.VFCPUFDest != nil ||
		c.VICMSMono != nil || c.VISSQN != nil
}

func (c *ComponentesBaseCalculoInput) valores() map[string]*TextoDecimal {
	if c == nil {
		return nil
	}
	return map[string]*TextoDecimal{
		"vProd": c.VProd, "vFrete": c.VFrete, "vSeg": c.VSeg, "vOutro": c.VOutro,
		"vII": c.VII, "vIS": c.VIS, "vDesc": c.VDesc, "vPIS": c.VPIS,
		"vCOFINS": c.VCOFINS, "vICMS": c.VICMS, "vICMSUFDest": c.VICMSUFDest,
		"vFCP": c.VFCP, "vFCPUFDest": c.VFCPUFDest, "vICMSMono": c.VICMSMono,
		"vISSQN": c.VISSQN,
	}
}

// BaseCalculoUnificadaInput é a entrada flat do endpoint de base unificada.
type BaseCalculoUnificadaInput struct {
	AnoFatoGerador *InteiroFlex `json:"anoFatoGerador"`
	TipoDocumento  *InteiroFlex `json:"tipoDocumento"`
	Natureza       *string      `json:"natureza"`
	ComponentesBaseCalculoInput
}

// BaseCalculoISMercadoriasInput é a entrada do endpoint is-mercadorias.
type BaseCalculoISMercadoriasInput struct {
	AnoFatoGerador        *InteiroFlex  `json:"anoFatoGerador"`
	ValorBem              *TextoDecimal `json:"valorBem"`
	AjusteAcrescimos      *TextoDecimal `json:"ajusteAcrescimos"`
	Juros                 *TextoDecimal `json:"juros"`
	Multas                *TextoDecimal `json:"multas"`
	Encargos              *TextoDecimal `json:"encargos"`
	FreteCobrado          *TextoDecimal `json:"freteCobrado"`
	OutrosTributos        *TextoDecimal `json:"outrosTributos"`
	DemaisImportancias    *TextoDecimal `json:"demaisImportancias"`
	ICMS                  *TextoDecimal `json:"icms"`
	ISS                   *TextoDecimal `json:"iss"`
	COSIP                 *TextoDecimal `json:"cosip"`
	IPI                   *TextoDecimal `json:"ipi"`
	DescontoIncondicional *TextoDecimal `json:"descontoIncondicional"`
	Bonificacao           *TextoDecimal `json:"bonificacao"`
	DevolucaoVendas       *TextoDecimal `json:"devolucaoVendas"`
}

// BaseCalculoCibsInput é a entrada do endpoint cbs-ibs-mercadorias.
type BaseCalculoCibsInput struct {
	AnoFatoGerador        *InteiroFlex  `json:"anoFatoGerador"`
	ValorBem              *TextoDecimal `json:"valorBem"`
	AjusteAcrescimos      *TextoDecimal `json:"ajusteAcrescimos"`
	Juros                 *TextoDecimal `json:"juros"`
	Multas                *TextoDecimal `json:"multas"`
	Encargos              *TextoDecimal `json:"encargos"`
	Frete                 *TextoDecimal `json:"frete"`
	ImpostoSeletivo       *TextoDecimal `json:"impostoSeletivo"`
	OutrosTributos        *TextoDecimal `json:"outrosTributos"`
	DemaisImportancias    *TextoDecimal `json:"demaisImportancias"`
	ICMS                  *TextoDecimal `json:"icms"`
	ISS                   *TextoDecimal `json:"iss"`
	PIS                   *TextoDecimal `json:"pis"`
	PISImportacao         *TextoDecimal `json:"pisImportacao"`
	COFINS                *TextoDecimal `json:"cofins"`
	COFINSImportacao      *TextoDecimal `json:"cofinsImportacao"`
	COSIP                 *TextoDecimal `json:"cosip"`
	IPI                   *TextoDecimal `json:"ipi"`
	DescontoIncondicional *TextoDecimal `json:"descontoIncondicional"`
}

type naturezaBase int

const (
	naturezaQualquer naturezaBase = iota
	naturezaBem
	naturezaServico
)

func (n naturezaBase) texto() string {
	switch n {
	case naturezaBem:
		return "BEM"
	case naturezaServico:
		return "SERVICO"
	default:
		return "null"
	}
}

type operacaoBase int

const (
	operacaoSoma operacaoBase = iota
	operacaoSubtrai
)

const (
	baseRG uint8 = 1 << iota
	baseIS
	baseSN
)

type elementoBase struct {
	tag       string
	operacao  operacaoBase
	bases     uint8
	natureza  naturezaBase
	anoInicio int
	anoFim    int
	tipos     []int
}

var elementosBase = []elementoBase{
	{"vProd", operacaoSoma, baseRG | baseIS | baseSN, naturezaQualquer, 2026, 2033, []int{55, 65}},
	{"vFrete", operacaoSoma, baseRG | baseIS | baseSN, naturezaQualquer, 2026, 2033, []int{55, 65}},
	{"vSeg", operacaoSoma, baseRG | baseIS | baseSN, naturezaQualquer, 2026, 2033, []int{55, 65}},
	{"vOutro", operacaoSoma, baseRG | baseIS | baseSN, naturezaQualquer, 2026, 2033, []int{55, 65}},
	{"vII", operacaoSoma, baseRG | baseIS, naturezaBem, 2026, 2033, []int{55}},
	{"vIS", operacaoSoma, baseRG | baseSN, naturezaQualquer, 2027, 2033, []int{55, 65}},
	{"vDesc", operacaoSubtrai, baseRG | baseIS | baseSN, naturezaQualquer, 2026, 2033, []int{55, 65}},
	{"vPIS", operacaoSubtrai, baseRG | baseIS, naturezaQualquer, 2026, 2026, []int{55, 65}},
	{"vCOFINS", operacaoSubtrai, baseRG | baseIS, naturezaQualquer, 2026, 2026, []int{55, 65}},
	{"vICMS", operacaoSubtrai, baseRG | baseIS, naturezaBem, 2026, 2032, []int{55, 65}},
	{"vICMSUFDest", operacaoSubtrai, baseRG | baseIS, naturezaBem, 2026, 2032, []int{55}},
	{"vFCP", operacaoSubtrai, baseRG | baseIS, naturezaBem, 2026, 2032, []int{55, 65}},
	{"vFCPUFDest", operacaoSubtrai, baseRG | baseIS, naturezaBem, 2026, 2032, []int{55}},
	{"vICMSMono", operacaoSubtrai, baseRG | baseIS, naturezaBem, 2026, 2032, []int{55, 65}},
	{"vISSQN", operacaoSubtrai, baseRG | baseIS, naturezaServico, 2026, 2032, []int{55, 65}},
}

func tipoDocumentoValido(tipo int) bool { return tipo == 55 || tipo == 65 }

func (e elementoBase) ativo(ano int, natureza *naturezaBase, tipoDocumento int) bool {
	if ano < e.anoInicio || ano > e.anoFim {
		return false
	}
	if e.natureza != naturezaQualquer {
		if natureza == nil || *natureza != e.natureza {
			return false
		}
	}
	for _, t := range e.tipos {
		if t == tipoDocumento {
			return true
		}
	}
	return false
}

func (e elementoBase) motivoNaoComposicao(ano int, natureza *naturezaBase, tipoDocumento int) string {
	if ano < e.anoInicio || ano > e.anoFim {
		return fmt.Sprintf("Campo %s não compõe as bases para o ano %d (vigência %d–%d) e foi ignorado no cálculo",
			e.tag, ano, e.anoInicio, e.anoFim)
	}
	if e.natureza != naturezaQualquer {
		if natureza == nil || *natureza != e.natureza {
			natTexto := "null"
			if natureza != nil {
				natTexto = natureza.texto()
			}
			return fmt.Sprintf("Campo %s não compõe as bases para a natureza %s (aplicável apenas a %s) e foi ignorado no cálculo",
				e.tag, natTexto, e.natureza.texto())
		}
	}
	return fmt.Sprintf("Campo %s não compõe as bases para o documento modelo %d e foi ignorado no cálculo",
		e.tag, tipoDocumento)
}

type basesUnificadasExatas struct {
	RG     tributo.Decimal
	IS     tributo.Decimal
	SN     tributo.Decimal
	Avisos []string
}

func calcularBasesUnificadasExatas(componentes *ComponentesBaseCalculoInput, ano int, natureza *naturezaBase, tipoDocumento int) (basesUnificadasExatas, error) {
	if err := parseComponentesUnificados(componentes); err != nil {
		return basesUnificadasExatas{}, err
	}
	valores := componentes.valores()
	z := decZero()
	var rgSoma, rgSub, isSoma, isSub, snSoma, snSub = z, z, z, z, z, z
	avisos := make([]string, 0)
	for _, elemento := range elementosBase {
		var valor *tributo.Decimal
		if p := valores[elemento.tag]; p != nil {
			d, err := p.Decimal()
			if err != nil {
				return basesUnificadasExatas{}, erroCampoInvalidoFmt("Campo %s inválido", elemento.tag)
			}
			if d.Sinal() < 0 {
				return basesUnificadasExatas{}, erroCampoInvalidoFmt("Campo %s não pode ser negativo", elemento.tag)
			}
			valor = &d
		}
		if !elemento.ativo(ano, natureza, tipoDocumento) {
			if valor != nil && valor.Sinal() != 0 {
				avisos = append(avisos, elemento.motivoNaoComposicao(ano, natureza, tipoDocumento))
			}
			continue
		}
		if valor == nil || valor.Sinal() == 0 {
			continue
		}
		v := *valor
		if elemento.operacao == operacaoSoma {
			if elemento.bases&baseRG != 0 {
				rgSoma = rgSoma.Somar(v)
			}
			if elemento.bases&baseIS != 0 {
				isSoma = isSoma.Somar(v)
			}
			if elemento.bases&baseSN != 0 {
				snSoma = snSoma.Somar(v)
			}
		} else {
			if elemento.bases&baseRG != 0 {
				rgSub = rgSub.Somar(v)
			}
			if elemento.bases&baseIS != 0 {
				isSub = isSub.Somar(v)
			}
			if elemento.bases&baseSN != 0 {
				snSub = snSub.Somar(v)
			}
		}
	}
	return basesUnificadasExatas{
		RG:     rgSoma.Subtrair(rgSub),
		IS:     isSoma.Subtrair(isSub),
		SN:     snSoma.Subtrair(snSub),
		Avisos: avisos,
	}, nil
}

type baseCalculoUnificadaSaida struct {
	BaseRG NumeroJSON `json:"baseRG"`
	BaseIS NumeroJSON `json:"baseIS"`
	BaseSN NumeroJSON `json:"baseSN"`
	Avisos []string   `json:"avisos"`
}

func erroCampoInvalido(detalhe string) *Erro {
	e := novoErro("REG-024", "", detalhe)
	e.StatusCode = http.StatusBadRequest
	return e
}

func decodeJSON(corpo []byte, destino any) error {
	if len(strings.TrimSpace(string(corpo))) == 0 {
		return fmt.Errorf("corpo vazio")
	}
	if err := json.Unmarshal(corpo, destino); err != nil {
		return err
	}
	return nil
}

func erroCampoInvalidoFmt(format string, args ...any) *Erro {
	return erroCampoInvalido(fmt.Sprintf(format, args...))
}

func parseTextoOpcional(p *TextoDecimal, campo string) (tributo.Decimal, error) {
	if p == nil {
		return decZero(), nil
	}
	d, err := p.Decimal()
	if err != nil {
		return tributo.Decimal{}, erroCampoInvalidoFmt("Campo %s inválido", campo)
	}
	if d.Sinal() < 0 {
		return tributo.Decimal{}, erroCampoInvalidoFmt("Campo %s não pode ser negativo", campo)
	}
	return d, nil
}

func parseComponentesUnificados(c *ComponentesBaseCalculoInput) error {
	if c == nil {
		return nil
	}
	campos := []struct {
		nome string
		ptr  *TextoDecimal
	}{
		{"vProd", c.VProd}, {"vFrete", c.VFrete}, {"vSeg", c.VSeg}, {"vOutro", c.VOutro},
		{"vII", c.VII}, {"vIS", c.VIS}, {"vDesc", c.VDesc}, {"vPIS", c.VPIS},
		{"vCOFINS", c.VCOFINS}, {"vICMS", c.VICMS}, {"vICMSUFDest", c.VICMSUFDest},
		{"vFCP", c.VFCP}, {"vFCPUFDest", c.VFCPUFDest}, {"vICMSMono", c.VICMSMono},
		{"vISSQN", c.VISSQN},
	}
	for _, campo := range campos {
		if _, err := parseTextoOpcional(campo.ptr, campo.nome); err != nil {
			return err
		}
	}
	return nil
}

func parseNaturezaTexto(texto string) (*naturezaBase, error) {
	normalizado := strings.ToUpper(strings.TrimSpace(texto))
	replacer := strings.NewReplacer(
		"Á", "A", "À", "A", "Ã", "A", "Â", "A",
		"Ç", "C", "É", "E", "Ê", "E", "Í", "I",
		"Ó", "O", "Ô", "O", "Õ", "O", "Ú", "U", " ", "_",
	)
	normalizado = replacer.Replace(normalizado)
	switch normalizado {
	case "BEM":
		n := naturezaBem
		return &n, nil
	case "SERVICO":
		n := naturezaServico
		return &n, nil
	default:
		return nil, erroCampoInvalido("Campo natureza inválido")
	}
}

func (s *Servico) processarBaseUnificada(corpo []byte) (regime.Resultado, error) {
	var entrada BaseCalculoUnificadaInput
	if err := decodeJSON(corpo, &entrada); err != nil {
		return regime.Resultado{}, erroCampoInvalido("corpo da requisição inválido")
	}
	if entrada.AnoFatoGerador == nil || entrada.TipoDocumento == nil || entrada.Natureza == nil || strings.TrimSpace(*entrada.Natureza) == "" {
		return regime.Resultado{}, erroCampoInvalido("Campos obrigatórios não informados")
	}
	tipoDocumento := int(*entrada.TipoDocumento)
	if !tipoDocumentoValido(tipoDocumento) {
		return regime.Resultado{}, erroCampoInvalido("Tipo de documento deve ser 55 (NF-e) ou 65 (NFC-e)")
	}
	natureza, err := parseNaturezaTexto(*entrada.Natureza)
	if err != nil {
		return regime.Resultado{}, err
	}
	bases, err := calcularBasesUnificadasExatas(&entrada.ComponentesBaseCalculoInput, int(*entrada.AnoFatoGerador), natureza, tipoDocumento)
	if err != nil {
		return regime.Resultado{}, err
	}
	saida := baseCalculoUnificadaSaida{
		BaseRG: NumeroJSON(bases.RG.Arredondar(2).String()),
		BaseIS: NumeroJSON(bases.IS.Arredondar(2).String()),
		BaseSN: NumeroJSON(bases.SN.Arredondar(2).String()),
		Avisos: bases.Avisos,
	}
	if saida.Avisos == nil {
		saida.Avisos = []string{}
	}
	return resultadoJSON(http.StatusOK, saida)
}

func camposVigenciaOrdenados(campos map[string]tributo.Decimal) []string {
	var nomes []string
	for nome, valor := range campos {
		if valor.Sinal() != 0 {
			nomes = append(nomes, nome)
		}
	}
	sort.Strings(nomes)
	return nomes
}

func validarLimiteVigencia(campos map[string]tributo.Decimal, ano, anoExtincao int) error {
	if ano < anoExtincao {
		return nil
	}
	nomes := camposVigenciaOrdenados(campos)
	if len(nomes) == 0 {
		return nil
	}
	return erroCampoInvalidoFmt("Os seguintes campos não podem ser informados a partir de %d: %s", anoExtincao, strings.Join(nomes, ", "))
}

func validarBaseNegativa(base tributo.Decimal) error {
	if base.Sinal() < 0 {
		return erroCampoInvalido("Base de cálculo não pode ser negativa. A soma dos valores que não integram a base é maior que a soma dos valores que integram a base.")
	}
	return nil
}

type baseCalculoSaida struct {
	BaseCalculo NumeroJSON `json:"baseCalculo"`
}

func (s *Servico) processarIsMercadorias(corpo []byte) (regime.Resultado, error) {
	var entrada BaseCalculoISMercadoriasInput
	if err := decodeJSON(corpo, &entrada); err != nil {
		return regime.Resultado{}, erroCampoInvalido("corpo da requisição inválido")
	}
	if entrada.AnoFatoGerador == nil || int(*entrada.AnoFatoGerador) <= 0 {
		return regime.Resultado{}, erroCampoInvalido("Campo anoFatoGerador inválido")
	}
	ano := int(*entrada.AnoFatoGerador)
	if ano < 2027 {
		return regime.Resultado{}, erroCampoInvalido("Para IS, o ano do fato gerador deve ser 2027 ou superior")
	}
	valorBem, err := parseTextoOpcional(entrada.ValorBem, "valorBem")
	if err != nil {
		return regime.Resultado{}, err
	}
	ajuste, err := parseTextoOpcional(entrada.AjusteAcrescimos, "ajusteAcrescimos")
	if err != nil {
		return regime.Resultado{}, err
	}
	juros, err := parseTextoOpcional(entrada.Juros, "juros")
	if err != nil {
		return regime.Resultado{}, err
	}
	multas, err := parseTextoOpcional(entrada.Multas, "multas")
	if err != nil {
		return regime.Resultado{}, err
	}
	encargos, err := parseTextoOpcional(entrada.Encargos, "encargos")
	if err != nil {
		return regime.Resultado{}, err
	}
	frete, err := parseTextoOpcional(entrada.FreteCobrado, "freteCobrado")
	if err != nil {
		return regime.Resultado{}, err
	}
	outrosTributos, err := parseTextoOpcional(entrada.OutrosTributos, "outrosTributos")
	if err != nil {
		return regime.Resultado{}, err
	}
	demais, err := parseTextoOpcional(entrada.DemaisImportancias, "demaisImportancias")
	if err != nil {
		return regime.Resultado{}, err
	}
	icms, err := parseTextoOpcional(entrada.ICMS, "icms")
	if err != nil {
		return regime.Resultado{}, err
	}
	iss, err := parseTextoOpcional(entrada.ISS, "iss")
	if err != nil {
		return regime.Resultado{}, err
	}
	cosip, err := parseTextoOpcional(entrada.COSIP, "cosip")
	if err != nil {
		return regime.Resultado{}, err
	}
	ipi, err := parseTextoOpcional(entrada.IPI, "ipi")
	if err != nil {
		return regime.Resultado{}, err
	}
	desconto, err := parseTextoOpcional(entrada.DescontoIncondicional, "descontoIncondicional")
	if err != nil {
		return regime.Resultado{}, err
	}
	bonificacao, err := parseTextoOpcional(entrada.Bonificacao, "bonificacao")
	if err != nil {
		return regime.Resultado{}, err
	}
	devolucao, err := parseTextoOpcional(entrada.DevolucaoVendas, "devolucaoVendas")
	if err != nil {
		return regime.Resultado{}, err
	}
	if err := validarLimiteVigencia(map[string]tributo.Decimal{"ICMS": icms, "ISS": iss}, ano, 2033); err != nil {
		return regime.Resultado{}, err
	}
	integra := valorBem.Somar(ajuste).Somar(juros).Somar(multas).Somar(encargos).
		Somar(frete).Somar(outrosTributos).Somar(demais)
	naoIntegra := cosip.Somar(ipi).Somar(desconto).Somar(bonificacao).Somar(devolucao).
		Somar(icms).Somar(iss)
	base := integra.Subtrair(naoIntegra)
	if err := validarBaseNegativa(base); err != nil {
		return regime.Resultado{}, err
	}
	return resultadoJSON(http.StatusOK, baseCalculoSaida{BaseCalculo: NumeroJSON(base.String())})
}

func (s *Servico) processarCbsIbsMercadorias(corpo []byte) (regime.Resultado, error) {
	var entrada BaseCalculoCibsInput
	if err := decodeJSON(corpo, &entrada); err != nil {
		return regime.Resultado{}, erroCampoInvalido("corpo da requisição inválido")
	}
	if entrada.AnoFatoGerador == nil || int(*entrada.AnoFatoGerador) <= 0 {
		return regime.Resultado{}, erroCampoInvalido("Campo anoFatoGerador inválido")
	}
	ano := int(*entrada.AnoFatoGerador)
	if ano < 2026 {
		return regime.Resultado{}, erroCampoInvalido("Para CBS/IBS, o ano do fato gerador deve ser 2026 ou superior")
	}
	valorBem, err := parseTextoOpcional(entrada.ValorBem, "valorBem")
	if err != nil {
		return regime.Resultado{}, err
	}
	ajuste, err := parseTextoOpcional(entrada.AjusteAcrescimos, "ajusteAcrescimos")
	if err != nil {
		return regime.Resultado{}, err
	}
	juros, err := parseTextoOpcional(entrada.Juros, "juros")
	if err != nil {
		return regime.Resultado{}, err
	}
	multas, err := parseTextoOpcional(entrada.Multas, "multas")
	if err != nil {
		return regime.Resultado{}, err
	}
	encargos, err := parseTextoOpcional(entrada.Encargos, "encargos")
	if err != nil {
		return regime.Resultado{}, err
	}
	frete, err := parseTextoOpcional(entrada.Frete, "frete")
	if err != nil {
		return regime.Resultado{}, err
	}
	impostoSeletivo, err := parseTextoOpcional(entrada.ImpostoSeletivo, "impostoSeletivo")
	if err != nil {
		return regime.Resultado{}, err
	}
	outrosTributos, err := parseTextoOpcional(entrada.OutrosTributos, "outrosTributos")
	if err != nil {
		return regime.Resultado{}, err
	}
	demais, err := parseTextoOpcional(entrada.DemaisImportancias, "demaisImportancias")
	if err != nil {
		return regime.Resultado{}, err
	}
	icms, err := parseTextoOpcional(entrada.ICMS, "icms")
	if err != nil {
		return regime.Resultado{}, err
	}
	iss, err := parseTextoOpcional(entrada.ISS, "iss")
	if err != nil {
		return regime.Resultado{}, err
	}
	pis, err := parseTextoOpcional(entrada.PIS, "pis")
	if err != nil {
		return regime.Resultado{}, err
	}
	pisImportacao, err := parseTextoOpcional(entrada.PISImportacao, "pisImportacao")
	if err != nil {
		return regime.Resultado{}, err
	}
	cofins, err := parseTextoOpcional(entrada.COFINS, "cofins")
	if err != nil {
		return regime.Resultado{}, err
	}
	cofinsImportacao, err := parseTextoOpcional(entrada.COFINSImportacao, "cofinsImportacao")
	if err != nil {
		return regime.Resultado{}, err
	}
	cosip, err := parseTextoOpcional(entrada.COSIP, "cosip")
	if err != nil {
		return regime.Resultado{}, err
	}
	ipi, err := parseTextoOpcional(entrada.IPI, "ipi")
	if err != nil {
		return regime.Resultado{}, err
	}
	desconto, err := parseTextoOpcional(entrada.DescontoIncondicional, "descontoIncondicional")
	if err != nil {
		return regime.Resultado{}, err
	}
	if err := validarLimiteVigencia(map[string]tributo.Decimal{
		"PIS": pis, "PIS Importação": pisImportacao,
		"COFINS": cofins, "COFINS Importação": cofinsImportacao,
	}, ano, 2027); err != nil {
		return regime.Resultado{}, err
	}
	if err := validarLimiteVigencia(map[string]tributo.Decimal{"ICMS": icms, "ISS": iss}, ano, 2033); err != nil {
		return regime.Resultado{}, err
	}
	integra := valorBem.Somar(ajuste).Somar(juros).Somar(multas).Somar(encargos).
		Somar(frete).Somar(impostoSeletivo).Somar(outrosTributos).Somar(demais)
	naoIntegra := cosip.Somar(ipi).Somar(desconto).Somar(pis).Somar(pisImportacao).
		Somar(cofins).Somar(cofinsImportacao).Somar(icms).Somar(iss)
	base := integra.Subtrair(naoIntegra)
	if err := validarBaseNegativa(base); err != nil {
		return regime.Resultado{}, err
	}
	return resultadoJSON(http.StatusOK, baseCalculoSaida{BaseCalculo: NumeroJSON(base.String())})
}

// ─── Base unificada NFS-e ───────────────────────────────────────────────────

type situacaoNfse int

const (
	situacaoComum situacaoNfse = iota
	situacaoSalaoParceiro
	situacaoLocacao
)

func (s situacaoNfse) ignoraDocumentos() bool { return s == situacaoLocacao }

type opcaoSimples int

const (
	opNaoOptante opcaoSimples = 1
	opMEI        opcaoSimples = 2
	opOptante    opcaoSimples = 3
	opPendente   opcaoSimples = 4
)

func (o opcaoSimples) valida() bool               { return o >= 1 && o <= 4 }
func (o opcaoSimples) isOptante() bool            { return o == opOptante || o == opPendente }
func (o opcaoSimples) isMEI() bool                { return o == opMEI }
func (o opcaoSimples) isPendente() bool           { return o == opPendente }
func (o opcaoSimples) exigeRegimeApuracao() bool  { return o.isOptante() }
func (o opcaoSimples) proibeRegimeApuracao() bool { return o == opNaoOptante }
func (o opcaoSimples) vedaLocacao() bool          { return o == opMEI || o == opOptante }
func (o opcaoSimples) baseSNInaplicavel() bool    { return o == opNaoOptante || o == opMEI }

type regimeApuracaoSN int

const (
	regIbsCbsPeloSN        regimeApuracaoSN = 1
	regCbsPeloSNIbsRegular regimeApuracaoSN = 2
	regAmbosRegulares      regimeApuracaoSN = 3
)

func (r regimeApuracaoSN) valida() bool          { return r >= 1 && r <= 3 }
func (r regimeApuracaoSN) isCalculaBaseSN() bool { return r != regAmbosRegulares }

type documentoAjusteNfseInput struct {
	TpAjusteBC   string        `json:"tpAjusteBC"`
	VAjusteAplic *TextoDecimal `json:"vAjusteAplic"`
	XTpAjusteBC  string        `json:"xTpAjusteBC"`
}

type locacaoNfseInput struct {
	PCopropriedade        *TextoDecimal `json:"pCopropriedade"`
	VTotOper              *TextoDecimal `json:"vTotOper"`
	VDescIncondTot        *TextoDecimal `json:"vDescIncondTot"`
	SomaAjustesLocImoveis *TextoDecimal `json:"somaAjustesLocImoveis"`
}

type baseCalculoUnificadaNfseInput struct {
	AnoFatoGerador *InteiroFlex               `json:"anoFatoGerador"`
	OpSimpNac      *InteiroFlex               `json:"opSimpNac"`
	Situacao       *string                    `json:"situacao"`
	VServ          *TextoDecimal              `json:"vServ"`
	VDescIncond    *TextoDecimal              `json:"vDescIncond"`
	VISSQN         *TextoDecimal              `json:"vISSQN"`
	VPIS           *TextoDecimal              `json:"vPIS"`
	VCOFINS        *TextoDecimal              `json:"vCOFINS"`
	RegApIBSCBSSN  *InteiroFlex               `json:"regApIBSCBSSN"`
	Documentos     []documentoAjusteNfseInput `json:"documentos"`
	Locacao        *locacaoNfseInput          `json:"locacao"`
}

type erroBaseCalculoNfse struct {
	Codigo   string `json:"codigo"`
	Mensagem string `json:"mensagem"`
}

type baseCalculoUnificadaNfseSaida struct {
	BaseRG *NumeroJSON           `json:"baseRG"`
	BaseSN *NumeroJSON           `json:"baseSN"`
	Avisos []string              `json:"avisos"`
	Erros  []erroBaseCalculoNfse `json:"erros"`
}

func parseSituacaoNfse(texto string) (situacaoNfse, error) {
	switch strings.TrimSpace(texto) {
	case "comum":
		return situacaoComum, nil
	case "salaoParceiro":
		return situacaoSalaoParceiro, nil
	case "locacao9903":
		return situacaoLocacao, nil
	default:
		return 0, erroCampoInvalido("Campo situacao inválido")
	}
}

func tipoAjusteRepercuteIbsCbs(codigo string) bool {
	switch codigo {
	case "101", "102", "103", "104", "105", "199":
		return true
	default:
		return false
	}
}

func tipoAjusteRepercuteSN(codigo string) bool { return codigo == "9" }

func tipoAjusteConhecido(codigo string) bool {
	switch codigo {
	case "101", "102", "103", "104", "105", "199", "9":
		return true
	default:
		return false
	}
}

func tipoAjusteRequerDescricao(codigo string) bool { return codigo == "199" }

func (s *Servico) processarBaseUnificadaNfse(corpo []byte) (regime.Resultado, error) {
	var entrada baseCalculoUnificadaNfseInput
	if err := decodeJSON(corpo, &entrada); err != nil {
		return regime.Resultado{}, erroCampoInvalido("corpo da requisição inválido")
	}
	if entrada.AnoFatoGerador == nil || entrada.OpSimpNac == nil || entrada.Situacao == nil {
		return regime.Resultado{}, erroCampoInvalido("Campos obrigatórios não informados")
	}
	opSN := opcaoSimples(int(*entrada.OpSimpNac))
	if !opSN.valida() {
		return regime.Resultado{}, erroCampoInvalidoFmt("Código inválido para OpcaoSimplesNacional: %d", int(opSN))
	}
	situacao, err := parseSituacaoNfse(*entrada.Situacao)
	if err != nil {
		return regime.Resultado{}, err
	}
	var regAp *regimeApuracaoSN
	if entrada.RegApIBSCBSSN != nil {
		r := regimeApuracaoSN(int(*entrada.RegApIBSCBSSN))
		if !r.valida() {
			return regime.Resultado{}, erroCampoInvalidoFmt("Código inválido para RegimeApuracaoIbsCbsSN: %d", int(r))
		}
		regAp = &r
	}
	if situacao == situacaoLocacao && entrada.Locacao == nil {
		return regime.Resultado{}, erroCampoInvalido("Campo locacao obrigatório quando situacao é locacao9903")
	}
	vServ, err := parseTextoOpcional(entrada.VServ, "vServ")
	if err != nil {
		return regime.Resultado{}, err
	}
	vDescIncond, err := parseTextoOpcional(entrada.VDescIncond, "vDescIncond")
	if err != nil {
		return regime.Resultado{}, err
	}
	vISSQN, err := parseTextoOpcional(entrada.VISSQN, "vISSQN")
	if err != nil {
		return regime.Resultado{}, err
	}
	vPIS, err := parseTextoOpcional(entrada.VPIS, "vPIS")
	if err != nil {
		return regime.Resultado{}, err
	}
	vCOFINS, err := parseTextoOpcional(entrada.VCOFINS, "vCOFINS")
	if err != nil {
		return regime.Resultado{}, err
	}
	for i := range entrada.Documentos {
		doc := &entrada.Documentos[i]
		if strings.TrimSpace(doc.TpAjusteBC) == "" {
			return regime.Resultado{}, erroCampoInvalidoFmt("Campo tpAjusteBC obrigatório no documento %d", i)
		}
		if doc.VAjusteAplic == nil {
			return regime.Resultado{}, erroCampoInvalidoFmt("Campo vAjusteAplic obrigatório no documento %d", i)
		}
		if _, err := parseTextoOpcional(doc.VAjusteAplic, "vAjusteAplic"); err != nil {
			return regime.Resultado{}, err
		}
	}
	var loc *locacaoNfseInput
	if entrada.Locacao != nil {
		loc = entrada.Locacao
		for _, campo := range []struct {
			nome string
			ptr  *TextoDecimal
		}{
			{"pCopropriedade", loc.PCopropriedade},
			{"vTotOper", loc.VTotOper},
			{"vDescIncondTot", loc.VDescIncondTot},
			{"somaAjustesLocImoveis", loc.SomaAjustesLocImoveis},
		} {
			if campo.ptr == nil {
				return regime.Resultado{}, erroCampoInvalidoFmt("Campo %s obrigatório", campo.nome)
			}
			if _, err := parseTextoOpcional(campo.ptr, campo.nome); err != nil {
				return regime.Resultado{}, err
			}
		}
	}

	ano := int(*entrada.AnoFatoGerador)
	avisos := make([]string, 0)
	erros := make([]erroBaseCalculoNfse, 0)

	if opSN.exigeRegimeApuracao() && regAp == nil {
		erros = append(erros, erroBaseCalculoNfse{"REG-039", "Campo regApIBSCBSSN obrigatório para optante do Simples Nacional"})
	}
	if opSN.proibeRegimeApuracao() && regAp != nil {
		erros = append(erros, erroBaseCalculoNfse{"REG-039", "Campo regApIBSCBSSN proibido para não optante do Simples Nacional"})
	}
	if opSN.vedaLocacao() && situacao == situacaoLocacao {
		erros = append(erros, erroBaseCalculoNfse{"REG-040", "Locação de imóveis incompatível com optante do Simples Nacional"})
	}

	documentosValidos := make([]documentoAjusteNfseInput, 0, len(entrada.Documentos))
	for _, doc := range entrada.Documentos {
		if !tipoAjusteConhecido(doc.TpAjusteBC) {
			avisos = append(avisos, fmt.Sprintf("Tipo de ajuste '%s' desconhecido: documento ignorado", doc.TpAjusteBC))
			continue
		}
		if tipoAjusteRequerDescricao(doc.TpAjusteBC) && strings.TrimSpace(doc.XTpAjusteBC) == "" {
			erros = append(erros, erroBaseCalculoNfse{"REG-042", "Campo xTpAjusteBC obrigatório para tipo de ajuste 199"})
			continue
		}
		documentosValidos = append(documentosValidos, doc)
	}

	if opSN.isMEI() {
		avisos = append(avisos, "E1302: Operação MEI: bases de cálculo não aplicáveis")
		if len(entrada.Documentos) > 0 {
			erros = append(erros, erroBaseCalculoNfse{"REG-043", "Documentos de ajuste não são permitidos para MEI"})
		}
		saida := baseCalculoUnificadaNfseSaida{BaseRG: nil, BaseSN: nil, Avisos: avisos, Erros: erros}
		return resultadoJSON(http.StatusOK, saida)
	}

	z := decZero()
	vCalcAjuste := z
	somaProfissional := z
	if !situacao.ignoraDocumentos() {
		for _, doc := range documentosValidos {
			v, _ := parseTextoOpcional(doc.VAjusteAplic, "vAjusteAplic")
			if tipoAjusteRepercuteIbsCbs(doc.TpAjusteBC) {
				vCalcAjuste = vCalcAjuste.Somar(v)
			}
			if tipoAjusteRepercuteSN(doc.TpAjusteBC) {
				somaProfissional = somaProfissional.Somar(v)
			}
		}
	}
	if vCalcAjuste.Sinal() > 0 && vCalcAjuste.Cmp(vServ) >= 0 {
		erros = append(erros, erroBaseCalculoNfse{
			"REG-044",
			fmt.Sprintf("Soma dos ajustes (%s) excede ou iguala o valor do serviço (%s)",
				vCalcAjuste.Arredondar(2).String(), vServ.Arredondar(2).String()),
		})
	}
	if situacao == situacaoLocacao && len(entrada.Documentos) > 0 {
		avisos = append(avisos, "Documentos de ajuste ignorados em contexto de locação de imóveis")
	}
	if situacao != situacaoLocacao && entrada.Locacao != nil {
		avisos = append(avisos, "Grupo locacao ignorado fora de contexto de locação de imóveis")
	}

	fator := z
	var baseRGExata tributo.Decimal
	if situacao == situacaoLocacao {
		pCoprop, _ := parseTextoOpcional(loc.PCopropriedade, "pCopropriedade")
		vTotOper, _ := parseTextoOpcional(loc.VTotOper, "vTotOper")
		vDescTot, _ := parseTextoOpcional(loc.VDescIncondTot, "vDescIncondTot")
		somaAjustes, _ := parseTextoOpcional(loc.SomaAjustesLocImoveis, "somaAjustesLocImoveis")
		fator = pCoprop.PercentualParaFracao()
		vServEfetivo := fator.Multiplicar(vTotOper)
		vDescEfetivo := fator.Multiplicar(vDescTot)
		vCalcAjusteLoc := fator.Multiplicar(somaAjustes)
		pisDeduz := z
		cofinsDeduz := z
		if ano < 2027 {
			pisDeduz = vPIS
			cofinsDeduz = vCOFINS
		}
		baseRGExata = vServEfetivo.Subtrair(vDescEfetivo).Subtrair(vCalcAjusteLoc).Subtrair(pisDeduz).Subtrair(cofinsDeduz)
	} else {
		issDeduz := z
		if ano < 2033 {
			issDeduz = vISSQN
		}
		pisDeduz := z
		cofinsDeduz := z
		if ano < 2027 {
			pisDeduz = vPIS
			cofinsDeduz = vCOFINS
		}
		baseRGExata = vServ.Subtrair(vDescIncond).Subtrair(vCalcAjuste).Subtrair(issDeduz).Subtrair(pisDeduz).Subtrair(cofinsDeduz)
	}

	var baseSNExata *tributo.Decimal
	if !opSN.baseSNInaplicavel() && regAp != nil {
		var base tributo.Decimal
		if situacao == situacaoLocacao {
			vTotOper, _ := parseTextoOpcional(loc.VTotOper, "vTotOper")
			vDescTot, _ := parseTextoOpcional(loc.VDescIncondTot, "vDescIncondTot")
			base = fator.Multiplicar(vTotOper).Subtrair(fator.Multiplicar(vDescTot))
		} else {
			base = vServ.Subtrair(vDescIncond)
		}
		base = base.Subtrair(vCalcAjuste)
		if situacao == situacaoSalaoParceiro && regAp.isCalculaBaseSN() {
			base = base.Subtrair(somaProfissional)
		}
		baseSNExata = &base
	}

	if opSN.isPendente() {
		avisos = append(avisos, "Optante pendente: cálculo realizado com ressalva")
	}

	baseRGFinal := baseRGExata.Arredondar(2)
	var baseSNFinal *tributo.Decimal
	if baseSNExata != nil {
		v := baseSNExata.Arredondar(2)
		baseSNFinal = &v
	}
	if baseRGFinal.Sinal() < 0 {
		erros = append(erros, erroBaseCalculoNfse{
			"REG-041",
			fmt.Sprintf("Base de cálculo RG negativa: %s", baseRGFinal.String()),
		})
	}
	if baseSNFinal != nil && baseSNFinal.Sinal() < 0 {
		erros = append(erros, erroBaseCalculoNfse{
			"REG-041",
			fmt.Sprintf("Base de cálculo SN negativa: %s", baseSNFinal.String()),
		})
	}

	rgNum := NumeroJSON(baseRGFinal.String())
	saida := baseCalculoUnificadaNfseSaida{
		BaseRG: &rgNum,
		BaseSN: nil,
		Avisos: avisos,
		Erros:  erros,
	}
	if baseSNFinal != nil {
		snNum := NumeroJSON(baseSNFinal.String())
		saida.BaseSN = &snNum
	}
	return resultadoJSON(http.StatusOK, saida)
}

// validarBaseCalculoComComponentes calcula a base a partir de gComponentesBC e
// valida/deriva a base declarada no item, espelhando o serviço Java.
func (s *Servico) validarBaseCalculoComComponentes(op *OperacaoEntrada, item *ItemEntrada, ctxOp *contextoOperacao) *Erro {
	tipoDocumento := 0
	if op.TpDoc != nil {
		tipoDocumento = *op.TpDoc
	}
	if !tipoDocumentoValido(tipoDocumento) {
		return erroCampoInvalido("Tipo de documento deve ser 55 (NF-e) ou 65 (NFC-e)")
	}
	var natureza *naturezaBase
	temNCM := strings.TrimSpace(item.NCM) != ""
	temNBS := strings.TrimSpace(item.NBS) != ""
	if temNCM && !temNBS {
		n := naturezaBem
		natureza = &n
	} else if temNBS && !temNCM {
		n := naturezaServico
		natureza = &n
	}
	bases, errBase := calcularBasesUnificadasExatas(item.GComponentesBC, ctxOp.Ano, natureza, tipoDocumento)
	if errBase != nil {
		detalhe := "Componentes de base de cálculo inválidos."
		if e, ok := errBase.(*Erro); ok && len(e.Detalhes) > 0 {
			detalhe = e.Detalhes[0]
		}
		return novoErro("REG-024", "gComponentesBC", detalhe)
	}
	if item.ImpostoSeletivo != nil {
		if bases.IS.Sinal() < 0 {
			return novoErro("REG-023", "impostoSeletivo.baseCalculo", "A base de cálculo do Imposto Seletivo calculada a partir dos componentes é negativa")
		}
		if item.ImpostoSeletivo.BaseCalculo != nil {
			declarada, err := item.ImpostoSeletivo.BaseCalculo.Decimal()
			if err != nil {
				return novoErro("REG-024", "impostoSeletivo.baseCalculo", "Base de cálculo do Imposto Seletivo inválida.")
			}
			if declarada.Cmp(bases.IS) != 0 {
				return novoErro("REG-034", "baseCalculo", fmt.Sprintf(
					"A base de cálculo declarada (%s) diverge da base calculada a partir dos componentes informados (%s)",
					textoValorBase(declarada), textoValorBase(bases.IS)))
			}
		} else {
			txt := TextoDecimal(bases.IS.String())
			item.ImpostoSeletivo.BaseCalculo = &txt
		}
		return nil
	}
	if bases.RG.Sinal() < 0 {
		return novoErro("REG-023", "baseCalculo", "A base de cálculo calculada a partir dos componentes é negativa")
	}
	if item.BaseCalculo != nil {
		declarada, err := item.BaseCalculo.Decimal()
		if err != nil {
			return novoErro("REG-024", "baseCalculo", "Base de cálculo inválida.")
		}
		if declarada.Cmp(bases.RG) != 0 {
			return novoErro("REG-034", "baseCalculo", fmt.Sprintf(
				"A base de cálculo declarada (%s) diverge da base calculada a partir dos componentes informados (%s)",
				textoValorBase(declarada), textoValorBase(bases.RG)))
		}
	} else {
		txt := TextoDecimal(bases.RG.String())
		item.BaseCalculo = &txt
	}
	return nil
}

func textoValorBase(d tributo.Decimal) string {
	// Equivalente a BigDecimal.stripTrailingZeros().scale() <= 2 em Java.
	texto := d.String()
	if strings.Contains(texto, ".") {
		texto = strings.TrimRight(texto, "0")
		texto = strings.TrimRight(texto, ".")
	}
	partes := strings.SplitN(texto, ".", 2)
	if len(partes) == 2 && len(partes[1]) <= 2 {
		return d.Arredondar(2).String()
	}
	if len(partes) == 1 {
		return d.Arredondar(2).String()
	}
	return texto
}
