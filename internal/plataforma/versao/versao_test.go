package versao

import (
	"runtime"
	"testing"
)

func TestAtual(t *testing.T) {
	antigos := []string{Version, Commit, DataBuild, CatalogoVersao}
	t.Cleanup(func() {
		Version, Commit, DataBuild, CatalogoVersao = antigos[0], antigos[1], antigos[2], antigos[3]
	})

	Version = "1.2.3"
	Commit = "abc123"
	DataBuild = "2026-12-16T12:00:00Z"
	CatalogoVersao = "2026.1"

	info := Atual()
	if info.Version != Version || info.Commit != Commit || info.DataBuild != DataBuild || info.CatalogoVersao != CatalogoVersao {
		t.Fatalf("info inesperado: %+v", info)
	}
	if info.Go != runtime.Version() {
		t.Fatalf("go=%q, quer %q", info.Go, runtime.Version())
	}
}
