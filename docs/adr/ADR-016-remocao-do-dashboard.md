# ADR-016 · Remoção do dashboard local

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-12-03 |
| Decisor | Daniel Malka (cartão 313, fatia 3: "Remove", porque não usa o dashboard há meses) |
| Origem | simplificação do kit, cartão 313 |
| Reversibilidade | cara: voltar exige restaurar `internal/dashboard`, o subcomando, o mod do comando e a chave do `config.yaml` a partir do histórico do git (último commit com o dashboard: `9bc01f5`, 0.55.0) |
| Relação | substitui a decisão do dono de 2026-10-13 ("o dashboard continua no binário único `dh`", PRD-021, levada ao `AGENTS.md` e, na 0.54.0, ao ADR-001 como "O dashboard fica no binário"); marca como substituídos o PRD-012 (dashboard) e o PRD-016 (métricas do dashboard); afeta o PRD-013 (extensão VS Code, que embutia o dashboard) e as partes do ADR-007 e do PRD-014 que tratam do token, dos sprites e de `/api/state` |

## 1. Contexto

- Pergunta: o dashboard local (`dh dashboard`, o comando `/dashboard` do mod, a página em `127.0.0.1:4747`) continua no kit?
- Decisão anterior: em 2026-10-13 o dono decidiu que o dashboard ficava no binário único e que o pprof otimizava o binário sem remover parte (PRD-021, "Decisões do dono").
- Fato novo: em 2026-12-03 o dono decidiu "Remove", porque não usa o dashboard há meses. O cartão 313 corta o que o kit carrega sem uso.

## 2. Opções consideradas

| Dimensão | A · remover | B · manter |
|---|---|---|
| Código a manter | menos: sai `internal/dashboard` (cerca de 3.900 linhas de Go, mais HTML, JS e sprites) e o mod do comando | o mesmo de hoje |
| Tamanho dos binários | menor | o mesmo |
| Uso real | nenhum há meses | nenhum há meses |

## 3. Decisão

- Escolhida: A.
- Saem: `internal/dashboard`, o subcomando `dh dashboard`, o comando `/dashboard` registrado pelo mod (`hooks/dashboard-command.ts`), a pasta `<home>/dashboard/` (token de parada) e a chave `dashboard.sprites`.
- Ficam: os outros subcomandos do `dh` (`validate`, `build`, `doctor`, `snapshot`, `memory`, `facts`, `harness-path`, `link`, `projects`, `config`), o snapshot de sessão gravado pelo mod e a trava de deriva entre tickets e PRD (a classificação de ticket passa para `internal/kit/ticket_status.go`).
- Compatibilidade: um `config.yaml` antigo com `dashboard:` e `sprites:` continua sendo lido; o bloco é ignorado, preservado ao salvar, e `dh config` e `dh doctor` avisam que a chave não existe mais. `dh config set dashboard.sprites` responde chave desconhecida.
- Motivo decisivo: o dono não usa o dashboard, e manter código sem uso contraria a premissa de limpeza.
- Descartada: B, porque mantém custo de manutenção e de tamanho sem uso.

## 4. Consequências

- Fica mais fácil: menos código e testes no `dh` e no mod; binários menores.
- Fica mais difícil: ver o estado de vários projetos numa página só; agora é `dh projects` e os arquivos do harness dir.
- Dívida assumida: a extensão `dev-harness-vscode` (PRD-013) perde a view e a barra de status, que liam o dashboard; o kit não a mantém mais.
- Contratos afetados: `dh dashboard` e `/api/state` deixam de existir; `dh config` e `dh config --json` perdem `dashboard.sprites`; `EnsureHome` não cria mais `<home>/dashboard/`; o comando registrado pelo mod sai da contagem (20 comandos, sem o "+ 1").

## 5. Validação

- Check que prova que funciona: `go test ./...` (com o teste de `config.yaml` antigo com `dashboard.sprites`), os testes dos mods (`claude plugin test`), `go run ./cmd/dh build`, `dh validate .` e a prova de clone limpo.
- Sinal de que está falhando: `dh config` ou `dh doctor` quebram com um `config.yaml` antigo; a trava de deriva do commit para de funcionar.

## 6. Revisar quando

- O dono pedir de volta uma visão de vários projetos numa página.

## Emenda 2026-12-26 (2.4.4)

A negação de commit por deriva entre tickets e PRD saiu do mod; a conferência fica no `dh validate` (`internal/kit/status_drift.go`). Detalhe na emenda de 2026-12-26 do ADR-006. O texto acima fica como registro histórico.
