# ADR-014 · Limpeza automática de worktree no fim do fluxo

| Campo | Valor |
|---|---|
| Status | aceito |
| Data | 2026-12-03 |
| Decisor | Daniel Malka (cartão 313, decisão 8 de 2026-12-03) |
| Origem | classificação das regras do `AGENTS.md` (cartão 313, v1.1, pergunta 8) |
| Reversibilidade | barata: é prosa do Coordenador e de `/dh:build`, sem código |
| Relação | substitui o ADR-008 D6 na remoção e na varredura; a falha na criação do D6 continua valendo |

## 1. Contexto

- Pergunta: no fim de um fluxo, o Coordenador oferece a limpeza de worktree item a item, ou a faz sozinho?
- Forças: worktree acumulado ocupa disco e confunde a retomada; a oferta item a item custa uma rodada com o dono em todo fluxo; descartar trabalho não mesclado sem critério pode apagar o que outra sessão ainda usa.
- Até aqui: a limpeza era uma oferta, nunca automática, e nada saía sem o sim do dono (decisão de 2026-11-04; ADR-008 D6).

## 2. Opções consideradas

| Dimensão | A · limpeza automática com critério de defasado | B · manter a oferta item a item |
|---|---|---|
| Rodadas com o dono | nenhuma | uma por fluxo |
| Risco de perder trabalho | baixo: alteração não commitada nunca sai, e o sha da ponta fica no `MEMORY.md` | nenhum |
| Acúmulo de worktree | não acumula | acumula quando o dono adia a escolha |

## 3. Decisão

- Escolhida: A.
- Worktree é efêmero e nunca é versionado.
- Mesclado (ponta ancestral da branch padrão ou igual ao head de PR mesclado; `git branch -d` sozinho não prova): o Coordenador remove o worktree e a branch local sem perguntar.
- Defasado (sem PR aberto e sem commit há mais de 7 dias, ou PR fechada sem merge): o Coordenador descarta sem perguntar, depois de gravar no `MEMORY.md` a branch e o sha da ponta, para recuperar pelo sha.
- Worktree com alteração não commitada nunca é descartado, e vale "nunca `--force`" em `git worktree remove`.
- A limpeza roda só no fim de um fluxo; o `/dh:resume` não varre worktrees.
- Motivo decisivo: o dono não quer responder uma lista em todo fluxo, e o critério de defasado mais o sha gravado tornam o descarte recuperável.
- Descartada: B, porque mantém a rodada com o dono que a decisão de 2026-12-03 tirou.

## 4. Consequências

- Fica mais fácil: o checkout não acumula worktrees, e o fim do fluxo não espera o dono.
- Fica mais difícil: recuperar um defasado descartado exige o sha gravado no `MEMORY.md` (`git branch <nome> <sha>` enquanto o objeto existir).
- Dívida assumida: o critério de 7 dias usa a data do último commit; trabalho parado há mais tempo e sem PR, mas ainda desejado, sai e volta pelo sha.
- Contratos afetados: `.agents/coordinator.md` (item 9), `.commands/build.md` ("Worktree", "Limpeza"), `.commands/auto.md` (passo `cleanup`), `.commands/resume.md`, `docs/tutorial.html`, `AGENTS.md`.

## 5. Validação

- Check que prova que funciona: leitura dos cinco contratos acima, sem frase que ainda peça o sim do dono para a limpeza; `dh validate .`.
- Sinal de que está falhando: worktree com alteração não commitada removido; defasado descartado sem a linha de branch e sha no `MEMORY.md`; `/dh:resume` removendo worktree.

## 6. Revisar quando

- Um descarte automático apagar trabalho que o dono queria (vira incidente no `RISKS.md`).
- O kit ganhar uma trava em runtime para `git worktree remove`.
