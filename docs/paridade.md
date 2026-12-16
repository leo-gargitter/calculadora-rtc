# Matriz de paridade — Go × Java

Cada endpoint/operação do `openapi.yaml` tem uma linha aqui. "Migrado" só com o teste diferencial verde
contra o serviço Java correspondente. O CI (`go test ./internal/api`) falha se o `openapi.yaml` tiver
rota sem linha nesta matriz (regra criada no M4).

No M5 entraram o cálculo do Simples Nacional (clássico e não assistido) e o harness diferencial mínimo
com casos curados contra o Java. No M6 entraram a consulta de atividades (com filtros de anexos, tpDoc e
cClassTrib), as rotas restantes do serviço Java (`/versao`, `/versao/status` e catálogo de erros) e a
matriz do Simples ficou verde no diferencial.
No M8 entraram os endpoints de base de cálculo (unificada, IS de mercadorias, CBS/IBS de mercadorias e unificada NFS-e), o grupo `gComponentesBC` do item com validação/derivação da base, os códigos catalogados de erro da base NFS-e e o crédito presumido da operação (`gCredPresOper` e totais `vCredPres`/`vCredPresCondSus`) para as classificações com `ind_gCredPresOper = 1` (410016 e regime automotivo 000003/000004), com casos diferenciais curados no `casos.json` e casos com `gComponentesBC`.
No M9 entraram NFS-e (base de cálculo, indicadores de operação e locais), XML (geração e validação de NF-e, NFC-e, CT-e, CT-e Simplificado, BP-e, BP-e TM e NF3e), pedágio e todos os endpoints de dados abertos, com casos curados das respostas reais do oráculo Java em `internal/regular/testdata/diferencial/m9.json`, comparados em `internal/regular/m9_test.go` (JSON com igualdade numérica exata e XML byte a byte), e caso diferencial da consulta de erros em `internal/api/testdata/diferencial/regular_rotas.json` com cobertura HTTP em `internal/api/api_m9_test.go`.

| # | Regime | Rota / operação | Java origem | Caso diferencial | Estado |
|---|---|---|---|---|---|
| 1 | regular | POST /api/calculadora/regime-geral | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/casos.json` (regime geral, Go × Java) | verde |
| 2 | regular | POST /api/calculadora/pedagio | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 3 | regular | POST /api/calculadora/xml/generate | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 4 | regular | GET /api/calculadora/xml/generate | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 5 | regular | POST /api/calculadora/xml/validate | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 6 | regular | GET /api/calculadora/xml/validate | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 7 | regular | POST /api/calculadora/observabilidade/regime-geral | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/casos.json` (observabilidade, Go × Java) | verde |
| 8 | regular | GET /api/calculadora/observabilidade/erros | ReceitaFederal/calculadora-rtc | `internal/api/testdata/diferencial/regular_rotas.json` (caso curado Go × Java) | verde |
| 9 | regular | POST /api/calculadora/base-calculo/base-calculo-unificada | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/casos.json` (base unificada, Go × Java) | verde |
| 10 | regular | POST /api/calculadora/base-calculo/is-mercadorias | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/casos.json` (IS mercadorias, Go × Java) | verde |
| 11 | regular | POST /api/calculadora/base-calculo/cbs-ibs-mercadorias | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/casos.json` (CBS/IBS mercadorias, Go × Java) | verde |
| 12 | regular | POST /api/calculadora/base-calculo/base-calculo-unificada-nfse | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/casos.json` (base unificada NFS-e, Go × Java) | verde |
| 13 | regular | POST /api/calculadora/nfse/base-calculo | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 14 | regular | POST /api/calculadora/nfse/indicador-operacao/validate | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 15 | regular | GET /api/calculadora/nfse/local-operacao | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 16 | regular | GET /api/calculadora/nfse/indicador-operacao | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 17 | regular | GET /api/calculadora/nfse/locais-fornecimento | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 18 | regular | GET /api/calculadora/nfse/locais-incidencia | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 19 | regular | GET /api/calculadora/nfse/situacoes-classificacoes-tributarias | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 20 | regular/simples | GET /api/versao/status | ReceitaFederal/calculadora-rtc + calculadora-simples | `internal/api/testdata/diferencial/simples_rotas.json` (comparação completa Go × Java) | verde |
| 21 | regular | GET /api/calculadora/dados-abertos/ufs | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 22 | regular | GET /api/calculadora/dados-abertos/ufs/municipios | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 23 | regular | GET /api/calculadora/dados-abertos/situacoes-tributarias/cbs-ibs | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 24 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/{idSituacaoTributaria} | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 25 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/imposto-seletivo/{cst} | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 26 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/{cst} | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 27 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/class-trib/{cClassTrib} | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 28 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/is/class-trib/{cClassTrib} | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 29 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 30 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/por-atores | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 31 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/imposto-seletivo | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 32 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/nbs | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 33 | regular | GET /api/calculadora/dados-abertos/situacoes-tributarias/imposto-seletivo | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 34 | regular | GET /api/calculadora/dados-abertos/ncm | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 35 | regular | GET /api/calculadora/dados-abertos/ncm/vigentes | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 36 | regular | GET /api/calculadora/dados-abertos/nbs | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 37 | regular | GET /api/calculadora/dados-abertos/nbs/lista | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 38 | regular | GET /api/calculadora/dados-abertos/nbs-aplicaveis | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 39 | regular | GET /api/calculadora/dados-abertos/fundamentacoes-legais | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 40 | regular | GET /api/calculadora/dados-abertos/aliquota-uniao | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 41 | regular | GET /api/calculadora/dados-abertos/aliquota-uf | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 42 | regular | GET /api/calculadora/dados-abertos/aliquota-municipio | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 43 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/cbs-ibs/{siglaDfe}/{cClassTrib} | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 44 | regular | GET /api/calculadora/dados-abertos/situacoes-tributarias/is | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 45 | regular | GET /api/calculadora/dados-abertos/dfe/grupos | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 46 | regular | GET /api/calculadora/dados-abertos/versao | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 47 | regular | GET /api/calculadora/dados-abertos/redutores-compra-governamental | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 48 | regular | GET /api/calculadora/dados-abertos/transferencias-cbs | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 49 | regular | GET /api/calculadora/dados-abertos/transferencias-ibs | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 50 | regular | GET /api/calculadora/dados-abertos/nomenclatura/{siglaDfe}/{cClassTrib} | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 51 | regular | GET /api/calculadora/dados-abertos/ator/grupos | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 52 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/nbs-aplicavel | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 53 | regular | GET /api/calculadora/dados-abertos/classificacoes-tributarias/ncm-aplicavel | ReceitaFederal/calculadora-rtc | `internal/regular/testdata/diferencial/m9.json` (caso curado Go × Java) | verde |
| 54 | simples | GET /api/versao | ReceitaFederal/calculadora-simples | `internal/api/testdata/diferencial/simples_rotas.json` (caso curado Go × Java) | verde |
| 55 | simples | POST /api/calculadora/observabilidade/simples-nacional | ReceitaFederal/calculadora-simples | `internal/simples/testdata/diferencial/casos.json` (casos curados Go × Java) | verde |
| 56 | simples | POST /api/calculadora/observabilidade/simples-nacional/nao-assistido | ReceitaFederal/calculadora-simples | `internal/simples/testdata/diferencial/casos.json` (casos curados Go × Java) | verde |
| 57 | simples | GET /api/calculadora/observabilidade/simples-nacional/erros | ReceitaFederal/calculadora-simples | `internal/api/testdata/diferencial/simples_rotas.json` (normalizado VSN→SIMPLES) | verde |
| 58 | simples | GET /api/calculadora/simples-nacional/atividades | ReceitaFederal/calculadora-simples | `internal/simples/testdata/diferencial/atividades.json` (casos curados Go × Java) | verde |
| 59 | simples | GET /api/calculadora/simples-nacional/atividades/{codigo} | ReceitaFederal/calculadora-simples | `internal/simples/testdata/diferencial/atividades.json` (casos curados Go × Java) | verde |
