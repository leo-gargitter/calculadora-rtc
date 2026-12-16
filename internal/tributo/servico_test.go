package tributo

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
)

var (
	catalogoTeste *catalogo.Catalogo
	dirTeste      string
	relogioTeste  = RelogioFixo{Momento: time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)}
)

func TestMain(m *testing.M) {
	var err error
	dirTeste, err = os.MkdirTemp("", "tributo-teste-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, "criar diretório de teste:", err)
		os.Exit(1)
	}
	catalogoTeste, err = catalogo.AbrirComOpcoes(context.Background(), catalogo.Opcoes{DirCache: dirTeste})
	if err != nil {
		fmt.Fprintln(os.Stderr, "abrir catálogo de teste:", err)
		os.RemoveAll(dirTeste)
		os.Exit(1)
	}
	codigo := m.Run()
	_ = catalogoTeste.Close()
	_ = os.RemoveAll(dirTeste)
	os.Exit(codigo)
}

func servicoTeste(t *testing.T) *Servico {
	t.Helper()
	s, err := NovoServico(catalogoTeste, relogioTeste)
	if err != nil {
		t.Fatalf("NovoServico: %v", err)
	}
	return s
}

func competenciaOuFalha(t *testing.T, valor string) *Competencia {
	t.Helper()
	c, err := ParseCompetencia(valor)
	if err != nil {
		t.Fatalf("ParseCompetencia(%q): %v", valor, err)
	}
	return &c
}

func TestTributoBasico(t *testing.T) {
	if CBS.ID() != catalogo.TributoCBS || CBS.Sigla() != "CBS" || CBS.Nome() == "" {
		t.Fatalf("CBS inesperado: id=%d sigla=%q nome=%q", CBS.ID(), CBS.Sigla(), CBS.Nome())
	}
	if IS.ID() != catalogo.TributoIS || IBSUF.ID() != catalogo.TributoIBSUF || IBSMun.ID() != catalogo.TributoIBSMun {
		t.Fatalf("ids oficiais inesperados: IS=%d IBSUF=%d IBSMun=%d", IS.ID(), IBSUF.ID(), IBSMun.ID())
	}
	for entrada, esperado := range map[string]Tributo{
		"cbs": CBS, "IS": IS, "ibs_uf": IBSUF, "IBSMUN": IBSMun, "ibs-municipal": IBSMun,
	} {
		got, err := ParseTributo(entrada)
		if err != nil || got != esperado {
			t.Errorf("ParseTributo(%q) = %v, err=%v", entrada, got, err)
		}
	}
	if _, err := ParseTributo("ISS"); !errors.Is(err, ErrTributoInvalido) {
		t.Fatalf("tributo desconhecido: erro = %v", err)
	}
	if err := Tributo("").Validar(); !errors.Is(err, ErrTributoInvalido) {
		t.Fatalf("tributo vazio: erro = %v", err)
	}
	if got, err := TributoDeCatalogo(catalogo.TributoIBSUF, ""); err != nil || got != IBSUF {
		t.Fatalf("TributoDeCatalogo por id = %v, err=%v", got, err)
	}
}

func TestAliquotasCBSIBSIS(t *testing.T) {
	ctx := context.Background()
	s := servicoTeste(t)
	comp2026 := competenciaOuFalha(t, "2026-06")
	comp2027 := competenciaOuFalha(t, "2027-03")

	cbs, err := s.AliquotaCBS(ctx, comp2026)
	if err != nil {
		t.Fatalf("AliquotaCBS: %v", err)
	}
	if got := cbs.Formatar(); got != "0.90" || !cbs.Percentual.Igual(deveParse(t, "0.9")) {
		t.Fatalf("CBS 2026 = %s (%s)", got, cbs.Percentual.String())
	}
	ibsUF, err := s.AliquotaIBSUF(ctx, 35, comp2026)
	if err != nil {
		t.Fatalf("AliquotaIBSUF: %v", err)
	}
	if got := ibsUF.Formatar(); got != "0.10" {
		t.Fatalf("IBSUF 2026 = %s", got)
	}
	ibsMun, err := s.AliquotaIBSMun(ctx, 35, 3550308, comp2026)
	if err != nil {
		t.Fatalf("AliquotaIBSMun: %v", err)
	}
	if got := ibsMun.Formatar(); got != "0.00" {
		t.Fatalf("IBSMun 2026 = %s", got)
	}

	if cbsAtual, err := s.AliquotaCBS(ctx, nil); err != nil || !cbsAtual.Percentual.Igual(cbs.Percentual) {
		t.Fatalf("CBS pela competência do relógio = %v, err=%v", cbsAtual.Percentual.String(), err)
	}
	if _, err := s.AliquotaReferencia(ctx, CBS, comp2027); !errors.Is(err, ErrAliquotaNaoEncontrada) {
		t.Fatalf("CBS 2027 sem referência: erro = %v", err)
	}
	if _, err := s.AliquotaReferencia(ctx, CBS, comp2027); !errors.Is(err, catalogo.ErrNaoEncontrado) {
		t.Fatalf("erro do catálogo não preservado: %v", err)
	}

	cbsAdValorem, err := s.AliquotaAdValoremClassificacao(ctx, CBS, 5, comp2026)
	if err != nil {
		t.Fatalf("ad valorem CBS/classificação 5: %v", err)
	}
	if got := cbsAdValorem.Formatar(); got != "0.90" {
		t.Fatalf("ad valorem CBS/5 = %s", got)
	}
	if _, err := s.AliquotaAdValoremProduto(ctx, IS, "87032100", comp2027); !errors.Is(err, ErrAliquotaNaoEncontrada) {
		t.Fatalf("IS sem valor ad valorem deveria falhar: %v", err)
	}
	if _, err := s.AliquotaIS(ctx, 139, comp2027); !errors.Is(err, ErrAliquotaNaoEncontrada) {
		t.Fatalf("IS 139 sem valor ad valorem deveria falhar: %v", err)
	}
	zero := Competencia{}
	if _, err := s.AliquotaReferencia(ctx, CBS, &zero); !errors.Is(err, ErrCompetenciaInvalida) {
		t.Fatalf("competência inválida: erro = %v", err)
	}
}

func TestReducoesDoCatalogo(t *testing.T) {
	ctx := context.Background()
	s := servicoTeste(t)
	comp2026 := competenciaOuFalha(t, "2026-06")

	todas, err := s.ReducoesClassificacao(ctx, 7, comp2026)
	if err != nil {
		t.Fatalf("ReducoesClassificacao: %v", err)
	}
	if len(todas) != 3 {
		t.Fatalf("reduções da classificação 7 = %d, esperado 3", len(todas))
	}
	cbs, err := s.ReducaoClassificacao(ctx, 7, CBS, comp2026)
	if err != nil {
		t.Fatalf("ReducaoClassificacao CBS: %v", err)
	}
	if cbs.Percentual.String() != "60.0" {
		t.Fatalf("redução CBS = %s", cbs.Percentual.String())
	}
	if got := cbs.Formatar(); got != "60.00" {
		t.Fatalf("formatação redução = %s", got)
	}

	trinta, err := s.ReducaoClassificacao(ctx, 11, IBSUF, comp2026)
	if err != nil || trinta.Percentual.String() != "30.0" {
		t.Fatalf("redução 30%% = %s, err=%v", trinta.Percentual.String(), err)
	}
	cem, err := s.ReducaoClassificacao(ctx, 12, IBSMun, comp2026)
	if err != nil || !cem.Percentual.Igual(deveParse(t, "100")) {
		t.Fatalf("redução 100%% = %s, err=%v", cem.Percentual.String(), err)
	}
	if _, err := s.ReducaoClassificacao(ctx, 7, IS, comp2026); !errors.Is(err, ErrReducaoNaoEncontrada) {
		t.Fatalf("IS sem redução: erro = %v", err)
	}
	if _, err := s.ReducoesClassificacao(ctx, 0, comp2026); !errors.Is(err, ErrReducaoInvalida) {
		t.Fatalf("classificação inválida: erro = %v", err)
	}
}

func TestAliquotaEfetivaEValor(t *testing.T) {
	ctx := context.Background()
	s := servicoTeste(t)
	comp2026 := competenciaOuFalha(t, "2026-06")

	cbs, err := s.AliquotaCBS(ctx, comp2026)
	if err != nil {
		t.Fatalf("AliquotaCBS: %v", err)
	}
	valor, err := cbs.ValorSobreBase(deveParse(t, "25.00"))
	if err != nil {
		t.Fatalf("ValorSobreBase: %v", err)
	}
	if got := valor.String(); got != "0.22" {
		t.Fatalf("CBS sobre 25,00 = %s, esperado 0.22", got)
	}

	nominal, err := NovaAliquota(deveParse(t, "8.8123"))
	if err != nil {
		t.Fatalf("NovaAliquota: %v", err)
	}
	reducao, err := s.ReducaoClassificacao(ctx, 7, CBS, comp2026)
	if err != nil {
		t.Fatalf("ReducaoClassificacao: %v", err)
	}
	efetiva := nominal.ComReducao(&reducao)
	if got := efetiva.Formatar(); got != "3.5249" {
		t.Fatalf("alíquota efetiva = %s, esperado 3.5249", got)
	}
	valorGrande, err := efetiva.ValorSobreBase(deveParse(t, "1000000.00"))
	if err != nil {
		t.Fatalf("ValorSobreBase grande: %v", err)
	}
	if got := valorGrande.String(); got != "35249.00" {
		t.Fatalf("valor CBS sobre 1.000.000,00 = %s", got)
	}
	if got := nominal.ComReducao(nil).Publicada().String(); got != "8.8123" {
		t.Fatalf("sem redução = %s", got)
	}
	cem, _ := s.ReducaoClassificacao(ctx, 12, CBS, comp2026)
	if !nominal.ComReducao(&cem).Percentual.Igual(deveParse(t, "0")) {
		t.Fatal("redução de 100% deveria zerar a alíquota")
	}

	negativa, _ := DeTexto("-1.00", 2)
	if _, err := NovaAliquota(negativa); !errors.Is(err, ErrAliquotaInvalida) {
		t.Fatalf("alíquota negativa: erro = %v", err)
	}
	maior, _ := DeTexto("1000.00", 2)
	if _, err := NovaAliquota(maior); !errors.Is(err, ErrAliquotaInvalida) {
		t.Fatalf("alíquota fora do TC 03/02: erro = %v", err)
	}
	arredondaParaMil, _ := DeTexto("999.99999", 5)
	if _, err := NovaAliquota(arredondaParaMil); !errors.Is(err, ErrAliquotaInvalida) {
		t.Fatalf("alíquota que arredonda para 1000.00: erro = %v", err)
	}
	metadeParaMil, _ := DeTexto("999.99995", 5)
	if _, err := NovaAliquota(metadeParaMil); !errors.Is(err, ErrAliquotaInvalida) {
		t.Fatalf("alíquota HALF_EVEN que arredonda para 1000.0000: erro = %v", err)
	}
	abaixoDoLimite, _ := DeTexto("999.99994", 5)
	if aliq, err := NovaAliquota(abaixoDoLimite); err != nil || aliq.Formatar() != "999.9999" {
		t.Fatalf("alíquota imediatamente abaixo do limite: %v, err=%v", aliq.Formatar(), err)
	}
	limite, _ := DeTexto("999.9999", 4)
	if aliq, err := NovaAliquota(limite); err != nil || aliq.Formatar() != "999.9999" {
		t.Fatalf("alíquota no limite TC 03/02: %v, err=%v", aliq.Formatar(), err)
	}
	if _, err := NovaReducao(negativa); !errors.Is(err, ErrReducaoInvalida) {
		t.Fatalf("redução negativa: erro = %v", err)
	}
	if _, err := NovaReducao(deveParse(t, "100.01")); !errors.Is(err, ErrReducaoInvalida) {
		t.Fatalf("redução > 100: erro = %v", err)
	}
}

func TestServicoInjetaRelogioNoCatalogo(t *testing.T) {
	fake := &catalogoFake{
		referencia: catalogo.AliquotaReferencia{TributoID: 2, TributoSigla: "CBS", Valor: "1.5"},
	}
	s, err := NovoServico(fake, RelogioFixo{Momento: time.Date(2027, 3, 15, 10, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("NovoServico: %v", err)
	}
	if _, err := s.AliquotaReferencia(context.Background(), CBS, nil); err != nil {
		t.Fatalf("AliquotaReferencia: %v", err)
	}
	if fake.ultimaData != "2027-03-01" {
		t.Fatalf("data injetada = %q, esperado 2027-03-01", fake.ultimaData)
	}
	comp := competenciaOuFalha(t, "2026-06")
	if _, err := s.AliquotaReferencia(context.Background(), CBS, comp); err != nil {
		t.Fatalf("AliquotaReferencia explícita: %v", err)
	}
	if fake.ultimaData != "2026-06-01" {
		t.Fatalf("data explícita = %q, esperado 2026-06-01", fake.ultimaData)
	}
}

func TestAliquotaPadraoComposicao(t *testing.T) {
	ctx := context.Background()
	comp := competenciaOuFalha(t, "2026-06")

	casos := []struct {
		nome     string
		proprio  *string
		forma    string
		esperado string
		erro     error
	}{
		{"acrescimo", ptr("0.5"), "ACRESCIMO", "1.50", nil},
		{"decrescimo", ptr("0.5"), "DECRESCIMO", "0.50", nil},
		{"substituicao", ptr("2.25"), "SUBSTITUICAO", "2.25", nil},
		{"sem_propria", nil, "", "1.00", nil},
		{"negativa", ptr("1.5"), "DECRESCIMO", "", ErrAliquotaInvalida},
		{"forma_desconhecida", ptr("0.5"), "MULTIPLICACAO", "", ErrAliquotaInvalida},
		{"forma_sem_propria", nil, "ACRESCIMO", "", ErrAliquotaInvalida},
		{"valor_negativo", ptr("-0.5"), "SUBSTITUICAO", "", ErrAliquotaInvalida},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			fake := &catalogoFake{
				padrao: catalogo.AliquotaPadrao{
					TributoID: 3, TributoSigla: "IBSUF",
					ValorReferencia: "1.00",
					ValorProprio:    caso.proprio,
					FormaAplicacao:  caso.forma,
				},
			}
			s, err := NovoServico(fake, relogioTeste)
			if err != nil {
				t.Fatalf("NovoServico: %v", err)
			}
			got, err := s.AliquotaPadrao(ctx, IBSUF, 35, 0, comp)
			if caso.erro != nil {
				if !errors.Is(err, caso.erro) {
					t.Fatalf("erro = %v, esperado %v", err, caso.erro)
				}
				return
			}
			if err != nil {
				t.Fatalf("AliquotaPadrao: %v", err)
			}
			if formatado := got.Formatar(); formatado != caso.esperado {
				t.Fatalf("alíquota = %s, esperado %s", formatado, caso.esperado)
			}
		})
	}
}

func TestValidacoesDeServicoEErros(t *testing.T) {
	if _, err := NovoServico(nil, relogioTeste); !errors.Is(err, ErrCatalogoIndisponivel) {
		t.Fatalf("catálogo nil: erro = %v", err)
	}
	if _, err := NovoServico(catalogoTeste, nil); !errors.Is(err, ErrRelogioObrigatorio) {
		t.Fatalf("relógio nil: erro = %v", err)
	}
	var s *Servico
	if _, err := s.AliquotaReferencia(context.Background(), CBS, nil); !errors.Is(err, ErrCatalogoIndisponivel) {
		t.Fatalf("serviço nil: erro = %v", err)
	}

	fake := &catalogoFake{errReferencia: catalogo.ErrNaoEncontrado}
	s, _ = NovoServico(fake, relogioTeste)
	if _, err := s.AliquotaReferencia(context.Background(), CBS, nil); !errors.Is(err, ErrAliquotaNaoEncontrada) || !errors.Is(err, catalogo.ErrNaoEncontrado) {
		t.Fatalf("erro de catálogo: %v", err)
	}
	fake = &catalogoFake{errReferencia: catalogo.ErrBaseIndisponivel}
	s, _ = NovoServico(fake, relogioTeste)
	if _, err := s.AliquotaReferencia(context.Background(), CBS, nil); !errors.Is(err, catalogo.ErrBaseIndisponivel) {
		t.Fatalf("erro de base: %v", err)
	}
	fake = &catalogoFake{valorReferencia: "abc"}
	s, _ = NovoServico(fake, relogioTeste)
	if _, err := s.AliquotaReferencia(context.Background(), CBS, nil); !errors.Is(err, ErrAliquotaInvalida) {
		t.Fatalf("valor inválido: %v", err)
	}
	fake = &catalogoFake{valorReferencia: "-1"}
	s, _ = NovoServico(fake, relogioTeste)
	if _, err := s.AliquotaReferencia(context.Background(), CBS, nil); !errors.Is(err, ErrAliquotaInvalida) {
		t.Fatalf("alíquota negativa: %v", err)
	}
	fake = &catalogoFake{adValorem: catalogo.AliquotaAdValorem{TributoID: 1}}
	s, _ = NovoServico(fake, relogioTeste)
	if _, err := s.AliquotaAdValoremClassificacao(context.Background(), IS, 1, nil); !errors.Is(err, ErrAliquotaNaoEncontrada) {
		t.Fatalf("ad valorem nil: %v", err)
	}
	if _, err := s.AliquotaPadrao(context.Background(), IBSUF, -1, 0, nil); !errors.Is(err, ErrAliquotaInvalida) {
		t.Fatalf("UF negativa: %v", err)
	}
	if _, err := s.AliquotaReferencia(context.Background(), Tributo("XYZ"), nil); !errors.Is(err, ErrTributoInvalido) {
		t.Fatalf("tributo inválido: %v", err)
	}
}

func TestPropriedadesReducaoEFormatacao(t *testing.T) {
	rnd := rand.New(rand.NewSource(20261117))
	padraoFormatado := regexp.MustCompile(`^[0-9]+\.[0-9]{2,4}$`)
	cem := deveParse(t, "100")
	for caso := 0; caso < 2000; caso++ {
		aliquotaBase, err := Parse(fmt.Sprintf("%d.%04d", rnd.Intn(10), rnd.Intn(10000)))
		if err != nil {
			t.Fatalf("parse alíquota: %v", err)
		}
		aliquota, err := NovaAliquota(aliquotaBase)
		if err != nil {
			t.Fatalf("NovaAliquota: %v", err)
		}
		reducaoBase, err := Parse(fmt.Sprintf("%d.%02d", rnd.Intn(100), rnd.Intn(100)))
		if err != nil {
			t.Fatalf("parse redução: %v", err)
		}
		if reducaoBase.Cmp(cem) > 0 {
			reducaoBase = cem
		}
		reducao, err := NovaReducao(reducaoBase)
		if err != nil {
			t.Fatalf("NovaReducao: %v", err)
		}

		efetiva := aliquota.ComReducao(&reducao)
		publicada := aliquota.Publicada()
		if efetiva.Percentual.Sinal() < 0 || efetiva.Percentual.Cmp(publicada) > 0 {
			t.Fatalf("alíquota efetiva %s fora do intervalo [0, %s]", efetiva.Percentual.String(), publicada.String())
		}
		um := mustDecimal(DeInteiro(1, 0))
		esperado := publicada.Multiplicar(um.Subtrair(reducao.Fracao())).ArredondarAliquotaPublicada()
		if !efetiva.Percentual.Igual(esperado) {
			t.Fatalf("alíquota efetiva %s, esperado %s", efetiva.Percentual.String(), esperado.String())
		}
		if efetiva.Percentual.Escala() != EscalaAliquotaPublicada {
			t.Fatalf("escala da alíquota efetiva = %d", efetiva.Percentual.Escala())
		}
		formatado := efetiva.Formatar()
		if !padraoFormatado.MatchString(formatado) {
			t.Fatalf("formato de alíquota inválido: %q", formatado)
		}
		reparsed, err := Parse(formatado)
		if err != nil || !reparsed.Igual(efetiva.Publicada()) {
			t.Fatalf("round-trip de alíquota: %s -> %s", efetiva.Percentual.String(), formatado)
		}
	}
}

type catalogoFake struct {
	ultimaData      string
	referencia      catalogo.AliquotaReferencia
	valorReferencia string
	errReferencia   error
	padrao          catalogo.AliquotaPadrao
	adValorem       catalogo.AliquotaAdValorem
}

func (f *catalogoFake) ConsultarAliquotaReferencia(_ context.Context, _ int64, data string) (catalogo.AliquotaReferencia, error) {
	f.ultimaData = data
	if f.errReferencia != nil {
		return catalogo.AliquotaReferencia{}, f.errReferencia
	}
	if f.valorReferencia != "" {
		return catalogo.AliquotaReferencia{TributoID: 2, TributoSigla: "CBS", Valor: f.valorReferencia}, nil
	}
	return f.referencia, nil
}

func (f *catalogoFake) ConsultarAliquotaPadrao(_ context.Context, _ int64, _, _ int64, data string) (catalogo.AliquotaPadrao, error) {
	f.ultimaData = data
	return f.padrao, nil
}

func (f *catalogoFake) ReducoesClassificacao(_ context.Context, _ int64, data string) ([]catalogo.Reducao, error) {
	f.ultimaData = data
	return nil, nil
}

func (f *catalogoFake) ConsultarAliquotaAdValoremPorClassificacao(_ context.Context, _ int64, _ int64, data string) (catalogo.AliquotaAdValorem, error) {
	f.ultimaData = data
	return f.adValorem, nil
}

func (f *catalogoFake) ConsultarAliquotaAdValoremProduto(_ context.Context, _ string, _ int64, data string) (catalogo.AliquotaAdValorem, error) {
	f.ultimaData = data
	return f.adValorem, nil
}

func (f *catalogoFake) ConsultarAliquotaAdValoremServico(_ context.Context, _ string, _ int64, _ int64, data string) (catalogo.AliquotaAdValorem, error) {
	f.ultimaData = data
	return f.adValorem, nil
}

func ptr(s string) *string {
	return &s
}
