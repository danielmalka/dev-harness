# PRD-041 · `dh abrir`: uma CLI com um perfil, na pasta atual

| Campo | Valor |
|---|---|
| Status | em execução |
| Responsável | Daniel Malka |
| Criado / atualizado | 2026-12-23 / 2026-12-23 |
| Tickets | PRD-041-A, PRD-041-TA |
| Origem | cartão Vikunja #113; decisões do dono de 2026-12-23 |

Termos: **CLI** é o agente de terminal que o `dh` abre. **Perfil** é um arquivo de texto com as instruções de um papel. **Instrução** é o pedido do dono para aquela sessão.

## 1. Problema

O dono quer abrir uma CLI já no papel certo, mandar uma instrução e iterar no terminal. Hoje o kit atende só Claude Code e Antigravity, e os papéis supõem despacho por subagente.

O dono decide pelo resultado: itera mais ou fecha a sessão. Para avaliar o trabalho de outra sessão, ele abre um `verificador` novo e diz o que conferir.

## 2. Solução

`dh abrir <cli> <perfil> ["instrução"]` abre uma sessão interativa na pasta atual. O `dh` entrega o texto do perfil, mais a instrução, como instrução inicial. O perfil não depende de `--agent` nem do kit instalado na CLI.

- Dentro do tmux, o `dh` abre uma janela nova. Fora do tmux, a CLI abre no próprio terminal.
- O kit traz os perfis `coordenador`, `pm` (papel `product-discovery`), `dev`, `verificador` e `tester`.
- O dono altera esses perfis ou cria os seus. Os perfis valem em projeto sem harness.

| CLI | Como recebe a instrução inicial (`--help`, 2026-12-23) |
|---|---|
| `claude`, `codex`, `mcode` | prompt posicional |
| `agy` | `-i` (`--prompt-interactive`) |
| `opencode` | `--prompt` |

- Tela: não, é um comando de terminal.
- Mock: não se aplica: `Tela: não`.
- Referências: referência não buscada: a trava do mod negou `gh search` ao subagente em 2026-12-23.

Premissas (o dono pode mudar):

- P1: as CLIs da v1 são as cinco da tabela (`grok` saiu: sem cota/login). O dono citou `claude`, `agy` e `opencode`, seguidas de "etc".
- P2: os perfis do dono ficam no DH home (`$DH_HOME` ou `~/.harness`). Um perfil do dono vence o perfil do kit de mesmo nome.
- P3: a pasta de perfis não se chama `profiles/`, que já tem outro sentido no kit.

Hipótese: cada CLI abre em modo interativo e executa a instrução inicial. A abertura real não foi provada em nenhuma. A CLI que falhar na prova fica fora, e o `dh` diz isso no erro.

Versão (decisão do dono, 2026-12-23): a visão multi-CLI marca a 2.0.0, sem quebra de contrato.

## 3. Regras

- R1 O `dh` não deve passar flag que dispense ou aprove permissões.
- R2 A entrega não deve criar trava, worktree nem conferência automática.
- R3 Os perfis devem ser arquivos de texto, não código Go.
- R4 O `dh` não deve usar o modo não interativo de uma CLI (no `agy`, `--prompt`).

## 4. Aceite

1. Quando o dono roda `dh abrir <cli> <perfil> "X"` fora do tmux, então a CLI abre no terminal, na pasta atual, com o perfil e "X". [requirement]
2. Quando o comando roda dentro do tmux, então a mesma sessão abre numa janela nova, na pasta atual. [requirement]
3. Quando o dono omite a instrução, então a CLI abre só com o perfil. [requirement]
4. Quando o dono altera um perfil ou cria um novo, então o `dh abrir` usa o texto dele sem recompilar. [requirement]
5. Quando a pasta não tem harness, então os perfis funcionam do mesmo modo. [requirement]
6. Quando a CLI ou o perfil é desconhecido, então o `dh` sai com erro, lista os válidos e não abre nada. [requirement]
7. Quando a CLI não está instalada, então o `dh` sai com erro que a nomeia. [suggestion]
8. Quando os testes do montador de comandos rodam, então eles não criam processo de CLI nem de tmux. [requirement]
9. Quando a entrega fecha, então cada CLI entregue tem uma abertura real registrada. [requirement]

### Aberturas reais (aceite 9, 2026-12-23)

Tmux privado, pasta descartável, perfil `verificador`, instrução `responda apenas OK; "aspas" $(id)`, sem flag de permissão. A instrução chegou literal onde apareceu.

| CLI | Onde | Resultado |
|---|---|---|
| `mcode` | fora do tmux | `passed`: respondeu |
| `opencode` | janela tmux | `passed`: respondeu `OK` |
| `codex` | fora do tmux | `passed`: respondeu `OK`; o aviso de hooks foi dispensado com Esc (hooks não rodaram) |
| `claude` | fora do tmux | `passed`: respondeu `OK`; confiança da pasta descartável aprovada com autorização do dono |
| `agy` | janela tmux | `passed`: respondeu; confiança da pasta aprovada com autorização do dono (a CLI também avisou que o login pede atualização) |
| `grok` | janela tmux | fora da tabela: sem cota/login (pediu login no navegador) |

## 5. Docs

- `cmd/dh/main.go`, `docs/contrato.md`, `internal/kit/contrato_test.go`: subcomando novo, na versão 2.0.0.
- `docs/adr/ADR-017-contrato-1.0.md`: emenda que permite a 2.0 sem quebra de contrato; a próxima quebra passa a ser numa 3.0.
- `AGENTS.md`: a frase "só numa 2.0" passa a dizer 3.0.
- `docs/roadmap.html`: a visão multi-CLI e a 2.0.0.
- `README.md`, `docs/tutorial.html`, `docs/glossario.md`, `CHANGELOG.md`: uso e termos.
- `dist/`: gerado por `go run ./cmd/dh build`.
