# Vigia do upstream

`cmd/rtc-vigia` monitora as fontes que podem mudar o contrato ou o catálogo:

- repositórios Java oficiais `ReceitaFederal/calculadora-rtc` e
  `ReceitaFederal/calculadora-simples` — assinatura é o SHA do commit mais recente;
- PDFs das Notas Técnicas publicados na página de documentação técnica RTC do
  portal (NFS-e/CGIBS) — assinatura é o SHA-256 do conteúdo de cada PDF.

As assinaturas são comparadas com a linha de base em
`.github/vigia/estado.json`. A primeira execução sem estado apenas cria a linha
de base. Quando uma chave surge, muda ou desaparece, o vigia abre (ou reaproveita)
uma issue `[vigia-upstream]` no repositório com a lista de mudanças; nunca registra
payload nem token em log.

## Execução local

```sh
# grava a linha de base local sem abrir issue
go run ./cmd/rtc-vigia -estado /tmp/vigia-estado.json -gravar-estado

# execução completa (issue no GitHub)
GITHUB_TOKEN=... GITHUB_REPOSITORY=leo-gargitter/calculadora-rtc \
  go run ./cmd/rtc-vigia -gravar-estado -abrir-issue
```

Variáveis: `VIGIA_ESTADO`, `VIGIA_GRAVAR_ESTADO`, `VIGIA_ABRIR_ISSUE`,
`VIGIA_REPOS`, `VIGIA_NT_PAGINAS`, `GITHUB_API_URL`, `GITHUB_REPOSITORY` e
`GITHUB_TOKEN`. Endpoints, limites de tamanho e timeout são configuráveis por
flags no binário e por opções do pacote `internal/vigia`.

## Agendamento

`.github/workflows/vigia-upstream.yml` roda semanalmente (segunda-feira, 07:00 UTC)
e sob `workflow_dispatch`. O job abre a issue quando detecta mudança e commita a
nova linha de base de volta na branch padrão.
