# Harness diferencial e sombra Go x Java

O M10 fecha a camada de prova da paridade: além dos testes diferenciais
curados já existentes (`go test ./...`), o repositório traz um harness único
(`cmd/rtc-diferencial` e `internal/diferencial`) que roda o corpus curado e um
corpus gerado a partir do catálogo oficial.

## Corpus

- **Curado** (`internal/regular/testdata/diferencial/casos.json`,
  `internal/simples/testdata/diferencial/casos.json` e
  `internal/simples/testdata/diferencial/atividades.json`): respostas gravadas
  do oráculo Java; o gate de PR continua rodando esses casos em `go test`.
- **Gerado** (`internal/diferencial/corpus.go`): combina
  NCM × NBS × cClassTrib × ente × competência × regime usando valores
  amostrados do catálogo embutido. A geração é determinística (sem relógio e
  sem aleatoriedade): a mesma versão do catálogo produz o mesmo corpus.

A comparação (`internal/diferencial/comparador.go`) é deep-equal em JSON com
tolerância apenas para formatação decimal (`1.0` = `1.00`, número = string
decimal) e para os códigos equivalentes `VSN-xxx`/`SIMPLES-xxx`. Campos
voláteis `timestamp` e `instance` são ignorados. O relatório grava apenas
caminho da divergência, motivo e hashes curtos — nunca o payload.

## Execução local

```sh
# Só o corpus curado contra as fixtures versionadas (gate rápido)
go run ./cmd/rtc-diferencial -modo curado -relatorio-dir relatorios

# Curado + gerado contra os oráculos Java
REGULAR_ORACLE_URL=http://127.0.0.1:8080 \
SIMPLES_ORACLE_URL=http://127.0.0.1:8082/api \
go run ./cmd/rtc-diferencial -modo completo -relatorio-dir relatorios
```

Sem os URLs dos oráculos, os casos gerados são executados no Go e marcados
como ignorados na comparação (não viram divergência). Com os URLs
configurados, qualquer diferença de status ou de JSON gera divergência e o
comando sai com código 1.

O relatório é publicado em `relatorios/diferencial.json` e
`relatorios/diferencial.md` (ignorados pelo git).

## Job noturno

`.github/workflows/diferencial-noturno.yml` roda diariamente às 06:00 UTC
(03:00 BRT) e também sob demanda (`workflow_dispatch`). Ele executa o harness
com `-modo completo` usando `vars.REGULAR_ORACLE_URL` e
`vars.SIMPLES_ORACLE_URL` quando configurados, publica o resumo no step summary
e guarda o relatório como artefato.

## Sombra no calculadora-rtc-mcp

O contrato da sombra está em `internal/sombra`:

- flag/ambiente `RTC_SOMBRA_GO_JAVA` (`1`/`true`/`on`/`sim`/`yes`) liga a
  chamada paralela Go (primário) × Java (secundário);
- o resultado devolvido ao chamador é sempre o do lado Go; o lado Java serve
  só como oráculo de comparação;
- cada divergência (status diferente, JSON diferente, resposta inválida ou
  falha de um dos lados) incrementa
  `divergencia_go_java_total{regime,operacao}` no `/metrics`;
- logs de divergência são estruturados (`divergencia_go_java`) e não incluem
  corpo, documento nem qualquer PII.

A troca do motor no MCP só deve acontecer com `divergencia_go_java_total`
zerado por 7 dias consecutivos, conforme `docs/ARQUITETURA.md`.

## Fechamento do marco DONE

O histórico diário da sombra fica versionado em `docs/sombra-janela.json` com
apenas contagens por dia (`requisicoes` e `divergencias`) extraídas de
`divergencia_go_java_total{regime,operacao}` no `calculadora-rtc-mcp` — nunca
payload, documento ou PII.

O comando `rtc-done` (`go run ./cmd/rtc-done`, ou `task done`) valida as três
evidências do marco com relógio injetável (`-data-referencia` em `YYYY-MM-DD`
ou RFC3339):

- `docs/paridade.md`: todas as linhas da matriz com estado `verde`;
- `docs/sombra-janela.json`: pelo menos 7 dias corridos consecutivos sem
  divergência, terminando hoje ou ontem em relação à data de referência;
- `NEXT.md`: nenhum marco pendente e `DONE` marcado `[x]`.

A limpeza de `-race` e `staticcheck` é verificada na esteira (`task ci`,
`.github/workflows/ci.yml`): `go test -race -count=1 ./...` e
`staticcheck ./...` sobre os três binários e ferramentas.
