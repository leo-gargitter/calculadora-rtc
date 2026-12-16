# Origem do catálogo oficial

`calculadora-pro.db` é cópia fiel do banco SQLite distribuído pelo repositório
oficial da Receita Federal do Brasil para o regime regular.

| Campo | Valor |
|---|---|
| Repositório | https://github.com/ReceitaFederal/calculadora-rtc-regime-regular |
| Commit | `0d4b073da96db8d015e50736d1552bbc7623224e` |
| Arquivo de origem | `calculadora/db/calculadora-pro.db` |
| Versão da base | `V0074` (2026-11-26) |
| SHA-256 | `07fbf5e0c37a893fd5c80186ea0ffc3f76da3940ee24ae7bc286ca03e95f0c9f` |
| Tamanho | 5.668.864 bytes |
| Licença | MIT — Copyright (c) 2026 Receita Federal do Brasil |

O arquivo é embutido no binário com `//go:embed` e aberto sempre com
`mode=ro&immutable=1`. O hash e a versão são conferidos na abertura pelo pacote
`internal/catalogo`; qualquer divergência impede o uso do catálogo.

Ao atualizar o banco, copie o arquivo oficial do commit de referência e atualize
o hash, a versão e o commit nesta tabela, além das constantes em `catalogo.go`.
