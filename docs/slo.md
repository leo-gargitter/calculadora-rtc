# Benchmarks e SLO por endpoint

O catálogo executável de SLO fica em `internal/api/slo.go` (`MetasSLO`) e cobre
cada operação publicada em `openapi.yaml`/`rotas.go` mais os endpoints de
plataforma (`/health/live`, `/health/ready`, `/version`, `/metrics`). O teste
`TestSLOCoberturaPorEndpoint` falha se alguma rota ficar sem meta, se houver
operação duplicada ou se a meta sair do intervalo aceitável.

| Categoria | Exemplos | Meta p95 |
|---|---|---|
| Saúde e versão | `/health/live`, `/health/ready`, `/version` | 25 ms |
| Métricas | `/metrics` | 50 ms |
| Leitura de catálogo | NCM, NBS, classificações tributárias, situações tributárias | 100 ms |
| Operações intermediárias | demais consultas, validações e listagens | 150 ms |
| Cálculos completos | regime geral, Simples Nacional, bases de cálculo, pedágio | 250 ms |
| XML fiscal | geração e validação de NF-e, NFC-e, CT-e, BP-e, NF3e | 500 ms |

## Benchmarks

`BenchmarkRotas` (`internal/api/benchmark_test.go`) exercita todas as rotas
com um regime fake em memória; `BenchmarkRotasPlataforma`
(`internal/plataforma/servidor/benchmark_test.go`) cobre os endpoints de
plataforma. Os benchmarks não carregam regra de negócio nem payload real.

```sh
task slo     # valida cobertura do catálogo de SLO
task bench   # executa os benchmarks por endpoint
```

No CI, o job `benchmarks` de `.github/workflows/ci.yml` roda a validação de
cobertura e os benchmarks (`-benchtime=50x`, `-benchmem`) e publica a saída como
artefato. O `Taskfile.yml` expõe as mesmas tarefas para reprodução local.
