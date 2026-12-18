// Package catalogo lê o banco SQLite oficial da Calculadora de Tributos da
// Receita Federal do Brasil. O arquivo vai embutido no binário, é extraído para
// um cache local endereçado pelo hash e sempre aberto em modo somente leitura
// (mode=ro&immutable=1). Este pacote não escreve no banco nem usa relógio do
// sistema: toda consulta de vigência recebe a data de referência explicitamente.
package catalogo

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

const (
	// NomeArquivo é o nome do banco oficial embutido no binário.
	NomeArquivo = "calculadora-pro.db"

	// VersaoEsperada é a versão da base oficial suportada por este pacote.
	VersaoEsperada = "V0074"
	// VersaoFlywayEsperada é a versão correspondente no histórico do Flyway.
	VersaoFlywayEsperada = "0074"

	// HashSHA256Esperado é o SHA-256 do calculadora-pro.db oficial embutido.
	HashSHA256Esperado = "07fbf5e0c37a893fd5c80186ea0ffc3f76da3940ee24ae7bc286ca03e95f0c9f"

	// OrigemRepositorio é o repositório oficial de onde o banco foi copiado.
	OrigemRepositorio = "https://github.com/ReceitaFederal/calculadora-rtc-regime-regular"
	// OrigemCommit é o commit oficial de onde o banco foi copiado.
	OrigemCommit = "0d4b073da96db8d015e50736d1552bbc7623224e"
	// OrigemArquivo é o caminho do banco dentro do repositório oficial.
	OrigemArquivo = "calculadora/db/calculadora-pro.db"
	// OrigemLicenca é a licença do banco e do código original.
	OrigemLicenca = "MIT"

	origemEmbutido = "embutido"
	origemExterno  = "arquivo"
	fimAberto      = "9999-12-31"
)

//go:embed calculadora-pro.db
var bancoEmbutido []byte

var hashEmbutido = func() string {
	soma := sha256.Sum256(bancoEmbutido)
	return hex.EncodeToString(soma[:])
}()

var (
	// ErrBaseIndisponivel indica ausência, corrupção ou falha de leitura do
	// arquivo do catálogo.
	ErrBaseIndisponivel = errors.New("catálogo indisponível")
	// ErrSchemaIncompativel indica tabela ou coluna obrigatória ausente.
	ErrSchemaIncompativel = errors.New("schema do catálogo incompatível")
	// ErrVersaoIncompativel indica versão da base diferente da suportada.
	ErrVersaoIncompativel = errors.New("versão do catálogo incompatível")
	// ErrEntradaInvalida indica parâmetro de consulta fora do formato esperado.
	ErrEntradaInvalida = errors.New("entrada inválida")
	// ErrNaoEncontrado indica que não há registro vigente para a consulta.
	ErrNaoEncontrado = errors.New("registro não encontrado no catálogo")
)

// Origem descreve a procedência do banco embutido.
type Origem struct {
	Repositorio string
	Commit      string
	Arquivo     string
	Licenca     string
	SHA256      string
	Versao      string
}

// OrigemOficial devolve a procedência registrada do banco oficial.
func OrigemOficial() Origem {
	return Origem{
		Repositorio: OrigemRepositorio,
		Commit:      OrigemCommit,
		Arquivo:     OrigemArquivo,
		Licenca:     OrigemLicenca,
		SHA256:      HashSHA256Esperado,
		Versao:      VersaoEsperada,
	}
}

// HashEmbutido devolve o SHA-256 (hex) calculado sobre os bytes embutidos.
func HashEmbutido() string { return hashEmbutido }

// TamanhoEmbutido devolve o tamanho em bytes do banco embutido.
func TamanhoEmbutido() int { return len(bancoEmbutido) }

// Info descreve a base aberta.
type Info struct {
	Versao       string
	Data         string
	Descricao    string
	Origem       string
	SHA256       string
	Caminho      string
	VersaoFlyway string
}

// Opcoes controla a abertura do catálogo embutido.
type Opcoes struct {
	// DirCache é o diretório-base onde o banco embutido é extraído. Vazio usa
	// os.UserCacheDir()/calculadora-rtc/catalogo.
	DirCache string
}

// Catalogo é a conexão somente leitura com o banco oficial.
type Catalogo struct {
	db   *sql.DB
	info Info
}

// Abrir abre o banco oficial embutido usando o cache padrão do usuário.
func Abrir(ctx context.Context) (*Catalogo, error) {
	return AbrirComOpcoes(ctx, Opcoes{})
}

// AbrirComOpcoes abre o banco oficial embutido extraindo-o para o cache
// indicado (ou o cache padrão do usuário). A extração é atômica, idempotente e
// validada pelo SHA-256 do arquivo.
func AbrirComOpcoes(ctx context.Context, opts Opcoes) (*Catalogo, error) {
	if hashEmbutido != HashSHA256Esperado {
		return nil, fmt.Errorf("%w: hash do banco embutido %s difere do esperado %s",
			ErrBaseIndisponivel, hashEmbutido, HashSHA256Esperado)
	}
	dir := strings.TrimSpace(opts.DirCache)
	if dir == "" {
		base, err := os.UserCacheDir()
		if err != nil {
			return nil, fmt.Errorf("%w: não foi possível resolver o cache do usuário: %v", ErrBaseIndisponivel, err)
		}
		dir = filepath.Join(base, "calculadora-rtc", "catalogo")
	}
	caminho, err := extrairEmbutido(dir)
	if err != nil {
		return nil, err
	}
	return abrirCaminho(ctx, caminho, origemEmbutido, hashEmbutido)
}

// AbrirArquivo abre um banco já presente no disco, também em somente leitura
// imutável, validando schema e versão. Útil para desenvolvimento e testes; o
// fluxo normal usa Abrir/AbrirComOpcoes com o banco embutido.
func AbrirArquivo(ctx context.Context, caminho string) (*Catalogo, error) {
	if strings.TrimSpace(caminho) == "" {
		return nil, fmt.Errorf("%w: caminho vazio", ErrEntradaInvalida)
	}
	abs, err := filepath.Abs(caminho)
	if err != nil {
		return nil, fmt.Errorf("%w: não foi possível resolver %q: %v", ErrBaseIndisponivel, caminho, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("%w: arquivo %q: %v", ErrBaseIndisponivel, abs, err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%w: %q é um diretório, não um banco SQLite", ErrBaseIndisponivel, abs)
	}
	hash, err := hashArquivo(abs)
	if err != nil {
		return nil, fmt.Errorf("%w: falha ao ler %q: %v", ErrBaseIndisponivel, abs, err)
	}
	return abrirCaminho(ctx, abs, origemExterno, hash)
}

func extrairEmbutido(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("%w: falha ao criar diretório de cache %q: %v", ErrBaseIndisponivel, dir, err)
	}
	destino := filepath.Join(dir, "calculadora-pro-"+hashEmbutido[:12]+".db")
	if hash, err := hashArquivo(destino); err == nil && hash == hashEmbutido {
		return destino, nil
	}

	tmp, err := os.CreateTemp(dir, ".calculadora-pro-*.tmp")
	if err != nil {
		return "", fmt.Errorf("%w: falha ao criar arquivo temporário em %q: %v", ErrBaseIndisponivel, dir, err)
	}
	nomeTmp := tmp.Name()
	defer os.Remove(nomeTmp)

	if _, err := tmp.Write(bancoEmbutido); err != nil {
		tmp.Close()
		return "", fmt.Errorf("%w: falha ao extrair banco para %q: %v", ErrBaseIndisponivel, destino, err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return "", fmt.Errorf("%w: falha ao sincronizar banco extraído: %v", ErrBaseIndisponivel, err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("%w: falha ao fechar banco extraído: %v", ErrBaseIndisponivel, err)
	}
	if err := os.Chmod(nomeTmp, 0o644); err != nil {
		return "", fmt.Errorf("%w: falha ao ajustar permissão do banco extraído: %v", ErrBaseIndisponivel, err)
	}
	if err := os.Rename(nomeTmp, destino); err != nil {
		return "", fmt.Errorf("%w: falha ao publicar banco extraído em %q: %v", ErrBaseIndisponivel, destino, err)
	}
	return destino, nil
}

func dsnLeituraImutavel(abs string) string {
	return "file:" + filepath.ToSlash(abs) + "?mode=ro&immutable=1"
}

func abrirCaminho(ctx context.Context, abs, origem, hash string) (*Catalogo, error) {
	dsn := dsnLeituraImutavel(abs)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("%w: falha ao abrir SQLite de %q: %v", ErrBaseIndisponivel, abs, err)
	}
	conn.SetMaxOpenConns(4)

	cat := &Catalogo{
		db:   conn,
		info: Info{Caminho: abs, Origem: origem, SHA256: hash},
	}
	if err := conn.PingContext(ctx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("%w: falha ao ler %q: %v", ErrBaseIndisponivel, abs, err)
	}
	if err := cat.validarSchema(ctx); err != nil {
		conn.Close()
		return nil, err
	}
	if err := cat.carregarVersao(ctx); err != nil {
		conn.Close()
		return nil, err
	}
	return cat, nil
}

func hashArquivo(caminho string) (string, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Close encerra a conexão com o banco.
func (c *Catalogo) Close() error {
	if c == nil || c.db == nil {
		return nil
	}
	return c.db.Close()
}

// Info devolve os metadados da base aberta.
func (c *Catalogo) Info() Info {
	if c == nil {
		return Info{}
	}
	return c.info
}

// Versao devolve a versão da base aberta.
func (c *Catalogo) Versao() string {
	if c == nil {
		return ""
	}
	return c.info.Versao
}

// Caminho devolve o caminho absoluto do arquivo aberto.
func (c *Catalogo) Caminho() string {
	if c == nil {
		return ""
	}
	return c.info.Caminho
}

func (c *Catalogo) validarPronto() error {
	if c == nil || c.db == nil {
		return fmt.Errorf("%w: catálogo não está aberto", ErrBaseIndisponivel)
	}
	return nil
}

var tabelasObrigatorias = []string{
	"AJUSTE",
	"ALIQUOTA_AD_REM",
	"ALIQUOTA_AD_REM_PRODUTO",
	"ALIQUOTA_AD_REM_SERVICO",
	"ALIQUOTA_AD_VALOREM",
	"ALIQUOTA_AD_VALOREM_PRODUTO",
	"ALIQUOTA_AD_VALOREM_SERVICO",
	"ALIQUOTA_PADRAO",
	"ALIQUOTA_REFERENCIA",
	"ANEXO",
	"APROPRIACAO_CREDITO_ADQUIRENTE",
	"ATIVIDADE_SIMPLES_NACIONAL",
	"ATOR",
	"ATOR_CLASSIFICACAO",
	"ATOR_CLASSIFICACAO_FUNDAMENTACAO",
	"CLASSIFICACAO_TRIBUTARIA",
	"CLASSIF_NBS_INDOP_LC",
	"ENQUADRAMENTO_REGIME_SIMPLES_NACIONAL",
	"EXCECAO_AD_REM_PRODUTO",
	"EXCECAO_AD_REM_SERVICO",
	"EXCECAO_AD_VALOREM_PRODUTO",
	"EXCECAO_AD_VALOREM_SERVICO",
	"EXCECAO_NBS_APLICAVEL",
	"EXCECAO_NCM_APLICAVEL",
	"FUNDAMENTACAO_CLASSIFICACAO",
	"FUNDAMENTACAO_LEGAL",
	"GRUPO_ATOR",
	"GRUPO_DFE",
	"INDICADOR_OPERACAO_IBS_CBS",
	"LISTA_SERVICOS_LC_116",
	"MUNICIPIO",
	"NBS",
	"NBS_APLICAVEL",
	"NCM",
	"NCM_APLICAVEL",
	"PERCENTUAL_REDUCAO",
	"REDUTOR",
	"REDUTOR_COMPRA_GOVERNAMENTAL",
	"REGIME_APURACAO_SIMPLES_NACIONAL",
	"SITUACAO_ISS_PAR_ALIQUOTA_SIMPLES_NACIONAL",
	"SITUACAO_TRIBUTARIA",
	"TIPO_DFE",
	"TIPO_DFE_ATIVIDADE_SIMPLES_NACIONAL",
	"TIPO_DFE_CALCULO_SIMPLES_NACIONAL",
	"TIPO_DFE_CLASSIFICACAO",
	"TIPO_RECEITA_BRUTA_SIMPLES_NACIONAL",
	"TOMADOR_ESPECIFICO",
	"TRANSFERENCIA_CBS_ENTE_GOV",
	"TRANSICAO_ALIQUOTA_COMPRA_GOV_SIMPLES_NACIONAL",
	"TRATAMENTO_CLASSIFICACAO",
	"TRATAMENTO_TRIBUTARIO",
	"TRIBUTO",
	"TRIBUTO_SITUACAO_TRIBUTARIA",
	"UF",
	"UNIDADE_MEDIDA",
	"VERSAO_BASE_DADO",
	"flyway_schema_history",
}

var colunasObrigatorias = map[string][]string{
	"VERSAO_BASE_DADO":      {"VRBD_ID", "VRBD_DATA", "VRBD_DESCRICAO", "VRBD_VERSAO_BASE_DADO"},
	"flyway_schema_history": {"installed_rank", "version", "success"},
	"CLASSIFICACAO_TRIBUTARIA": {
		"CLTR_ID", "CLTR_CD", "CLTR_DESCRICAO", "CLTR_MEMORIA_CALCULO", "CLTR_SITR_ID",
		"CLTR_TIPO_ALIQUOTA", "CLTR_NOMENCLATURA", "CLTR_INICIO_VIGENCIA", "CLTR_FIM_VIGENCIA",
		"CLTR_ANEXO", "CLTR_DATA_ATUALIZACAO", "CLTR_IN_APROPRIACAO_CREDITOS_ADQUIRENTES_CBS",
		"CLTR_IN_APROPRIACAO_CREDITOS_ADQUIRENTES_IBS", "CLTR_IN_CREDITO_PRESUMIDO_FORNECEDOR",
		"CLTR_IN_CREDITO_PRESUMIDO_ADQUIRENTE", "CLTR_CREDITO_OPERACAO_ANTECEDENTE", "CLTR_TPRBSN",
	},
	"SITUACAO_TRIBUTARIA": {
		"SITR_ID", "SITR_CD", "SITR_DESCRICAO", "SITR_INICIO_VIGENCIA", "SITR_FIM_VIGENCIA",
		"SITR_IND_GIBSCBS", "SITR_IND_GIBSCBSMONO", "SITR_IND_GRED", "SITR_IND_GDIF",
		"SITR_IND_GTRANSFCRED", "SITR_IND_GCREDPRESIBSZFM", "SITR_IND_GAJUSTECOMPET",
	},
	"TRATAMENTO_CLASSIFICACAO": {"TRCL_ID", "TRCL_CLTR_ID", "TRCL_TRTR_ID", "TRCL_INICIO_VIGENCIA", "TRCL_FIM_VIGENCIA"},
	"TRATAMENTO_TRIBUTARIO": {
		"TRTR_ID", "TRTR_DESCRICAO", "TRTR_IN_INCOMPATIVEL_COM_SUSPENSAO",
		"TRTR_IN_EXIGE_GRUPO_DESONERACAO", "TRTR_IN_POSSUI_PERCENTUAL_REDUCAO",
		"TRTR_INICIO_VIGENCIA", "TRTR_FIM_VIGENCIA",
	},
	"TRIBUTO":                     {"TBTO_ID", "TBTO_NOME", "TBTO_SIGLA", "TBTO_ENTE_FEDERATIVO", "TBTO_INICIO_VIGENCIA", "TBTO_FIM_VIGENCIA"},
	"TRIBUTO_SITUACAO_TRIBUTARIA": {"TRST_ID", "TRST_SITR_ID", "TRST_TBTO_ID", "TRST_INICIO_VIGENCIA", "TRST_FIM_VIGENCIA"},
	"NCM":                         {"NCM_CD", "NCM_DESCRICAO", "NCM_INICIO_VIGENCIA", "NCM_FIM_VIGENCIA"},
	"NCM_APLICAVEL":               {"NCMA_ID", "NCMA_NCM_CD", "NCMA_CLTR_ID", "NCMA_ANXO_ID", "NCMA_INICIO_VIGENCIA", "NCMA_FIM_VIGENCIA"},
	"EXCECAO_NCM_APLICAVEL":       {"ENCM_ID", "ENCM_NCM_CD", "ENCM_NCMA_ID", "ENCM_INICIO_VIGENCIA", "ENCM_FIM_VIGENCIA"},
	"NBS":                         {"NBS_CD", "NBS_DESCRICAO", "NBS_LC_116", "NBS_INICIO_VIGENCIA", "NBS_FIM_VIGENCIA"},
	"NBS_APLICAVEL":               {"NBSA_ID", "NBSA_NBS_CD", "NBSA_CLTR_ID", "NBSA_ANXO_ID", "NBSA_INICIO_VIGENCIA", "NBSA_FIM_VIGENCIA"},
	"EXCECAO_NBS_APLICAVEL":       {"ENBS_ID", "ENBS_NBS_CD", "ENBS_NBSA_ID", "ENBS_INICIO_VIGENCIA", "ENBS_FIM_VIGENCIA"},
	"ALIQUOTA_REFERENCIA":         {"ALRE_ID", "ALRE_VALOR", "ALRE_INICIO_VIGENCIA", "ALRE_FIM_VIGENCIA", "ALRE_TBTO_ID"},
	"ALIQUOTA_PADRAO": {
		"ALPA_ID", "ALPA_VALOR", "ALPA_MUNI_CD", "ALPA_UF_CD", "ALPA_ALRE_ID",
		"ALPA_FORMA_APLICACAO", "ALPA_INICIO_VIGENCIA", "ALPA_FIM_VIGENCIA",
	},
	"ALIQUOTA_AD_VALOREM":         {"AADV_ID", "AADV_VALOR", "AADV_TBTO_ID", "AADV_INICIO_VIGENCIA", "AADV_FIM_VIGENCIA", "AADV_CLTR_ID"},
	"ALIQUOTA_AD_VALOREM_PRODUTO": {"AAVP_ID", "AAVP_NCM_CD", "AAVP_AADV_ID", "AAVP_INICIO_VIGENCIA", "AAVP_FIM_VIGENCIA"},
	"ALIQUOTA_AD_VALOREM_SERVICO": {"AAVS_ID", "AAVS_NBS_CD", "AAVS_AADV_ID", "AAVS_INICIO_VIGENCIA", "AAVS_FIM_VIGENCIA"},
	"EXCECAO_AD_VALOREM_PRODUTO":  {"EAVP_ID", "EAVP_NCM_CD", "EAVP_AAVP_ID", "EAVP_INICIO_VIGENCIA", "EAVP_FIM_VIGENCIA"},
	"EXCECAO_AD_VALOREM_SERVICO":  {"EAVS_ID", "EAVS_NBS_CD", "EAVS_AAVS_ID", "EAVS_INICIO_VIGENCIA", "EAVS_FIM_VIGENCIA"},
	"ALIQUOTA_AD_REM":             {"AARE_ID", "AARE_VALOR", "AARE_UNMD_ID", "AARE_TBTO_ID", "AARE_INICIO_VIGENCIA", "AARE_FIM_VIGENCIA"},
	"ALIQUOTA_AD_REM_PRODUTO":     {"AARP_ID", "AARP_NCM_CD", "AARP_AARE_ID", "AARP_INICIO_VIGENCIA", "AARP_FIM_VIGENCIA"},
	"EXCECAO_AD_REM_PRODUTO":      {"EARP_ID", "EARP_NCM_CD", "EARP_AARP_ID", "EARP_INICIO_VIGENCIA", "EARP_FIM_VIGENCIA"},
	"UNIDADE_MEDIDA":              {"UNMD_ID", "UNMD_SIGLA", "UNMD_NOME", "UNMD_DESCRICAO", "UNMD_INICIO_VIGENCIA", "UNMD_FIM_VIGENCIA"},
	"PERCENTUAL_REDUCAO":          {"PERE_ID", "PERE_CLTR_ID", "PERE_TBTO_ID", "PERE_VALOR", "PERE_INICIO_VIGENCIA", "PERE_FIM_VIGENCIA"},
	"UF":                          {"UF_CD", "UF_NOME", "UF_SIGLA"},
	"MUNICIPIO":                   {"MUNI_CD", "MUNI_UF_CD", "MUNI_NOME", "MUNI_INICIO_VIGENCIA", "MUNI_FIM_VIGENCIA"},
	"TIPO_DFE": {
		"TPDF_ID", "TPDF_SIGLA", "TPDF_DESCRICAO", "TPDF_INICIO_VIGENCIA", "TPDF_FIM_VIGENCIA",
		"TPDF_GRDF_ID", "TPDF_TIPO", "TPDF_B_PERMITE_NCM_ZERO", "TPDF_B_POSSUI_TRATAMENTO_CALCULADORA",
	},
	"INDICADOR_OPERACAO_IBS_CBS": {
		"IOIC_ID", "IOIC_CD", "IOIC_LOCAL_INCIDENCIA", "IOIC_INICIO_VIGENCIA", "IOIC_FIM_VIGENCIA",
		"IOIC_TIPO_OPERACAO", "IOIC_CD_LOCAL_INCIDENCIA", "IOIC_CD_LOCAL_FORNECIMENTO_DFE",
	},
	"LISTA_SERVICOS_LC_116": {"LSLC_CD", "LSLC_DESCRICAO", "LSLC_INICIO_VIGENCIA", "LSLC_FIM_VIGENCIA"},
	"ATIVIDADE_SIMPLES_NACIONAL": {
		"ATSN_ID", "ATSN_ORDEM", "ATSN_DESCRICAO", "ATSN_ANEXO_SEM_FATOR_R", "ATSN_ANEXO_COM_FATOR_R",
		"ATSN_ROTULO", "ATSN_ROTULO_CURTO", "ATSN_CATIVSN", "ATSN_IN_NAO_TRIBUTAVEL",
		"ATSN_INICIO_VIGENCIA", "ATSN_FIM_VIGENCIA", "ATSN_IN_ISS_NO_SIMPLES", "ATSN_IN_ADMITE_BENEFICIO_MUNICIPAL",
	},
}

func (c *Catalogo) validarSchema(ctx context.Context) error {
	rows, err := c.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		return fmt.Errorf("%w: falha ao listar tabelas: %v", ErrBaseIndisponivel, err)
	}
	defer rows.Close()

	existentes := make(map[string]bool)
	for rows.Next() {
		var nome string
		if err := rows.Scan(&nome); err != nil {
			return fmt.Errorf("%w: falha ao ler sqlite_master: %v", ErrBaseIndisponivel, err)
		}
		existentes[strings.ToUpper(nome)] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%w: falha ao percorrer sqlite_master: %v", ErrBaseIndisponivel, err)
	}

	var faltando []string
	for _, tabela := range tabelasObrigatorias {
		if !existentes[strings.ToUpper(tabela)] {
			faltando = append(faltando, tabela)
		}
	}
	if len(faltando) > 0 {
		return fmt.Errorf("%w: tabelas ausentes: %s", ErrSchemaIncompativel, strings.Join(faltando, ", "))
	}

	for tabela, esperadas := range colunasObrigatorias {
		if err := c.validarColunas(ctx, tabela, esperadas); err != nil {
			return err
		}
	}
	return nil
}

func (c *Catalogo) validarColunas(ctx context.Context, tabela string, esperadas []string) error {
	segura := strings.ReplaceAll(tabela, `"`, `""`)
	rows, err := c.db.QueryContext(ctx, `PRAGMA table_info("`+segura+`")`)
	if err != nil {
		return fmt.Errorf("%w: falha ao ler colunas de %s: %v", ErrBaseIndisponivel, tabela, err)
	}
	defer rows.Close()

	existentes := make(map[string]bool)
	for rows.Next() {
		var cid int
		var nome, tipo string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &nome, &tipo, &notNull, &dflt, &pk); err != nil {
			return fmt.Errorf("%w: falha ao ler coluna de %s: %v", ErrBaseIndisponivel, tabela, err)
		}
		existentes[strings.ToUpper(nome)] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%w: falha ao percorrer colunas de %s: %v", ErrBaseIndisponivel, tabela, err)
	}

	var faltando []string
	for _, coluna := range esperadas {
		if !existentes[strings.ToUpper(coluna)] {
			faltando = append(faltando, coluna)
		}
	}
	if len(faltando) > 0 {
		return fmt.Errorf("%w: tabela %s sem colunas: %s",
			ErrSchemaIncompativel, tabela, strings.Join(faltando, ", "))
	}
	return nil
}

func (c *Catalogo) carregarVersao(ctx context.Context) error {
	var versao, data, descricao string
	err := c.db.QueryRowContext(ctx, `
		SELECT COALESCE(VRBD_VERSAO_BASE_DADO, ''), COALESCE(VRBD_DATA, ''), COALESCE(VRBD_DESCRICAO, '')
		FROM VERSAO_BASE_DADO
		ORDER BY VRBD_ID DESC
		LIMIT 1`).Scan(&versao, &data, &descricao)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: VERSAO_BASE_DADO vazia", ErrVersaoIncompativel)
	}
	if err != nil {
		return fmt.Errorf("%w: falha ao ler VERSAO_BASE_DADO: %v", ErrBaseIndisponivel, err)
	}
	if versao != VersaoEsperada {
		return fmt.Errorf("%w: versão da base %q, esperada %q", ErrVersaoIncompativel, versao, VersaoEsperada)
	}

	var flyway string
	err = c.db.QueryRowContext(ctx, `
		SELECT COALESCE(version, '')
		FROM flyway_schema_history
		WHERE success = 1
		ORDER BY installed_rank DESC
		LIMIT 1`).Scan(&flyway)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: histórico do Flyway sem migração bem-sucedida", ErrVersaoIncompativel)
	}
	if err != nil {
		return fmt.Errorf("%w: falha ao ler flyway_schema_history: %v", ErrBaseIndisponivel, err)
	}
	if flyway != VersaoFlywayEsperada {
		return fmt.Errorf("%w: versão Flyway %q, esperada %q", ErrVersaoIncompativel, flyway, VersaoFlywayEsperada)
	}

	c.info.Versao = versao
	c.info.Data = data
	c.info.Descricao = descricao
	c.info.VersaoFlyway = flyway
	return nil
}
