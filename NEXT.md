# Marcos

O loop contínuo pega o primeiro `[ ]` e enfileira no devloop; o marco só fecha com
`go build ./...`, `go vet ./...`, `go test -race ./...` e o próprio marco marcado `[x]` no PR.

- [x] M1 — esqueleto: go.mod (Go 1.26), Echo v4, internal/plataforma (config, slog, request-id, middleware log/métricas/recover/timeout/body-limit, /health/live, /health/ready, /version, /metrics), OTel opcional noop, cmd/rtc-regular + cmd/rtc-simples + cmd/rtc, Taskfile, CI (gofmt/vet/staticcheck/test -race + build dos 3), GoReleaser, NOTICE MIT RFB
- [x] M2 — internal/catalogo: banco oficial embutido (calculadora-pro.db, hash e origem), abertura mode=ro&immutable=1, checagem de schema/versão, consultas de classificação, NCM, NBS, alíquotas e domínios com testes
- [x] M3 — internal/tributo: decimal com escala explícita, vigência por competência com relógio injetável, arredondamento TC 03/02 e 13/02, alíquotas CBS/IBS/IS e regras de redução do catálogo, testes de propriedade
- [x] M4 — internal/regime (interface) + internal/api (rotas como os Java), openapi.yaml base, catálogo de erros REG-0xx/SIMPLES-0xx, headers X-Catalogo-Versao/X-Service-Version, docs/paridade.md inicial e teste de CI exigindo linha por rota
- [x] M5 — internal/simples: cálculo do Simples Nacional (anexos, repartição, IBS/CBS no Simples) + harness diferencial mínimo contra o Java
- [x] M6 — internal/simples: atividade do Simples e demais rotas do serviço Java; matriz do Simples verde
- [x] M7 — internal/regular: cálculo de tributos (CBS/IBS/IS) e endpoints de cálculo; diferencial contra o Java
- [x] M8 — internal/regular: base de cálculo, ajustes, reduções e créditos; diferencial
- [x] M9 — internal/regular: NFS-e e XML (NF-e, NFC-e, CT-e, BP-e, NF3e), pedágio e dados abertos; cada endpoint na matriz quando verde
- [x] M10 — harness diferencial completo (corpus curado + gerado, job noturno) e sombra no calculadora-rtc-mcp (Go x Java em paralelo, métrica divergencia_go_java_total)
- [ ] M11 — vigia do upstream (repos Java + PDFs das NTs → issue), benchmarks/SLO por endpoint no CI, release v0.1.0 com os três binários e README final
- [ ] DONE — matriz 100% verde + 7 dias de sombra sem divergência + -race/staticcheck limpos
