# Proposta de arquitetura — Calculadora RTC em Go (monólito modular)

Status: **proposta para aprovação** (15/12/2026). Nada de código ainda.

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
| métricas | `/metrics` Prometheus (`prometheus/client_golang`) | opcional, mesmo padrão dos Java |
| cache | LRU em memória com TTL (`hashicorp/golang-lru/v2`) | catálogo/classificação; substitui Caffeine |
| testes | `testing` + `httptest` (Echo), golden files, `-race` | sem framework de assert obrigatório |
| build | `Taskfile.yml` + GoReleaser | padrão dos outros repos do Leo |
| CI | gofmt, vet, `staticcheck`, `go test -race`, matriz de builds (`rtc-regular`, `rtc-simples`, `rtc`) | garante que os três binários compilam |

Echo entra como camada HTTP fina: handlers só traduzem HTTP↔`regime.Requisicao`, sem regra de negócio. Os erros de negócio saem pelo `HTTPErrorHandler` do Echo com o mesmo JSON `{codigo, mensagem, detalhes}` dos Java.

## 5. O que é comum e vale unificar (evidência nos repos)

| duplicado hoje | vai para |
|---|---|
| `calculadora-pro.db` + acesso/consultas | `internal/catalogo` (uma cópia, schema versionado, verificação de md5/versão da base) |
| `ArredondamentoUtils`, tipos de `BigDecimal`, serializers (TC 03/02, 13/02) | `internal/tributo/decimal` (decimais exatos, escala da NT 009) |
| `ClassificacaoTributariaService`/DTO, `ErrosCalculoException`, `ApiExceptionHandler` | `internal/catalogo` + `internal/api/erros` (código estável, mesmo JSON de erro) |
| Cache (`CacheSpecs`, `CaffeineCacheConfig`) | `internal/plataforma/cache` |
| Config `application*.yml`, versão/offline | `internal/plataforma/config` + `internal/versao` |

## 6. Contrato de API

- Mesmas rotas e mesmos JSONs dos serviços Java (`/api/...`), para o `calculadora-rtc-mcp` apontar para o Go sem mudar tool nenhuma.
- OpenAPI gerado a partir do mesmo documento servido pelos Java; teste de contrato no CI (respostas validadas contra o schema).
- Prefixos estáveis por área (`/api/calculadora`, `/api/base-calculo`, `/api/xml`, `/api/simples`, ...) — nada de renomear campo para "arrumar".

## 7. Como provar paridade (o ponto crítico)

Reescrever cálculo tributário só se aceita com oráculo. Estratégia em três camadas:

1. **Fixtures oficiais**: portar `src/test/resources/{entradas,saidas}` do Java para golden tests Go (poucos arquivos hoje — 8 no regular, 1 no Simples).
2. **Teste diferencial contra o oráculo**: os dois serviços Java continuam rodando; um runner em Go gera um corpus (casos curados + combinações do catálogo: NCM×NBS×cClassTrib×ente×competência×regime) e compara a resposta Go/JSON com a resposta Java/JSON (deep-equal com tolerância só em formatação de decimal). Isso vira um job de CI noturno e um gate por PR (subconjunto fixo).
3. **Fase de sombra no MCP**: o MCP chama o Go e o Java em paralelo (flag), compara, e só troca quando o diferencial estiver zerado numa janela (ex.: 7 dias sem divergência).

Tudo que hoje é erro de negócio vira código estável (`REG-0xx`, `SIMPLES-0xx`), mesma forma de exceção.

## 8. Ordem de migração (proposta)

1. `catalogo` + `plataforma` + `api` esqueleto — catálogo único, health, versão.
2. `tributo` — decimais, base de cálculo, CBS/IBS/IS, reduções, vigência.
3. `simples` — o menor (18k linhas); primeiro alvo do teste diferencial.
4. `regular` — o grande (55k linhas); subdividir por área (cálculo, base, XML, pedágio, dados abertos, NFS-e).
5. Binário único `rtc`, MCP apontando para ele, serviço Java desligado (só reativado se divergência).

## 9. Riscos e mitigação

- **Arredondamento decimal** (BigDecimal × Go): representação própria com escala explícita; testes de propriedade; diferencial obrigatório.
- **Serialização Jackson** (ordem/omitir nulos/datas): JSON de saída montado com structs fixas e testes de contrato; nunca `map[string]any`.
- **Parsing de XML fiscal** (grande e cheio de variantes): começar pelos documentos com mais uso (NF-e, NFS-e), reusar casos do Java; os não migrados ficam no Java até a vez.
- **Schema do catálogo**: um único arquivo oficial; se o Simples usa menos tabelas, não copiar o banco, compartilhar o mesmo.
- **Escopo**: DANFSe/PDF e simulador web **fora** — ficam como estão.

## 10. Decisões que preciso que você aprove

1. Nome do repo/binários: `calculadora-rtc` com `rtc-regular`, `rtc-simples`, `rtc`? Ou outro nome?
2. Um único banco oficial para os dois (recomendado) — ok?
3. Os dois Java ficam no ar como oráculo até paridade (recomendado) — ok?
4. Começar pelo `simples` (menor, ganha confiança antes do regular) — ok?
