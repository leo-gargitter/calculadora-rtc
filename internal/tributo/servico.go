package tributo

import (
	"context"
	"errors"
	"fmt"

	"github.com/leo-gargitter/calculadora-rtc/internal/catalogo"
)

// ConsultaCatalogo é a porta de leitura de alíquotas e reduções do catálogo.
// *catalogo.Catalogo satisfaz esta interface diretamente.
type ConsultaCatalogo interface {
	ConsultarAliquotaReferencia(ctx context.Context, tributoID int64, data string) (catalogo.AliquotaReferencia, error)
	ConsultarAliquotaPadrao(ctx context.Context, tributoID, ufCodigo, municipioCodigo int64, data string) (catalogo.AliquotaPadrao, error)
	ReducoesClassificacao(ctx context.Context, classificacaoID int64, data string) ([]catalogo.Reducao, error)
	ConsultarAliquotaAdValoremPorClassificacao(ctx context.Context, tributoID, classificacaoID int64, data string) (catalogo.AliquotaAdValorem, error)
	ConsultarAliquotaAdValoremProduto(ctx context.Context, ncm string, tributoID int64, data string) (catalogo.AliquotaAdValorem, error)
	ConsultarAliquotaAdValoremServico(ctx context.Context, nbs string, tributoID, classificacaoID int64, data string) (catalogo.AliquotaAdValorem, error)
}

// Aliquota é uma alíquota em pontos percentuais validada para publicação.
type Aliquota struct {
	Percentual Decimal
}

// NovaAliquota valida e cria uma alíquota. A validação do limite TC 03/02 é
// feita sobre o valor já arredondado para publicação (4 casas), de modo que um
// valor que arredonda para 1000.00 seja rejeitado.
func NovaAliquota(percentual Decimal) (Aliquota, error) {
	if percentual.Sinal() < 0 {
		return Aliquota{}, fmt.Errorf("%w: valor negativo %s", ErrAliquotaInvalida, percentual.String())
	}
	publicada := percentual.ArredondarAliquotaPublicada()
	if err := publicada.validarDigitosInteiros(MaxInteirosTC0302); err != nil {
		return Aliquota{}, fmt.Errorf("%w: %s", ErrAliquotaInvalida, percentual.String())
	}
	return Aliquota{Percentual: percentual}, nil
}

// Fracao retorna a alíquota como fração (pontos percentuais divididos por 100).
func (a Aliquota) Fracao() Decimal {
	return a.Percentual.PercentualParaFracao()
}

// Publicada retorna a alíquota arredondada uma vez para 4 casas (HALF_EVEN).
func (a Aliquota) Publicada() Decimal {
	return a.Percentual.ArredondarAliquotaPublicada()
}

// Formatar devolve a alíquota no formato TC 03/02 com 2 a 4 casas.
func (a Aliquota) Formatar() string {
	return a.Publicada().FormatarAliquota()
}

// ComReducao aplica o percentual de redução do catálogo à alíquota publicada.
// Redução de 100% zera a alíquota; nil devolve a alíquota publicada.
func (a Aliquota) ComReducao(reducao *Reducao) Aliquota {
	base := a.Publicada()
	if reducao == nil {
		return Aliquota{Percentual: base}
	}
	um := mustDecimal(DeInteiro(1, 0))
	redutor := um.Subtrair(reducao.Fracao())
	return Aliquota{Percentual: base.Multiplicar(redutor).ArredondarAliquotaPublicada()}
}

// ValorSobreBase aplica a alíquota publicada sobre a base já arredondada em
// TC 13/02, arredondando o resultado final uma vez em TC 13/02.
func (a Aliquota) ValorSobreBase(base Decimal) (Decimal, error) {
	basePublicada, err := base.ArredondarTC1302()
	if err != nil {
		return Decimal{}, err
	}
	return basePublicada.Multiplicar(a.Publicada().PercentualParaFracao()).ArredondarTC1302()
}

// Reducao é um percentual de redução em pontos percentuais (0 a 100).
type Reducao struct {
	Percentual Decimal
}

// NovaReducao valida e cria uma redução.
func NovaReducao(percentual Decimal) (Reducao, error) {
	if percentual.Sinal() < 0 {
		return Reducao{}, fmt.Errorf("%w: valor negativo %s", ErrReducaoInvalida, percentual.String())
	}
	cem := mustDecimal(DeInteiro(100, 0))
	if percentual.Cmp(cem) > 0 {
		return Reducao{}, fmt.Errorf("%w: %s fora do intervalo 0..100", ErrReducaoInvalida, percentual.String())
	}
	return Reducao{Percentual: percentual}, nil
}

// Fracao retorna a redução como fração.
func (r Reducao) Fracao() Decimal {
	return r.Percentual.PercentualParaFracao()
}

// Formatar devolve o percentual de redução no formato de alíquota.
func (r Reducao) Formatar() string {
	return r.Percentual.ArredondarAliquotaPublicada().FormatarAliquota()
}

// ReducaoTributo associa uma redução ao tributo a que se refere no catálogo.
type ReducaoTributo struct {
	Tributo Tributo
	Reducao Reducao
}

// Servico resolve alíquotas e reduções do catálogo usando a competência do
// relógio injetado (ou uma competência explícita).
type Servico struct {
	Catalogo ConsultaCatalogo
	Relogio  Relogio
}

// NovoServico cria o serviço com catálogo e relógio injetados.
func NovoServico(consulta ConsultaCatalogo, relogio Relogio) (*Servico, error) {
	if consulta == nil {
		return nil, ErrCatalogoIndisponivel
	}
	if relogio == nil {
		return nil, ErrRelogioObrigatorio
	}
	return &Servico{Catalogo: consulta, Relogio: relogio}, nil
}

func (s *Servico) validar() error {
	if s == nil || s.Catalogo == nil {
		return ErrCatalogoIndisponivel
	}
	if s.Relogio == nil {
		return ErrRelogioObrigatorio
	}
	return nil
}

func (s *Servico) dataReferencia(comp *Competencia) (string, error) {
	resolvedor := Resolvedor{Relogio: s.Relogio}
	return resolvedor.DataReferencia(comp)
}

func validarTributo(t Tributo) error {
	return t.Validar()
}

func validarCompetencia(comp *Competencia) error {
	if comp == nil {
		return nil
	}
	return comp.Validar()
}

// AliquotaReferencia obtém a alíquota de referência vigente do tributo.
func (s *Servico) AliquotaReferencia(ctx context.Context, tributo Tributo, comp *Competencia) (Aliquota, error) {
	if err := s.validar(); err != nil {
		return Aliquota{}, err
	}
	if err := validarTributo(tributo); err != nil {
		return Aliquota{}, err
	}
	if err := validarCompetencia(comp); err != nil {
		return Aliquota{}, err
	}
	data, err := s.dataReferencia(comp)
	if err != nil {
		return Aliquota{}, err
	}
	ref, err := s.Catalogo.ConsultarAliquotaReferencia(ctx, tributo.ID(), data)
	if err != nil {
		return Aliquota{}, erroAliquota(err, fmt.Sprintf("referência de %s em %s", tributo.Sigla(), data))
	}
	return parseAliquota(ref.Valor)
}

// AliquotaPadrao obtém a alíquota padrão do tributo para o ente, compondo a
// alíquota própria quando cadastrada.
func (s *Servico) AliquotaPadrao(ctx context.Context, tributo Tributo, ufCodigo, municipioCodigo int64, comp *Competencia) (Aliquota, error) {
	if err := s.validar(); err != nil {
		return Aliquota{}, err
	}
	if err := validarTributo(tributo); err != nil {
		return Aliquota{}, err
	}
	if ufCodigo < 0 || municipioCodigo < 0 {
		return Aliquota{}, fmt.Errorf("%w: códigos de UF/município não podem ser negativos", ErrAliquotaInvalida)
	}
	if err := validarCompetencia(comp); err != nil {
		return Aliquota{}, err
	}
	data, err := s.dataReferencia(comp)
	if err != nil {
		return Aliquota{}, err
	}
	padrao, err := s.Catalogo.ConsultarAliquotaPadrao(ctx, tributo.ID(), ufCodigo, municipioCodigo, data)
	if err != nil {
		return Aliquota{}, erroAliquota(err, fmt.Sprintf("padrão de %s em %s", tributo.Sigla(), data))
	}
	referencia, err := parseAliquota(padrao.ValorReferencia)
	if err != nil {
		return Aliquota{}, err
	}
	if padrao.ValorProprio == nil {
		if padrao.FormaAplicacao != "" {
			return Aliquota{}, fmt.Errorf("%w: forma de aplicação %q sem valor próprio", ErrAliquotaInvalida, padrao.FormaAplicacao)
		}
		return referencia, nil
	}
	propria, err := parseAliquota(*padrao.ValorProprio)
	if err != nil {
		return Aliquota{}, err
	}
	var aplicavel Decimal
	switch padrao.FormaAplicacao {
	case "ACRESCIMO":
		aplicavel = referencia.Percentual.Somar(propria.Percentual)
	case "DECRESCIMO":
		aplicavel = referencia.Percentual.Subtrair(propria.Percentual)
	case "SUBSTITUICAO":
		aplicavel = propria.Percentual
	default:
		return Aliquota{}, fmt.Errorf("%w: forma de aplicação %q não suportada", ErrAliquotaInvalida, padrao.FormaAplicacao)
	}
	return NovaAliquota(aplicavel)
}

// AliquotaCBS obtém a alíquota padrão da CBS.
func (s *Servico) AliquotaCBS(ctx context.Context, comp *Competencia) (Aliquota, error) {
	return s.AliquotaPadrao(ctx, CBS, 0, 0, comp)
}

// AliquotaIBSUF obtém a alíquota padrão da parcela estadual do IBS.
func (s *Servico) AliquotaIBSUF(ctx context.Context, ufCodigo int64, comp *Competencia) (Aliquota, error) {
	return s.AliquotaPadrao(ctx, IBSUF, ufCodigo, 0, comp)
}

// AliquotaIBSMun obtém a alíquota padrão da parcela municipal do IBS.
func (s *Servico) AliquotaIBSMun(ctx context.Context, ufCodigo, municipioCodigo int64, comp *Competencia) (Aliquota, error) {
	return s.AliquotaPadrao(ctx, IBSMun, ufCodigo, municipioCodigo, comp)
}

// AliquotaAdValoremClassificacao obtém a alíquota ad valorem de uma
// classificação tributária.
func (s *Servico) AliquotaAdValoremClassificacao(ctx context.Context, tributo Tributo, classificacaoID int64, comp *Competencia) (Aliquota, error) {
	if err := s.validar(); err != nil {
		return Aliquota{}, err
	}
	if err := validarTributo(tributo); err != nil {
		return Aliquota{}, err
	}
	if classificacaoID <= 0 {
		return Aliquota{}, fmt.Errorf("%w: classificação id deve ser positivo", ErrAliquotaInvalida)
	}
	if err := validarCompetencia(comp); err != nil {
		return Aliquota{}, err
	}
	data, err := s.dataReferencia(comp)
	if err != nil {
		return Aliquota{}, err
	}
	adValorem, err := s.Catalogo.ConsultarAliquotaAdValoremPorClassificacao(ctx, tributo.ID(), classificacaoID, data)
	if err != nil {
		return Aliquota{}, erroAliquota(err, fmt.Sprintf("ad valorem de %s/classificação %d em %s", tributo.Sigla(), classificacaoID, data))
	}
	return aliquotaAdValorem(adValorem, tributo, data)
}

// AliquotaAdValoremProduto obtém a alíquota ad valorem de um NCM.
func (s *Servico) AliquotaAdValoremProduto(ctx context.Context, tributo Tributo, ncm string, comp *Competencia) (Aliquota, error) {
	if err := s.validar(); err != nil {
		return Aliquota{}, err
	}
	if err := validarTributo(tributo); err != nil {
		return Aliquota{}, err
	}
	if err := validarCompetencia(comp); err != nil {
		return Aliquota{}, err
	}
	data, err := s.dataReferencia(comp)
	if err != nil {
		return Aliquota{}, err
	}
	adValorem, err := s.Catalogo.ConsultarAliquotaAdValoremProduto(ctx, ncm, tributo.ID(), data)
	if err != nil {
		return Aliquota{}, erroAliquota(err, fmt.Sprintf("ad valorem de %s/NCM %s em %s", tributo.Sigla(), ncm, data))
	}
	return aliquotaAdValorem(adValorem, tributo, data)
}

// AliquotaAdValoremServico obtém a alíquota ad valorem de um NBS.
func (s *Servico) AliquotaAdValoremServico(ctx context.Context, tributo Tributo, nbs string, classificacaoID int64, comp *Competencia) (Aliquota, error) {
	if err := s.validar(); err != nil {
		return Aliquota{}, err
	}
	if err := validarTributo(tributo); err != nil {
		return Aliquota{}, err
	}
	if classificacaoID < 0 {
		return Aliquota{}, fmt.Errorf("%w: classificação id não pode ser negativo", ErrAliquotaInvalida)
	}
	if err := validarCompetencia(comp); err != nil {
		return Aliquota{}, err
	}
	data, err := s.dataReferencia(comp)
	if err != nil {
		return Aliquota{}, err
	}
	adValorem, err := s.Catalogo.ConsultarAliquotaAdValoremServico(ctx, nbs, tributo.ID(), classificacaoID, data)
	if err != nil {
		return Aliquota{}, erroAliquota(err, fmt.Sprintf("ad valorem de %s/NBS %s em %s", tributo.Sigla(), nbs, data))
	}
	return aliquotaAdValorem(adValorem, tributo, data)
}

// AliquotaIS obtém a alíquota ad valorem do Imposto Seletivo para a
// classificação tributária.
func (s *Servico) AliquotaIS(ctx context.Context, classificacaoID int64, comp *Competencia) (Aliquota, error) {
	return s.AliquotaAdValoremClassificacao(ctx, IS, classificacaoID, comp)
}

// ReducoesClassificacao lista as reduções vigentes da classificação, já
// associadas aos tributos oficiais.
func (s *Servico) ReducoesClassificacao(ctx context.Context, classificacaoID int64, comp *Competencia) ([]ReducaoTributo, error) {
	if err := s.validar(); err != nil {
		return nil, err
	}
	if classificacaoID <= 0 {
		return nil, fmt.Errorf("%w: classificação id deve ser positivo", ErrReducaoInvalida)
	}
	if err := validarCompetencia(comp); err != nil {
		return nil, err
	}
	data, err := s.dataReferencia(comp)
	if err != nil {
		return nil, err
	}
	itens, err := s.Catalogo.ReducoesClassificacao(ctx, classificacaoID, data)
	if err != nil {
		return nil, erroReducao(err, fmt.Sprintf("classificação %d em %s", classificacaoID, data))
	}
	out := make([]ReducaoTributo, 0, len(itens))
	for _, item := range itens {
		percentual, err := Parse(item.Valor)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrReducaoInvalida, err)
		}
		reducao, err := NovaReducao(percentual)
		if err != nil {
			return nil, err
		}
		tributo, err := TributoDeCatalogo(item.TributoID, item.TributoSigla)
		if err != nil {
			return nil, err
		}
		out = append(out, ReducaoTributo{Tributo: tributo, Reducao: reducao})
	}
	return out, nil
}

// ReducaoClassificacao obtém a redução vigente da classificação para o
// tributo informado.
func (s *Servico) ReducaoClassificacao(ctx context.Context, classificacaoID int64, tributo Tributo, comp *Competencia) (Reducao, error) {
	if err := validarTributo(tributo); err != nil {
		return Reducao{}, err
	}
	itens, err := s.ReducoesClassificacao(ctx, classificacaoID, comp)
	if err != nil {
		return Reducao{}, err
	}
	for _, item := range itens {
		if item.Tributo == tributo {
			return item.Reducao, nil
		}
	}
	return Reducao{}, fmt.Errorf("%w: classificação %d, tributo %s", ErrReducaoNaoEncontrada, classificacaoID, tributo.Sigla())
}

func parseAliquota(valor string) (Aliquota, error) {
	d, err := Parse(valor)
	if err != nil {
		return Aliquota{}, fmt.Errorf("%w: %w", ErrAliquotaInvalida, err)
	}
	return NovaAliquota(d)
}

func aliquotaAdValorem(item catalogo.AliquotaAdValorem, tributo Tributo, data string) (Aliquota, error) {
	if item.Valor == nil {
		return Aliquota{}, fmt.Errorf("%w: %s sem valor ad valorem vigente em %s", ErrAliquotaNaoEncontrada, tributo.Sigla(), data)
	}
	return parseAliquota(*item.Valor)
}

func erroAliquota(err error, contexto string) error {
	if errors.Is(err, catalogo.ErrNaoEncontrado) {
		return fmt.Errorf("%w: %s: %w", ErrAliquotaNaoEncontrada, contexto, err)
	}
	return err
}

func erroReducao(err error, contexto string) error {
	if errors.Is(err, catalogo.ErrNaoEncontrado) {
		return fmt.Errorf("%w: %s: %w", ErrReducaoNaoEncontrada, contexto, err)
	}
	return err
}
