# calculadora-rtc

Monólito modular em Go (Echo v4) com o núcleo comum de catálogo e matemática
tributária e os dois regimes das calculadoras RTC: **regime regular** e
**Simples Nacional**. Expõe as mesmas rotas e JSONs dos serviços Java da
Receita Federal do Brasil para que o `calculadora-rtc-mcp` possa apontar para o
Go sem mudar ferramentas.

> Projeto derivado e reescrito a partir das calculadoras públicas da Receita
> Federal do Brasil (`ReceitaFederal/calculadora-rtc` e
> `ReceitaFederal/calculadora-simples`, licença MIT — ver `NOTICE`). O banco
> oficial `calculadora-pro.db` é redistribuído com origem, commit, hash e
> versão registrados em `internal/catalogo/ORIGEM.md`.

Estado: marcos M1 a DONE concluídos; release **v0.1.0** pronta para os três
binários. Matriz 100% verde, 7 dias consecutivos de sombra sem divergência
e `-race`/`staticcheck` limpos. Matriz de paridade em `docs/paridade.md`, arquitetura em
`docs/ARQUITETURA.md`, plano em `PLANO.md` e próximos passos em `NEXT.md`.

## Binários

| Binário | Composição |
|---|---|
| `rtc-regular` | só regime regular (`internal/regular`) |
| `rtc-simples` | só Simples Nacional (`internal/simples`) |
| `rtc` | monólito com os dois regimes |

Ferramentas operacionais (não fazem parte dos três binários de release):

- `cmd/rtc-diferencial` — harness diferencial Go × Java (curado + gerado), ver
  `docs/diferencial.md`;
- `cmd/rtc-vigia` — vigia do upstream (repos Java + PDFs das NTs → issue), ver
  `docs/vigia.md`;
- `cmd/rtc-done` — valida o fechamento do marco DONE (matriz 100% verde, janela
  de 7 dias de sombra sem divergência e `NEXT.md`), ver `docs/diferencial.md`.

## Início rápido

```sh
go build -trimpath -o bin/rtc ./cmd/rtc
bin/rtc
```

O servidor sobe em `:8080` por padrão. Endpoints de plataforma:

- `GET /health/live` — processo vivo;
- `GET /health/ready` — prontidão (banco/catálogo);
- `GET /version` — versão, commit, data de build, Go e versão do catálogo;
- `GET /metrics` — métricas Prometheus;
- rotas `/api/...` compatíveis com os Java, documentadas em `openapi.yaml`.

Toda resposta traz `X-Catalogo-Versao` e `X-Service-Version`; erros de negócio
usam o catálogo estável `REG-0xx`/`SIMPLES-0xx` com `{codigo, mensagem, detalhes}`
e não geram stack trace nem log `error`.

## Configuração

Tudo por variáveis de ambiente (12-factor):

| Variável | Descrição |
|---|---|
| `RTC_HTTP_ADDR` / `PORT` | endereço de escuta (padrão `:8080`) |
| `RTC_AMBIENTE` | ambiente informado em `/api/versao` |
| `LOG_LEVEL` | `debug`, `info`, `warn` ou `error` |
| `RTC_BODY_LIMIT_BYTES` | limite do corpo da requisição (padrão 5 MiB) |
| `RTC_REQUEST_TIMEOUT` | timeout da requisição (padrão 30s) |
| `RTC_READ_TIMEOUT` / `RTC_WRITE_TIMEOUT` / `RTC_IDLE_TIMEOUT` | timeouts do `http.Server` |
| `RTC_SHUTDOWN_TIMEOUT` | timeout de encerramento gracioso |
| `VERSAO_URL` | URL do comparador de versão online |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | endpoint OTLP; sem ele o tracer é noop |
| `OTEL_SERVICE_NAME` | nome do serviço na telemetria |
| `RTC_SOMBRA_GO_JAVA` | liga a sombra Go × Java no `calculadora-rtc-mcp` |

Os logs são JSON estruturados (`log/slog`) com uma linha por requisição, sem
corpo, sem query string e sem PII; identificadores sensíveis só aparecem por
hash curto (`log.Safe`/`log.Hash`).

## Observabilidade e defesas

- Logs JSON com `service`, `version`, `catalogo_versao`, `request_id`, rota
  normalizada, status e duração.
- Métricas Prometheus (`/metrics`): `http_requests_total`,
  `http_request_duration_seconds`, `calc_requests_total`,
  `calc_duration_seconds`, `catalogo_consultas_total`,
  `catalogo_consulta_duration_seconds`, `cache_ops_total`, `build_info`,
  `db_up` e `divergencia_go_java_total`.
- Traces OpenTelemetry OTLP opcionais, com propagação W3C e atributos sem
  payload/documento.
- Middlewares de request-id, recover, timeout, body limit, log, métricas e
  cabeçalhos de versão; banco sempre `mode=ro&immutable=1`.
- Handlers HTTP finos: nenhuma regra de negócio no handler Echo; tudo passa
  pelo contrato `regime.Regime`.

## Qualidade, paridade e SLO

- `docs/paridade.md` — 100% das rotas do `openapi.yaml` com caso diferencial
  verde contra o oráculo Java; `go test ./internal/api` falha se faltar linha.
- `docs/diferencial.md` — corpus curado + gerado, job noturno e sombra Go ×
  Java no MCP (`divergencia_go_java_total`).
- `docs/slo.md` — SLO p95 por endpoint em `internal/api/slo.go`, benchmarks
  por rota no CI e validação de cobertura no `go test`.
- `docs/vigia.md` — vigia semanal dos repositórios Java e dos PDFs das NTs, com
  issue automática `[vigia-upstream]` quando o hash muda.
- `docs/release.md` — checklist da release v0.1.0 e GoReleaser.

## Comandos

```sh
task ci             # gofmt, vet, staticcheck, test -race, SLO, benchmarks e build dos 3
task test           # go test -race -count=1 ./...
task build          # binários em bin/
task slo            # valida cobertura do catálogo de SLO
task bench          # benchmarks por endpoint
task diferencial    # harness diferencial Go x Java
task done           # valida o fechamento do marco DONE
task release:check  # valida .goreleaser.yaml
```

No CI (`.github/workflows/ci.yml`): gofmt, vet, staticcheck, `go test -race`,
build dos três binários e job de benchmarks/SLO. A release é disparada por tag
`v*` em `.github/workflows/release.yml` (GoReleaser) e o vigia semanal em
`.github/workflows/vigia-upstream.yml`.
