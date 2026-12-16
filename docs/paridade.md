# Matriz de paridade — Go × Java

Cada endpoint/operação do OpenAPI tem uma linha aqui. "Migrado" só com o teste diferencial verde
contra o serviço Java correspondente. O CI falha se o `openapi.yaml` tiver rota sem linha nesta matriz
(regra criada no M4; teste em `internal/api/paridade_test.go`).

No M4 as rotas foram registradas e o catálogo de erros foi portado; os cálculos e consultas ainda
estão pendentes de implementação nos marcos seguintes.

| # | Regime | Rota / operação | Java origem | Caso diferencial | Estado |
|---|---|---|---|---|---|
| 1 | regular | POST /calculadora/base-calculo/base-calculo-unificada | calculadora-rtc-regime-regular | — | pendente |
| 2 | regular | POST /calculadora/base-calculo/base-calculo-unificada-nfse | calculadora-rtc-regime-regular | — | pendente |
| 3 | regular | POST /calculadora/base-calculo/cbs-ibs-mercadorias | calculadora-rtc-regime-regular | — | pendente |
| 4 | regular | POST /calculadora/base-calculo/is-mercadorias | calculadora-rtc-regime-regular | — | pendente |
| 5 | regular | GET /calculadora/dados-abertos/aliquota-municipio | calculadora-rtc-regime-regular | — | pendente |
| 6 | regular | GET /calculadora/dados-abertos/aliquota-uf | calculadora-rtc-regime-regular | — | pendente |
| 7 | regular | GET /calculadora/dados-abertos/aliquota-uniao | calculadora-rtc-regime-regular | — | pendente |
| 8 | regular | GET /calculadora/dados-abertos/ator/grupos | calculadora-rtc-regime-regular | — | pendente |
| 9 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs | calculadora-rtc-regime-regular | — | pendente |
| 10 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/class-trib/{cClassTrib} | calculadora-rtc-regime-regular | — | pendente |
| 11 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/por-atores | calculadora-rtc-regime-regular | — | pendente |
| 12 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/{cst} | calculadora-rtc-regime-regular | — | pendente |
| 13 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/{siglaDfe}/{cClassTrib} | calculadora-rtc-regime-regular | — | pendente |
| 14 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/imposto-seletivo | calculadora-rtc-regime-regular | — | pendente |
| 15 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/imposto-seletivo/{cst} | calculadora-rtc-regime-regular | — | pendente |
| 16 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/is/class-trib/{cClassTrib} | calculadora-rtc-regime-regular | — | pendente |
| 17 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/nbs | calculadora-rtc-regime-regular | — | pendente |
| 18 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/nbs-aplicavel | calculadora-rtc-regime-regular | — | pendente |
| 19 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/ncm-aplicavel | calculadora-rtc-regime-regular | — | pendente |
| 20 | regular | GET /calculadora/dados-abertos/classificacoes-tributarias/{idSituacaoTributaria} | calculadora-rtc-regime-regular | — | pendente |
| 21 | regular | GET /calculadora/dados-abertos/dfe/grupos | calculadora-rtc-regime-regular | — | pendente |
| 22 | regular | GET /calculadora/dados-abertos/fundamentacoes-legais | calculadora-rtc-regime-regular | — | pendente |
| 23 | regular | GET /calculadora/dados-abertos/nbs | calculadora-rtc-regime-regular | — | pendente |
| 24 | regular | GET /calculadora/dados-abertos/nbs-aplicaveis | calculadora-rtc-regime-regular | — | pendente |
| 25 | regular | GET /calculadora/dados-abertos/nbs/lista | calculadora-rtc-regime-regular | — | pendente |
| 26 | regular | GET /calculadora/dados-abertos/ncm | calculadora-rtc-regime-regular | — | pendente |
| 27 | regular | GET /calculadora/dados-abertos/ncm/vigentes | calculadora-rtc-regime-regular | — | pendente |
| 28 | regular | GET /calculadora/dados-abertos/nomenclatura/{siglaDfe}/{cClassTrib} | calculadora-rtc-regime-regular | — | pendente |
| 29 | regular | GET /calculadora/dados-abertos/redutores-compra-governamental | calculadora-rtc-regime-regular | — | pendente |
| 30 | regular | GET /calculadora/dados-abertos/situacoes-tributarias/cbs-ibs | calculadora-rtc-regime-regular | — | pendente |
| 31 | regular | GET /calculadora/dados-abertos/situacoes-tributarias/imposto-seletivo | calculadora-rtc-regime-regular | — | pendente |
| 32 | regular | GET /calculadora/dados-abertos/situacoes-tributarias/is | calculadora-rtc-regime-regular | — | pendente |
| 33 | regular | GET /calculadora/dados-abertos/transferencias-cbs | calculadora-rtc-regime-regular | — | pendente |
| 34 | regular | GET /calculadora/dados-abertos/transferencias-ibs | calculadora-rtc-regime-regular | — | pendente |
| 35 | regular | GET /calculadora/dados-abertos/ufs | calculadora-rtc-regime-regular | — | pendente |
| 36 | regular | GET /calculadora/dados-abertos/ufs/municipios | calculadora-rtc-regime-regular | — | pendente |
| 37 | regular | GET /calculadora/dados-abertos/versao | calculadora-rtc-regime-regular | — | pendente |
| 38 | regular | POST /calculadora/nfse/base-calculo | calculadora-rtc-regime-regular | — | pendente |
| 39 | regular | GET /calculadora/nfse/indicador-operacao | calculadora-rtc-regime-regular | — | pendente |
| 40 | regular | POST /calculadora/nfse/indicador-operacao/validate | calculadora-rtc-regime-regular | — | pendente |
| 41 | regular | GET /calculadora/nfse/locais-fornecimento | calculadora-rtc-regime-regular | — | pendente |
| 42 | regular | GET /calculadora/nfse/locais-incidencia | calculadora-rtc-regime-regular | — | pendente |
| 43 | regular | GET /calculadora/nfse/local-operacao | calculadora-rtc-regime-regular | — | pendente |
| 44 | regular | GET /calculadora/nfse/situacoes-classificacoes-tributarias | calculadora-rtc-regime-regular | — | pendente |
| 45 | regular | GET /calculadora/observabilidade/erros | calculadora-rtc-regime-regular | — | pendente |
| 46 | regular | POST /calculadora/observabilidade/regime-geral | calculadora-rtc-regime-regular | — | pendente |
| 47 | simples | POST /calculadora/observabilidade/simples-nacional | calculadora-rtc-simples-nacional | — | pendente |
| 48 | simples | GET /calculadora/observabilidade/simples-nacional/erros | calculadora-rtc-simples-nacional | — | pendente |
| 49 | simples | POST /calculadora/observabilidade/simples-nacional/nao-assistido | calculadora-rtc-simples-nacional | — | pendente |
| 50 | regular | POST /calculadora/pedagio | calculadora-rtc-regime-regular | — | pendente |
| 51 | regular | POST /calculadora/regime-geral | calculadora-rtc-regime-regular | — | pendente |
| 52 | simples | GET /calculadora/simples-nacional/atividades | calculadora-rtc-simples-nacional | — | pendente |
| 53 | simples | GET /calculadora/simples-nacional/atividades/{codigo} | calculadora-rtc-simples-nacional | — | pendente |
| 54 | regular | GET /calculadora/xml/generate | calculadora-rtc-regime-regular | — | pendente |
| 55 | regular | POST /calculadora/xml/generate | calculadora-rtc-regime-regular | — | pendente |
| 56 | regular | GET /calculadora/xml/validate | calculadora-rtc-regime-regular | — | pendente |
| 57 | regular | POST /calculadora/xml/validate | calculadora-rtc-regime-regular | — | pendente |
| 58 | simples | GET /versao | calculadora-rtc-simples-nacional | — | pendente |
| 59 | compartilhado | GET /versao/status | calculadora-rtc-regime-regular + calculadora-rtc-simples-nacional | — | pendente |
| 60 | regular | GET /calculadora/download/url | calculadora-rtc-regime-regular | — | pendente |
