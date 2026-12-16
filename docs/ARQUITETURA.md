# Proposta de arquitetura — Calculadora RTC em Go (monólito modular)

Status: **aprovada em 15/12/2026** (inclui os 10 adendos da seção 12). Plano de execução em `PLANO.md` e marcos em `NEXT.md`.

## 1. O que temos hoje (medido nos repos oficiais)

| repo | linguagem | arquivos | linhas | banco | endpoints principais |
|---|---|---|---|---|---|
| `ReceitaFederal/calculadora-rtc` (regime regular) | Java | 654 `.java` | ~55.500 | `calculadora-pro.db` (5,5 MB, 59 tabelas) | calculadora de tributo, base de cálculo, XML (NF-e, NFC-e, CT-e, BP-e, NF3e), NFS-e, pedágio, dados abertos, versão/offline |
| `ReceitaFederal/calculadora-simples` (Simples Nacional) | Java | 165 `.java` | ~18.200 | `calculadora-pro.db` (cópia própria, md5 diferente) | Simples Nacional, atividade do Simples, versão/offline |

Ambos são do mesmo autor (SERPRO), mesmo pacote raiz `br.gov.serpro.rtc` e **66 classes com o mesmo nome nos dois repos** (exceções, `ArredondamentoUtils`, serializers de `BigDecimal`, cache/Caffeine, `ClassificacaoTributariaService`/DTO, enums de anexo...). O mesmo banco de catálogo é copiado em cada repo. Licença MIT nos dois (mantemos a atribuição).

## 2. Objetivo

Um repositório Go com **monólito modular**: um núcleo comum (catálogo + matemática tributária) e dois módulos de regime que usam esse núcleo. Três formas de build:

- `rtc-regular` — só regime regular
- `rtc-simples` — só Simples Nacional
- `rtc` — monólito com os dois (substitui os dois serviços Java)

Sem duplicar catálogo, arredondamento, base de cálculo, erros, cache e config.

## 3. Módulos e fronteiras

```
cmd/
  rtc-regular/        composition root: importa catalogo, tributo, regular
  rtc-simples/        composition root: importa catalogo, tributo, simples
  rtc/                composition root: importa os dois
internal/
  catalogo/           SQLite oficial embutido (1 cópia), busca normalizada, domínios, vigência
  tributo/            núcleo comum: CBS, IBS, IS; base de cálculo; ajustes; reduções; alíquotas;
                      arredondamento decimal; regras de vigência por competência
  regime/             contrato: interface Regime { Calcular(ctx, Requisicao) (Resultado, error) }
  regular/            apuração do regime regular (créditos, ajustes, IS, XML de documentos)
  simples/            Simples Nacional (anexos, repartição, atividades, IBS/CBS no Simples)
  api/                HTTP + JSON, OpenAPI, versionamento, erros com código estável
  plataforma/         config, log, métricas, cache, health
```

Regra de dependência: `regular` e `simples` dependem de `tributo`, `catalogo` e `plataforma`; **nunca um do outro**; `tributo` não importa `api`. O contrato `regime.Regime` é o único ponto que `api` conhece — plugar um terceiro regime é adicionar pacote + registro no composition root.

### Build parcial sem dor

Go só compila o que é importado: `cmd/rtc-regular` importa `regular`, `cmd/rtc-simples` importa `simples`, e o binário sai sem o outro módulo e sem suas dependências. Onde houver código compartilhado com pedaços exclusivos (ex.: tabelas de vigência), usar **build tags** (`//go:build regular` / `//go:build simples`) só nesses pontos. Nada de flags de runtime para "desligar" regime: quem não importa, não existe no binário.


## 4. Tecnologias (proposta)

| área | escolha | por quê |
|---|---|---|
| linguagem | **Go 1.26** (`CGO_ENABLED=0`) | igual ao MCP e ao devloop; binário estático, cross-compile |
| HTTP | **Echo v4** (`github.com/labstack/echo/v4`) | escolha do Leo; middleware pronto (recover, request-id, gzip, CORS, timeout), binder e error handler |
| banco | **SQLite via `modernc.org/sqlite`** (puro Go, sem CGO) | é o mesmo driver do MCP; banco oficial embutido com `embed`, aberto `mode=ro&immutable=1` |
| decimal | **`shopspring/decimal`** com escala explícita por campo | substitui `BigDecimal`; escala determinística por regra da NT; teste de propriedade |
| JSON | `encoding/json` com structs fixas | ordem/omitir nulos/datas controlados; nada de `map[string]any` |
| XML fiscal | `encoding/xml` + decoder streaming | documentos grandes; structs por tipo (NF-e, NFC-e, CT-e, BP-e, NF3e, NFS-e) |
| OpenAPI | `openapi.yaml` versionado no repo + validação com `kin-openapi` no CI; `echo-swagger` só se precisar de UI | contrato igual ao dos Java; teste de contrato em toda resposta |
| validação | `go-playground/validator` no binder do Echo + checagens explícitas | espelha o Bean Validation do Java, mensagens → códigos estáveis |
| config | env vars + `config.yaml` opcional | 12-factor; sem framework |
| log | `log/slog` (stdlib) | estruturado, sem dependência |
| métricas | `/metrics` Prometheus (`prometheus/client_golang`), middleware próprio no Echo | mesmo padrão dos Java (`/actuator/prometheus`) |
| traces | **OpenTelemetry** (`go.opentelemetry.io/otel` + OTLP) | os Java já usam spring-boot-starter-opentelemetry + OTLP; span por request e por etapa de cálculo |
| cache | LRU em memória com TTL (`hashicorp/golang-lru/v2`) | catálogo/classificação; substitui Caffeine |
| testes | `testing` + `httptest` (Echo), golden files, `-race` | sem framework de assert obrigatório |
| build | `Taskfile.yml` + GoReleaser | padrão dos outros repos do Leo |
| CI | gofmt, vet, `staticcheck`, `go test -race`, matriz de builds (`rtc-regular`, `rtc-simples`, `rtc`) | garante que os três binários compilam |

Echo entra como camada HTTP fina: handlers só traduzem HTTP↔`regime.Requisicao`, sem regra de negócio. Os erros de negócio saem pelo `HTTPErrorHandler` do Echo com o mesmo JSON `{codigo, mensagem, detalhes}` dos Java.


## 5. Observabilidade: logs, métricas e traces

O Java já traz OpenTelemetry (`spring-boot-starter-opentelemetry` + exportador OTLP) e expõe Prometheus (`/actuator/prometheus`). No Go mantemos o mesmo trio, com Molde igual: tudo por env, sem agente proprietário.

### 5.1 Logs (`log/slog`, JSON no stdout)

Campos fixos em **todo** log:
`ts` (RFC3339Nano), `level`, `msg`, `service` (`rtc-regular`/`rtc-simples`/`rtc`), `version` (git sha + tag), `catalogo_versao`, `request_id`, `trace_id`, `span_id`, `route`, `regime`, `op_id`.

- **Uma linha por requisição** no nível `info` (método, rota, status, `duration_ms`, `request_id`), sem corpo.
- **Sem PII**: nunca logar XML/JSON de entrada em produção; CPF/CNPJ/chave de acesso aparecem só como `sha256` curto ou mascarados (`***.456.789-**`). Um helper `log.Safe(doc)` para isso.
- `debug` sob env (`LOG_LEVEL=debug`) para quem está investigando; `warn` para erro de negócio esperado (4xx); `error` para 5xx com `error_code` e stack só em debug.
- Exceções de negócio não geram stack trace nem log `error` — viram `warn` com o código estável (`REG-0xx`/`SIMPLES-0xx`), porque são resposta normal.

### 5.2 Métricas (Prometheus em `/metrics`)

| métrica | tipo | labels |
|---|---|---|
| `http_requests_total` | counter | `route`, `method`, `status` |
| `http_request_duration_seconds` | histogram | `route`, `method` |
| `calc_requests_total` | counter | `regime`, `operacao`, `resultado` |
| `calc_duration_seconds` | histogram | `regime`, `operacao` |
| `catalogo_consultas_total` | counter | `tipo` (ncm, nbs, classificacao, aliquota) |
| `catalogo_consulta_duration_seconds` | histogram | `tipo` |
| `cache_ops_total` | counter | `resultado` (hit/miss) |
| `build_info` | gauge | `version`, `commit`, `catalogo_versao` |
| `db_up` | gauge | — |

Labels sempre de conjunto fechado (rota normalizada, nunca URL crua com id).

### 5.3 Traces (OpenTelemetry, OTLP)

- `traceparent` W3C aceito na entrada e propagado nas chamadas internas; `request_id` vai como atributo.
- Um span por requisição (`http.server`) e spans filhos: `catalogo.consultar`, `catalogo.classificar`, `tributo.calcular`, `regime.calcular`, `xml.parse`.
- Atributos permitidos: `regime`, `operacao`, `catalogo_versao`, `resultado` (ok/erro), `error_code`. **Sem payload nem documento**.
- Exportador OTLP configurável (`OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_SERVICE_NAME`); sem endpoint configurado, o tracer é noop (não atrapalha teste nem dev).
- Middleware Echo próprio (fino) chamando `otelhttp`/`otel.Tracer`.

### 5.4 Health e versão

- `GET /health/live` — processo vivo, sem tocar banco.
- `GET /health/ready` — banco abre, catálogo carrega, schema compatível; devolve `{status, catalogo_versao, db}`.
- `GET /version` — `{version, commit, data_build, go, catalogo_versao}` (injetado por ldflags no GoReleaser).

### 5.5 Privacidade

Nada de documento fiscal em log, métrica ou trace. Se precisar correlacionar um caso, usar `op_id` + hash do XML. Retenção de log fica no coletor (fora do binário), e o serviço só escreve em stdout.

## 6. O que é comum e vale unificar (evidência nos repos)

| duplicado hoje | vai para |
|---|---|
| `calculadora-pro.db` + acesso/consultas | `internal/catalogo` (uma cópia, schema versionado, verificação de md5/versão da base) |
| `ArredondamentoUtils`, tipos de `BigDecimal`, serializers (TC 03/02, 13/02) | `internal/tributo/decimal` (decimais exatos, escala da NT 009) |
| `ClassificacaoTributariaService`/DTO, `ErrosCalculoException`, `ApiExceptionHandler` | `internal/catalogo` + `internal/api/erros` (código estável, mesmo JSON de erro) |
| Cache (`CacheSpecs`, `CaffeineCacheConfig`) | `internal/plataforma/cache` |
| Config `application*.yml`, versão/offline | `internal/plataforma/config` + `internal/versao` |

## 7. Contrato de API

- Mesmas rotas e mesmos JSONs dos serviços Java (`/api/...`), para o `calculadora-rtc-mcp` apontar para o Go sem mudar tool nenhuma.
- OpenAPI gerado a partir do mesmo documento servido pelos Java; teste de contrato no CI (respostas validadas contra o schema).
- Prefixos estáveis por área (`/api/calculadora`, `/api/base-calculo`, `/api/xml`, `/api/simples`, ...) — nada de renomear campo para "arrumar".

## 8. Como provar paridade (o ponto crítico)

Reescrever cálculo tributário só se aceita com oráculo. Estratégia em três camadas:

1. **Fixtures oficiais**: portar `src/test/resources/{entradas,saidas}` do Java para golden tests Go (poucos arquivos hoje — 8 no regular, 1 no Simples).
2. **Teste diferencial contra o oráculo**: os dois serviços Java continuam rodando; um runner em Go gera um corpus (casos curados + combinações do catálogo: NCM×NBS×cClassTrib×ente×competência×regime) e compara a resposta Go/JSON com a resposta Java/JSON (deep-equal com tolerância só em formatação de decimal). Isso vira um job de CI noturno e um gate por PR (subconjunto fixo).
3. **Fase de sombra no MCP**: o MCP chama o Go e o Java em paralelo (flag), compara, e só troca quando o diferencial estiver zerado numa janela (ex.: 7 dias sem divergência).

Tudo que hoje é erro de negócio vira código estável (`REG-0xx`, `SIMPLES-0xx`), mesma forma de exceção.

## 9. Ordem de migração (proposta)

1. `catalogo` + `plataforma` + `api` esqueleto — catálogo único, health, versão.
2. `tributo` — decimais, base de cálculo, CBS/IBS/IS, reduções, vigência.
3. `simples` — o menor (18k linhas); primeiro alvo do teste diferencial.
4. `regular` — o grande (55k linhas); subdividir por área (cálculo, base, XML, pedágio, dados abertos, NFS-e).
5. Binário único `rtc`, MCP apontando para ele, serviço Java desligado (só reativado se divergência).

## 10. Riscos e mitigação

- **Arredondamento decimal** (BigDecimal × Go): representação própria com escala explícita; testes de propriedade; diferencial obrigatório.
- **Serialização Jackson** (ordem/omitir nulos/datas): JSON de saída montado com structs fixas e testes de contrato; nunca `map[string]any`.
- **Parsing de XML fiscal** (grande e cheio de variantes): começar pelos documentos com mais uso (NF-e, NFS-e), reusar casos do Java; os não migrados ficam no Java até a vez.
- **Schema do catálogo**: um único arquivo oficial; se o Simples usa menos tabelas, não copiar o banco, compartilhar o mesmo.
- **Escopo**: DANFSe/PDF e simulador web **fora** — ficam como estão.

## 11. Decisões que preciso que você aprove

1. Nome do repo/binários: `calculadora-rtc` com `rtc-regular`, `rtc-simples`, `rtc`? Ou outro nome?
2. Um único banco oficial para os dois (recomendado) — ok?
3. Os dois Java ficam no ar como oráculo até paridade (recomendado) — ok?
4. Começar pelo `simples` (menor, ganha confiança antes do regular) — ok?

## 12. Adendos recomendados (sugestões para fechar o escopo)

1. **Matriz de paridade executável** (`docs/paridade.md`): uma linha por endpoint/operação × regime, com o caso de teste diferencial que a cobre e o estado (pendente/verde). Um endpoint só é considerado migrado quando a linha estiver verde — e o CI falha se aparecer endpoint do OpenAPI sem linha.
2. **Determinismo nos testes**: relógio injetável (nunca `time.Now()` em regra de vigência) e versão de catálogo fixa por teste. Sem isso o corpus diferencial fica instável na virada de competência.
3. **Catálogo único de erros**: tabela `código → HTTP status → mensagem` copiada dos Java (ex.: `REG-0xx`, `SIMPLES-0xx`), com teste que garante que o Go devolve exatamente o mesmo código para o mesmo caso. Mensagem pode mudar de idioma? não — igual.
4. **Defesas de entrada**: limite de corpo no Echo (`BodyLimit`, ex. 5 MB para XML), timeouts de leitura/escrita, `recover` com resposta JSON, rate limit básico por IP; banco sempre `mode=ro&immutable=1`.
5. **Versionamento visível**: `/api/...` como nos Java + header `X-Catalogo-Versao` e `X-Service-Version` em toda resposta; `/version` confirma. O MCP registra no relatório qual versão do motor respondeu.
6. **Vigília do upstream**: job semanal que compara os repos Java da Receita e as NTs no portal (hash dos PDFs) e abre issue no `calculadora-rtc` quando algo muda — para não descobrirmos uma NT nova por acaso.
7. **Benchmarks e SLO**: `go test -bench` por endpoint no CI (mesmos casos do MCP) e meta de p95 por operação; comparar com o Java antes de desligá-lo.
8. **Atribuição**: `NOTICE` com a licença MIT da RFB e links dos dois repos originais; README declara que é derivado/reescrito. (MIT exige manter o copyright.)
9. **Meta de aceite final**: 100% das linhas da matriz de paridade verdes + zero divergência em 7 dias de execução em sombra no MCP + `go test -race` e `staticcheck` limpos nos três binários.
10. **Ritmo**: marcos em `NEXT.md` como no `danfse-conformidade`, loop contínuo do devloop com verificação (build/vet/test + grep do marco) e PRs pequenos — mesma esteira que já está rodando.

