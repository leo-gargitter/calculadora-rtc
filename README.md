# calculadora-rtc

Monólito modular em Go (Echo v4) para as calculadoras RTC (regime regular + Simples Nacional).

Projeto derivado e reescrito a partir das calculadoras públicas da Receita Federal do Brasil
(`ReceitaFederal/calculadora-rtc` e `ReceitaFederal/calculadora-simples`, licença MIT — ver `NOTICE`).

Estado: M1 (esqueleto) concluído. Próximos passos em `NEXT.md`; arquitetura em `docs/ARQUITETURA.md`.

## Binários

- `cmd/rtc-regular` — composição do regime regular
- `cmd/rtc-simples` — composição do Simples Nacional
- `cmd/rtc` — monólito com os dois regimes

## Endpoints do esqueleto

- `GET /health/live` — processo vivo
- `GET /health/ready` — prontidão (catálogo/banco)
- `GET /version` — versão, commit, data de build, Go e versão do catálogo
- `GET /metrics` — métricas Prometheus

## Diferencial Go x Java

O harness diferencial (corpus curado + gerado e relatório) é executado por
`cmd/rtc-diferencial`; o job noturno está em
`.github/workflows/diferencial-noturno.yml` e o contrato está em
`docs/diferencial.md`.

## Comandos

```sh
task ci          # gofmt, vet, staticcheck, test -race e build dos três binários
task build       # binários em bin/
task test        # go test -race -count=1 ./...
```

Configuração por variáveis de ambiente (`RTC_HTTP_ADDR`/`PORT`, `LOG_LEVEL`, `RTC_BODY_LIMIT_BYTES`,
timeouts `RTC_*_TIMEOUT`, `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_SERVICE_NAME`).
Sem endpoint OTLP, o tracer é noop.
