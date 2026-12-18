package catalogo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var (
	catalogoTeste *Catalogo
	dirTeste      string
)

func TestMain(m *testing.M) {
	var err error
	dirTeste, err = os.MkdirTemp("", "catalogo-teste-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, "criar diretório de teste:", err)
		os.Exit(1)
	}
	catalogoTeste, err = AbrirComOpcoes(context.Background(), Opcoes{DirCache: dirTeste})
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

func catTeste(t *testing.T) *Catalogo {
	t.Helper()
	if catalogoTeste == nil {
		t.Fatal("catálogo de teste não foi aberto")
	}
	return catalogoTeste
}

func TestOrigemHashEVersao(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	if got := HashEmbutido(); got != HashSHA256Esperado {
		t.Fatalf("hash embutido = %s, esperado %s", got, HashSHA256Esperado)
	}
	if got := TamanhoEmbutido(); got != 5668864 {
		t.Fatalf("tamanho embutido = %d, esperado 5668864", got)
	}

	origem := OrigemOficial()
	if origem.Repositorio != OrigemRepositorio || origem.Commit != OrigemCommit ||
		origem.Arquivo != OrigemArquivo || origem.Licenca != "MIT" ||
		origem.SHA256 != HashSHA256Esperado || origem.Versao != VersaoEsperada {
		t.Fatalf("procedência inesperada: %+v", origem)
	}

	info := cat.Info()
	if info.Versao != "V0074" {
		t.Fatalf("versão = %q, esperada V0074", info.Versao)
	}
	if info.VersaoFlyway != "0074" {
		t.Fatalf("versão flyway = %q, esperada 0074", info.VersaoFlyway)
	}
	if info.Origem != origemEmbutido {
		t.Fatalf("origem = %q, esperada %q", info.Origem, origemEmbutido)
	}
	if info.SHA256 != HashSHA256Esperado || info.Caminho == "" || info.Data == "" || info.Descricao == "" {
		t.Fatalf("info incompleta: %+v", info)
	}
	if got := cat.Versao(); got != "V0074" {
		t.Fatalf("Versao() = %q", got)
	}
	if got := cat.Caminho(); got != info.Caminho {
		t.Fatalf("Caminho() = %q, Info().Caminho = %q", got, info.Caminho)
	}
	if hash, err := hashArquivo(cat.Caminho()); err != nil || hash != HashSHA256Esperado {
		t.Fatalf("hash do arquivo aberto = %q, err=%v", hash, err)
	}

	// A documentação de origem precisa registrar o mesmo hash e commit.
	doc, err := os.ReadFile("ORIGEM.md")
	if err != nil {
		t.Fatalf("ler ORIGEM.md: %v", err)
	}
	for _, trecho := range []string{HashSHA256Esperado, OrigemCommit, "V0074", "MIT"} {
		if !strings.Contains(string(doc), trecho) {
			t.Errorf("ORIGEM.md não contém %q", trecho)
		}
	}

	// O contexto é aceito na abertura e respeitado nas consultas.
	if _, err := cat.ListarUFs(ctx); err != nil {
		t.Fatalf("consultar UF no catálogo aberto: %v", err)
	}
}

func TestAberturaSomenteLeitura(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	if _, err := cat.db.ExecContext(ctx, `CREATE TABLE _teste_escrita (id INTEGER)`); err == nil {
		t.Fatal("esperava erro ao criar tabela em banco somente leitura")
	}
	if _, err := cat.db.ExecContext(ctx, `DELETE FROM UF WHERE UF_CD = 35`); err == nil {
		t.Fatal("esperava erro ao apagar registro em banco somente leitura")
	}

	dsn := dsnLeituraImutavel(cat.Caminho())
	if want := "file:" + filepath.ToSlash(cat.Caminho()) + "?mode=ro&immutable=1"; dsn != want {
		t.Fatalf("DSN = %q, esperado %q", dsn, want)
	}
}

func copiarBancoEmbutido(t *testing.T) string {
	t.Helper()
	caminho := filepath.Join(t.TempDir(), "copia.db")
	if err := os.WriteFile(caminho, bancoEmbutido, 0o644); err != nil {
		t.Fatalf("copiar banco: %v", err)
	}
	return caminho
}

func executarSQL(t *testing.T, caminho, comando string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(caminho))
	if err != nil {
		t.Fatalf("abrir cópia editável: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec(comando); err != nil {
		t.Fatalf("executar %q: %v", comando, err)
	}
}

func TestSchemaEVersaoIncompativel(t *testing.T) {
	ctx := context.Background()

	t.Run("versao da base", func(t *testing.T) {
		caminho := copiarBancoEmbutido(t)
		executarSQL(t, caminho, `UPDATE VERSAO_BASE_DADO SET VRBD_VERSAO_BASE_DADO = 'V9999' WHERE VRBD_ID = 74`)
		if _, err := AbrirArquivo(ctx, caminho); !errors.Is(err, ErrVersaoIncompativel) {
			t.Fatalf("erro = %v, esperado ErrVersaoIncompativel", err)
		}
	})

	t.Run("versao flyway", func(t *testing.T) {
		caminho := copiarBancoEmbutido(t)
		executarSQL(t, caminho, `UPDATE flyway_schema_history SET version = '9999' WHERE installed_rank = (SELECT MAX(installed_rank) FROM flyway_schema_history)`)
		if _, err := AbrirArquivo(ctx, caminho); !errors.Is(err, ErrVersaoIncompativel) {
			t.Fatalf("erro = %v, esperado ErrVersaoIncompativel", err)
		}
	})

	t.Run("tabela ausente", func(t *testing.T) {
		caminho := copiarBancoEmbutido(t)
		executarSQL(t, caminho, `DROP TABLE ATIVIDADE_SIMPLES_NACIONAL`)
		if _, err := AbrirArquivo(ctx, caminho); !errors.Is(err, ErrSchemaIncompativel) {
			t.Fatalf("erro = %v, esperado ErrSchemaIncompativel", err)
		}
	})

	t.Run("coluna ausente", func(t *testing.T) {
		caminho := copiarBancoEmbutido(t)
		executarSQL(t, caminho, `ALTER TABLE NBS DROP COLUMN NBS_LC_116`)
		if _, err := AbrirArquivo(ctx, caminho); !errors.Is(err, ErrSchemaIncompativel) {
			t.Fatalf("erro = %v, esperado ErrSchemaIncompativel", err)
		}
	})

	t.Run("arquivo inexistente", func(t *testing.T) {
		if _, err := AbrirArquivo(ctx, filepath.Join(t.TempDir(), "nao-existe.db")); !errors.Is(err, ErrBaseIndisponivel) {
			t.Fatalf("erro = %v, esperado ErrBaseIndisponivel", err)
		}
	})

	t.Run("diretorio", func(t *testing.T) {
		if _, err := AbrirArquivo(ctx, t.TempDir()); !errors.Is(err, ErrBaseIndisponivel) {
			t.Fatalf("erro = %v, esperado ErrBaseIndisponivel", err)
		}
	})

	t.Run("caminho vazio", func(t *testing.T) {
		if _, err := AbrirArquivo(ctx, "   "); !errors.Is(err, ErrEntradaInvalida) {
			t.Fatalf("erro = %v, esperado ErrEntradaInvalida", err)
		}
	})
}

func TestExtracaoIdempotenteERecuperaCache(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	cat1, err := AbrirComOpcoes(ctx, Opcoes{DirCache: dir})
	if err != nil {
		t.Fatalf("primeira abertura: %v", err)
	}
	caminho := cat1.Caminho()
	if err := cat1.Close(); err != nil {
		t.Fatalf("fechar primeiro catálogo: %v", err)
	}
	if _, err := os.Stat(caminho); err != nil {
		t.Fatalf("arquivo extraído deveria existir: %v", err)
	}

	// Reabrir reaproveita o mesmo arquivo.
	cat2, err := AbrirComOpcoes(ctx, Opcoes{DirCache: dir})
	if err != nil {
		t.Fatalf("segunda abertura: %v", err)
	}
	if cat2.Caminho() != caminho {
		t.Fatalf("caminho mudou: %q != %q", cat2.Caminho(), caminho)
	}
	_ = cat2.Close()

	// Cache corrompido é reextraído e validado pelo hash.
	if err := os.WriteFile(caminho, []byte("corrompido"), 0o644); err != nil {
		t.Fatalf("corromper cache: %v", err)
	}
	cat3, err := AbrirComOpcoes(ctx, Opcoes{DirCache: dir})
	if err != nil {
		t.Fatalf("abertura após corrupção: %v", err)
	}
	defer cat3.Close()
	if hash, err := hashArquivo(cat3.Caminho()); err != nil || hash != HashSHA256Esperado {
		t.Fatalf("cache reextraído com hash %q, err=%v", hash, err)
	}
}

func TestEntradaInvalida(t *testing.T) {
	ctx := context.Background()
	cat := catTeste(t)

	casos := []struct {
		nome string
		err  error
	}{
		{"data vazia", func() error { _, err := cat.ConsultarNCM(ctx, "01012100", ""); return err }()},
		{"data invalida", func() error { _, err := cat.ConsultarNCM(ctx, "01012100", "2026-13-01"); return err }()},
		{"data sem zero", func() error { _, err := cat.ConsultarNCM(ctx, "01012100", "2026-6-1"); return err }()},
		{"codigo ncm vazio", func() error { _, err := cat.ConsultarNCM(ctx, " ", "2026-06-15"); return err }()},
		{"codigo ncm nao numerico", func() error { _, err := cat.ConsultarNCM(ctx, "0101A100", "2026-06-15"); return err }()},
		{"tributo zero", func() error { _, err := cat.ConsultarAliquotaReferencia(ctx, 0, "2026-06-15"); return err }()},
		{"classificacao negativa", func() error {
			_, err := cat.ReducoesClassificacao(ctx, -1, "2026-06-15")
			return err
		}()},
		{"limite descricao", func() error {
			_, err := cat.DescricaoNCM(ctx, "01012100", 0, "2026-06-15")
			return err
		}()},
		{"uf vazia", func() error { _, err := cat.ConsultarUF(ctx, " "); return err }()},
		{"municipio uf vazia", func() error { _, err := cat.ListarMunicipios(ctx, "", "2026-06-15"); return err }()},
		{"situacao tributo negativo", func() error {
			_, err := cat.ListarSituacoesTributarias(ctx, -2, "2026-06-15")
			return err
		}()},
	}
	for _, caso := range casos {
		if !errors.Is(caso.err, ErrEntradaInvalida) {
			t.Errorf("%s: erro = %v, esperado ErrEntradaInvalida", caso.nome, caso.err)
		}
	}
}

func TestCatalogoFechadoRetornaIndisponivel(t *testing.T) {
	dir := t.TempDir()
	cat, err := AbrirComOpcoes(context.Background(), Opcoes{DirCache: dir})
	if err != nil {
		t.Fatalf("abrir: %v", err)
	}
	if err := cat.Close(); err != nil {
		t.Fatalf("fechar: %v", err)
	}
	if _, err := cat.ListarUFs(context.Background()); !errors.Is(err, ErrBaseIndisponivel) {
		t.Fatalf("erro após fechar = %v, esperado ErrBaseIndisponivel", err)
	}
	var nilCat *Catalogo
	if _, err := nilCat.ListarUFs(context.Background()); !errors.Is(err, ErrBaseIndisponivel) {
		t.Fatalf("erro em catálogo nil = %v, esperado ErrBaseIndisponivel", err)
	}
}
