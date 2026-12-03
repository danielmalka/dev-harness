# ADR-012 · Histórico das regras sem ADR próprio, fora do `AGENTS.md`

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-12-03 |
| Decisor | Daniel Malka (dono) |
| Origem | Cartão 313, simplificação do dev-harness, cortes 1 e 2 (relatório `dev-harness-simplificacao/relatorio.html` v1.1); premissa do dono: reduzir o excesso sem perder nenhuma regra |
| Reversibilidade | barata: só texto; os trechos estão abaixo, literais |
| Relação | segue o ADR-003 (`AGENTS.md` só com regra vigente, a história em `docs/adr/`); os trechos de regras que têm ADR foram para o ADR de origem (ADR-007, ADR-008 e ADR-011, seção «Histórico movido do `AGENTS.md`») |

## 1. Contexto

O `AGENTS.md` misturava regra vigente com a história de como ela chegou ali (versões, transições, contagens antigas, origens detalhadas). O clone do kit lê o arquivo inteiro a cada sessão de manutenção. O dono pediu para tirar o excesso sem perder regra e para deixar texto longo em documento consultado só sob demanda.

## 2. Decisão

O `AGENTS.md` fica com a regra vigente, os links e uma origem curta por regra. A história de cada regra vai para o ADR de origem; a de regra que só tem PRD ou decisão do dono vai para este ADR, na seção 3. Regra nova continua entrando no `AGENTS.md` só na forma vigente.

## 3. Histórico das regras sem ADR

Texto original das regras do `AGENTS.md` (versão `dd511b4`), sem edição.

- **Memória do projeto consumidor (PRD-034, PRD-035):** «O mod também protege o `FACTS.md` (PRD-035, 0.47.0)»; «A pergunta ao dono "nenhuma outra sessão está escrevendo?" do `/dh:consolidate-memory` deixou de existir» (a trava de hash a substituiu); origem «PRD-034, 2026-11-16, decisão do dono; `FACTS.md` e `dh facts check`: PRD-035 F1, 2026-11-18, decisão do dono».
- **Arquivo de fatos do sistema (PRD-035):** «(PRD-035, 0.48.0, decisão do dono de 2026-11-18)»; «Curadoria (0.49.0)»; «Não há comando novo»; «Leitura (0.50.0)»; origem «PRD-035 F2, F3 e F4, 2026-11-18, decisão do dono; travas de sha, modelo e shell: verificação da F3, 2026-11-18». As fatias: F1 na 0.47.0 (trava e `dh facts check`), F2 na 0.48.0 (escrita dos candidatos), F3 na 0.49.0 (curadoria), F4 na 0.50.0 (leitura); a F5 (eval paga) foi dispensada (D12).
- **Trava de `gh` (PRD-027):** origem «decisão do dono, 2026-10-21, entra com o PRD-027».
- **Extensão VS Code:** «Distribuída como `.vsix` em release do GitHub (v0.1.0)».
- **Agentes e contagens:** «23 skills (eram 22 no PRD-032; a 23ª, `facts-curation`, entra na 0.49.0)»; «o 20º é o `/dh:dream` (PRD-034)».

## 4. Consequências

- O `AGENTS.md` encolhe só no que era história; nenhuma regra sai. A tabela regra a regra da mudança está no relatório da fatia (cartão 313).
- Quem precisar saber desde quando uma regra vale lê o `CHANGELOG.md`, o ADR de origem ou esta seção 3.
