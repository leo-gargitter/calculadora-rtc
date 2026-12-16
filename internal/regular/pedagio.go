package regular

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
	"github.com/leo-gargitter/calculadora-rtc/internal/regime"
	"github.com/leo-gargitter/calculadora-rtc/internal/tributo"
)

type PedagioInput struct {
	DataHoraEmissao       string               `json:"dataHoraEmissao"`
	CodigoMunicipioOrigem *int64               `json:"codigoMunicipioOrigem"`
	UFMunicipioOrigem     string               `json:"ufMunicipioOrigem"`
	CST                   string               `json:"cst"`
	CClassTrib            string               `json:"cClassTrib"`
	BaseCalculo           *TextoDecimal        `json:"baseCalculo"`
	Trechos               []TrechoPedagioInput `json:"trechos"`
}

type TrechoPedagioInput struct {
	Numero    *int          `json:"numero"`
	Municipio *int64        `json:"municipio"`
	UF        string        `json:"uf"`
	Extensao  *TextoDecimal `json:"extensao"`
}

type PedagioSaida struct {
	DataHoraEmissao   string               `json:"dataHoraEmissao"`
	MunicipioOrigem   int64                `json:"municipioOrigem"`
	UFMunicipioOrigem string               `json:"ufMunicipioOrigem"`
	CST               string               `json:"cst"`
	CClassTrib        string               `json:"cClassTrib"`
	BaseCalculo       NumeroJSON           `json:"baseCalculo"`
	ExtensaoTotal     NumeroJSON           `json:"extensaoTotal"`
	Trechos           []TrechoPedagioSaida `json:"trechos"`
	Total             TotalPedagioSaida    `json:"total"`
}

type TrechoPedagioSaida struct {
	Numero         int                  `json:"numero"`
	Municipio      int64                `json:"municipio"`
	UF             string               `json:"uf"`
	BaseCalculo    NumeroJSON           `json:"baseCalculo"`
	ExtensaoTrecho NumeroJSON           `json:"extensaoTrecho"`
	CBS            *TributoPedagioSaida `json:"cbs,omitempty"`
	IBSEstadual    *TributoPedagioSaida `json:"ibsEstadual,omitempty"`
	IBSMunicipal   *TributoPedagioSaida `json:"ibsMunicipal,omitempty"`
}

type TributoPedagioSaida struct {
	Aliquota         NumeroJSON `json:"aliquota"`
	AliquotaEfetiva  NumeroJSON `json:"aliquotaEfetiva"`
	TributoCalculado NumeroJSON `json:"tributoCalculado"`
}

type TotalPedagioSaida struct {
	CBSTotal          TributoTotalPedagioSaida `json:"cbsTotal"`
	IBSEstadualTotal  TributoTotalPedagioSaida `json:"ibsEstadualTotal"`
	IBSMunicipalTotal TributoTotalPedagioSaida `json:"ibsMunicipalTotal"`
}

type TributoTotalPedagioSaida struct {
	BaseCalculo        string `json:"baseCalculo"`
	ValorApurado       string `json:"valorApurado"`
	ValorDevido        string `json:"valorDevido"`
	ValorTributo       string `json:"valorTributo"`
	MontanteDesonerado string `json:"totalMontanteDesonerado,omitempty"`
}

func (s *Servico) processarPedagio(ctx context.Context, corpo []byte) (regime.Resultado, error) {
	if s == nil || s.Catalogo == nil {
		return regime.Resultado{}, erroInterno("catálogo indisponível")
	}
	var in PedagioInput
	if err := decodeJSON(corpo, &in); err != nil {
		return regime.Resultado{}, erroCampoInvalido("corpo da requisição inválido")
	}
	if strings.TrimSpace(in.DataHoraEmissao) == "" || len(strings.TrimSpace(in.DataHoraEmissao)) < 10 {
		return regime.Resultado{}, erroCampoInvalido("Campo dataHoraEmissao é obrigatório")
	}
	data := strings.TrimSpace(in.DataHoraEmissao)[:10]
	if _, err := time.Parse("2006-01-02", data); err != nil {
		return regime.Resultado{}, erroCampoInvalido("Campo dataHoraEmissao inválido")
	}
	if in.CodigoMunicipioOrigem == nil || *in.CodigoMunicipioOrigem < 0 || *in.CodigoMunicipioOrigem > 9999999 {
		return regime.Resultado{}, erroCampoInvalido("Campo codigoMunicipioOrigem inválido")
	}
	if len(strings.TrimSpace(in.UFMunicipioOrigem)) != 2 {
		return regime.Resultado{}, erroCampoInvalido("Campo ufMunicipioOrigem inválido")
	}
	if len(strings.TrimSpace(in.CST)) != 3 {
		return regime.Resultado{}, erroCampoInvalido("Campo cst inválido")
	}
	if len(strings.TrimSpace(in.CClassTrib)) != 6 {
		return regime.Resultado{}, erroCampoInvalido("Campo cClassTrib inválido")
	}
	base, err := parseTextoOpcional(in.BaseCalculo, "baseCalculo")
	if err != nil {
		return regime.Resultado{}, err
	}
	if len(in.Trechos) == 0 {
		return regime.Resultado{}, erroCampoInvalido("Campo trechos é obrigatório")
	}

	origem, err := s.validarMunicipioPedagio(ctx, in.CodigoMunicipioOrigem, in.UFMunicipioOrigem)
	if err != nil {
		return regime.Resultado{}, err
	}
	_ = origem

	type trechoCalc struct {
		numero    int
		municipio int64
		uf        string
		ufCodigo  int64
		extensao  tributo.Decimal
	}
	trechos := make([]trechoCalc, 0, len(in.Trechos))
	numeros := map[int]bool{}
	extensaoTotal := decZero()
	for i := range in.Trechos {
		t := &in.Trechos[i]
		if t.Numero == nil || *t.Numero < 1 {
			return regime.Resultado{}, erroCampoInvalido("Campo numero do trecho inválido")
		}
		if numeros[*t.Numero] {
			return regime.Resultado{}, erroCampoInvalido(fmt.Sprintf("Número de trecho duplicado: %d", *t.Numero))
		}
		numeros[*t.Numero] = true
		if t.Municipio == nil || *t.Municipio < 0 || *t.Municipio > 9999999 {
			return regime.Resultado{}, erroCampoInvalido("Campo municipio do trecho inválido")
		}
		if len(strings.TrimSpace(t.UF)) != 2 {
			return regime.Resultado{}, erroCampoInvalido("Campo uf do trecho inválido")
		}
		ext, err := parseTextoOpcional(t.Extensao, "extensao")
		if err != nil {
			return regime.Resultado{}, err
		}
		if ext.Sinal() < 0 {
			return regime.Resultado{}, erroCampoInvalido("Campo extensao não pode ser negativo")
		}
		uf, err := s.Catalogo.ConsultarUF(ctx, strings.TrimSpace(t.UF))
		if err != nil {
			return regime.Resultado{}, novoErro("REG-020", "uf", fmt.Sprintf("UF %s não encontrada.", t.UF))
		}
		if _, err := s.validarMunicipioPedagio(ctx, t.Municipio, t.UF); err != nil {
			return regime.Resultado{}, err
		}
		trechos = append(trechos, trechoCalc{
			numero: *t.Numero, municipio: *t.Municipio, uf: strings.ToUpper(strings.TrimSpace(t.UF)),
			ufCodigo: uf.Codigo, extensao: ext,
		})
		extensaoTotal = extensaoTotal.Somar(ext)
	}
	if extensaoTotal.Sinal() <= 0 {
		return regime.Resultado{}, erroCampoInvalido("Campo extensao total deve ser positivo")
	}
	sort.SliceStable(trechos, func(i, j int) bool { return trechos[i].numero < trechos[j].numero })

	aliquotasCBS := make([]tributo.Decimal, len(trechos))
	aliquotasUF := make([]tributo.Decimal, len(trechos))
	aliquotasMun := make([]tributo.Decimal, len(trechos))
	for i, t := range trechos {
		cbs, err := s.buscarAliquotaPadrao(ctx, catalogo.TributoCBS, 0, 0, data)
		if err != nil {
			return regime.Resultado{}, err
		}
		uf, err := s.buscarAliquotaPadrao(ctx, catalogo.TributoIBSUF, t.ufCodigo, 0, data)
		if err != nil {
			return regime.Resultado{}, err
		}
		mun, err := s.buscarAliquotaPadrao(ctx, catalogo.TributoIBSMun, 0, t.municipio, data)
		if err != nil {
			return regime.Resultado{}, err
		}
		aliquotasCBS[i] = cbs
		aliquotasUF[i] = uf
		aliquotasMun[i] = mun
	}

	ratear := func(aliquotas []tributo.Decimal) ([]*TributoPedagioSaida, error) {
		exatas := make([]tributo.Decimal, len(trechos))
		for i := range trechos {
			parcela, err := base.Multiplicar(aliquotas[i]).Multiplicar(trechos[i].extensao).DividirContexto(extensaoTotal, 34)
			if err != nil {
				return nil, erroInterno("falha no rateio do pedágio")
			}
			exatas[i] = parcela
		}
		parcelas, err := tributo.RatearValorFiscal(exatas)
		if err != nil {
			return nil, erroInterno("falha no rateio do pedágio")
		}
		saida := make([]*TributoPedagioSaida, len(trechos))
		for i := range trechos {
			efetivaExata, err := aliquotas[i].Multiplicar(trechos[i].extensao).DividirContexto(extensaoTotal, 34)
			if err != nil {
				return nil, erroInterno("falha no cálculo da alíquota efetiva")
			}
			efetivaPct := publicarAliquota(efetivaExata)
			saida[i] = &TributoPedagioSaida{
				Aliquota:         NumeroJSON(fmtAliquota(fracaoParaPct(aliquotas[i]))),
				AliquotaEfetiva:  NumeroJSON(fmtAliquota(fracaoParaPct(efetivaPct))),
				TributoCalculado: NumeroJSON(fmtMoeda(parcelas[i])),
			}
		}
		return saida, nil
	}

	cbs, err := ratear(aliquotasCBS)
	if err != nil {
		return regime.Resultado{}, err
	}
	uf, err := ratear(aliquotasUF)
	if err != nil {
		return regime.Resultado{}, err
	}
	mun, err := ratear(aliquotasMun)
	if err != nil {
		return regime.Resultado{}, err
	}

	saidaTrechos := make([]TrechoPedagioSaida, len(trechos))
	totalCBS, totalUF, totalMun := decZero(), decZero(), decZero()
	for i, t := range trechos {
		saidaTrechos[i] = TrechoPedagioSaida{
			Numero:         t.numero,
			Municipio:      t.municipio,
			UF:             t.uf,
			BaseCalculo:    NumeroJSON(fmtMoeda(base)),
			ExtensaoTrecho: NumeroJSON(fmtQuantidade(t.extensao)),
			CBS:            cbs[i],
			IBSEstadual:    uf[i],
			IBSMunicipal:   mun[i],
		}
		totalCBS = totalCBS.Somar(decTextoOuZero(string(cbs[i].TributoCalculado)))
		totalUF = totalUF.Somar(decTextoOuZero(string(uf[i].TributoCalculado)))
		totalMun = totalMun.Somar(decTextoOuZero(string(mun[i].TributoCalculado)))
	}
	total := func(v tributo.Decimal) TributoTotalPedagioSaida {
		valor := fmtMoeda(v)
		return TributoTotalPedagioSaida{
			BaseCalculo: fmtMoeda(base), ValorApurado: valor, ValorDevido: valor, ValorTributo: valor,
		}
	}
	saida := PedagioSaida{
		DataHoraEmissao:   in.DataHoraEmissao,
		MunicipioOrigem:   *in.CodigoMunicipioOrigem,
		UFMunicipioOrigem: strings.ToUpper(strings.TrimSpace(in.UFMunicipioOrigem)),
		CST:               in.CST,
		CClassTrib:        in.CClassTrib,
		BaseCalculo:       NumeroJSON(fmtMoeda(base)),
		ExtensaoTotal:     NumeroJSON(fmtQuantidade(extensaoTotal)),
		Trechos:           saidaTrechos,
		Total: TotalPedagioSaida{
			CBSTotal: total(totalCBS), IBSEstadualTotal: total(totalUF), IBSMunicipalTotal: total(totalMun),
		},
	}
	return resultadoJSON(http.StatusOK, saida)
}

func (s *Servico) validarMunicipioPedagio(ctx context.Context, codigo *int64, ufSigla string) (catalogo.MunicipioRegular, error) {
	m, err := s.Catalogo.ConsultarMunicipioRegular(ctx, *codigo)
	if err != nil {
		return catalogo.MunicipioRegular{}, novoErro("REG-019", "", fmt.Sprintf("Município de código %d não encontrado.", *codigo))
	}
	if !strings.EqualFold(strings.TrimSpace(ufSigla), m.UFSigla) {
		return catalogo.MunicipioRegular{}, novoErro("REG-018", "", fmt.Sprintf("Município de código %d não pertence à UF de sigla %s", m.Codigo, strings.ToUpper(strings.TrimSpace(ufSigla))))
	}
	return m, nil
}
