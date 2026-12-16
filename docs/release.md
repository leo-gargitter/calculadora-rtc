# Release v0.1.0

A release `v0.1.0` publica os três binários estáticos do monólito modular
(`CGO_ENABLED=0`) para Linux, macOS e Windows em `amd64` e `arm64`, com
checksums em `checksums.txt`:

| Binário | Composição |
|---|---|
| `rtc-regular` | regime regular (`internal/regular`) |
| `rtc-simples` | Simples Nacional (`internal/simples`) |
| `rtc` | monólito com os dois regimes |

O build é feito pelo GoReleaser (`.goreleaser.yaml`) no workflow
`.github/workflows/release.yml`, disparado pela tag `v*`. As versões de
aplicação, commit, data de build e catálogo (`V0074`) entram por `ldflags` e
aparecem em `GET /version` e no header `X-Service-Version`.

## Checklist do tag

1. `task ci` verde (gofmt, vet, staticcheck, test -race, SLO, benchmarks e build
   dos três binários).
2. `task release:check` verde (`goreleaser check`).
3. Matriz `docs/paridade.md` 100% verde e `NEXT.md` com o marco correspondente
   marcado `[x]`.
4. Criar e empurrar a tag anotada `v0.1.0`; o workflow de release gera os
   arquivos `rtc-regular_0.1.0_<os>_<arch>.tar.gz`,
   `rtc-simples_0.1.0_<os>_<arch>.tar.gz` e
   `rtc_0.1.0_<os>_<arch>.tar.gz`.

## Validação local

```sh
task release:check
goreleaser release --snapshot --clean
```

Os binários de snapshot ficam em `dist/` (ignorado pelo git). O `NOTICE` e a
origem do catálogo em `internal/catalogo/ORIGEM.md` acompanham a release,
mantendo a atribuição MIT da Receita Federal do Brasil.
