# Plano de execução — calculadora-rtc (Go, monólito modular)

Referência: `docs/ARQUITETURA.md` (aprovada 15/12/2026). Marcos executáveis em `NEXT.md`,
matriz de paridade em `docs/paridade.md`.

## Regras de trabalho

- Commits atômicos em português; PR pequeno por marco; merge commit, nunca squash.
- Cada marco só é considerado concluído com `go build ./...`, `go vet ./...`, `go test -race ./...`
  verdes, matriz de paridade atualizada quando o marco tocar endpoint, e o marco marcado em `NEXT.md`
  no mesmo PR (verificação obrigatória do loop).
- Nada de regra de negócio em handler Echo. Nada de `map[string]any` em JSON de saída.
- Relógio injetável em qualquer regra de vigência; testes nunca usam `time.Now()` direto.
- Sem PII em log, métrica ou trace (usar `log.Safe`/hash).
- Os dois serviços Java da Receita ficam no ar como **oráculo** até a matriz ficar 100% verde.

## Fases e marcos (`NEXT.md`)

### Fase 0 — fundação
- **M1** — esqueleto do repo: `go.mod` (módulo `github.com/leo-gargitter/calculadora-rtc`, Go 1.26),
  Echo v4, `internal/plataforma` (config por env, `slog` JSON, request-id, middleware de log/métricas/
  recover/timeout/body-limit, `/health/live`, `/health/ready`, `/version`, `/metrics`), OpenTelemetry
  opcional (noop sem endpoint), `cmd/rtc-regular`, `cmd/rtc-simples`, `cmd/rtc`, `Taskfile.yml`,
  CI (gofmt/vet/staticcheck/test -race + build dos três), GoReleaser, `NOTICE` com MIT da RFB.
- **M2** — `internal/catalogo`: copiar o `calculadora-pro.db` oficial (com hash e origem registrados),
  embutir com `embed`, abrir `mode=ro&immutable=1`, checar versão/schema, primeiras consultas
  (classificação tributária, NCM, NBS, alíquotas, domínios) com testes sobre o banco embutido.
- **M3** — `internal/tributo`: decimal com escala explícita (shopspring), vigência por competência
  com relógio injetável, arredondamento TC 03/02 e 13/02, alíquotas CBS/IBS/IS e regras de redução
  vindas do catálogo; testes de propriedade e de borda.

### Fase 1 — contrato e fachada
- **M4** — `internal/regime` (interface), `internal/api` (rotas ecoando os Java), `openapi.yaml` base,
  catálogo de erros (`internal/api/erros`, códigos estáveis `REG-0xx`/`SIMPLES-0xx`), headers
  `X-Catalogo-Versao`/`X-Service-Version`, `docs/paridade.md` inicial + teste de CI que exige linha
  para cada rota do OpenAPI.

### Fase 2 — Simples Nacional (primeiro regime)
- **M5** — `internal/simples`: endpoint de cálculo do Simples Nacional com anexos/repartição e
  IBS/CBS no Simples a partir do catálogo; testes unitários + harness diferencial mínimo contra o
  Java (casos curados).
- **M6** — `internal/simples`: atividade do Simples e demais rotas do serviço Java; matriz do
  Simples verde no diferencial.

### Fase 3 — Regime regular
- **M7** — `internal/regular`: cálculo de tributos (CBS/IBS/IS) + endpoints de cálculo; diferencial
  contra o Java.
- **M8** — `internal/regular`: base de cálculo, ajustes, reduções, créditos; diferencial.
- **M9** — `internal/regular`: NFS-e e XML (NF-e, NFC-e, CT-e, BP-e, NF3e), pedágio e dados abertos
  por ordem de uso; cada endpoint entra na matriz quando verde.

### Fase 4 — paridade e virada
- **M10** — harness diferencial completo: corpus curado + gerado (NCM×NBS×cClassTrib×ente×
  competência×regime), job noturno, relatório; sombra no `calculadora-rtc-mcp` (Go×Java em paralelo,
  flag), métrica `divergencia_go_java_total`.
- **M11** — vigia do upstream (repos Java da Receita + PDFs das NTs no portal → issue quando mudar),
  benchmarks/SLO por endpoint no CI, release v0.1.0 com os três binários, README final.
- **DONE** — matriz 100% verde + 7 dias de sombra sem divergência + `-race`/`staticcheck` limpos.

## Ordem de leitura para quem revisa

1. `docs/ARQUITETURA.md` — por quê (fronteiras, stack, observabilidade).
2. `PLANO.md` — como (fases, regras).
3. `docs/paridade.md` — o que já está provado verde.
4. `NEXT.md` — o que está em execução agora.
