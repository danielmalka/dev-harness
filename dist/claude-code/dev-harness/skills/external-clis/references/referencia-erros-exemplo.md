# Referência rápida, erros comuns e exemplo

Trecho movido de `SKILL.md` para ficar abaixo do limite de 24000 bytes por `SKILL.md` (adapter `antigravity`, ADR-019). O texto é o mesmo.

## Referência rápida

- Um comando, a primeira palavra é o binário; flags e entrada do prompt vêm da receita; compare o congelamento depois de toda chamada.
- Os passos ficam em prosa nesta skill, sem subcomando `dh`. Promova a um `dh review run` só quando uma chamada precisar de kill ou de nova rodada manual dentro de um lote (decisão do dono, 2026-10-21; regra movida do `AGENTS.md`, cartão 313, 2026-12-03).
- O resultado é o sinal de veredito da etapa, nunca o código de saída. `not-run`: uma classe, sem rodada, sem nova tentativa, dono avisado de imediato.

## Erros comuns

| Erro | Por que prejudica | Em vez disso |
| --- | --- | --- |
| Montar o pacote de contexto com um `pathspec` de diretório, como `git show <sha> -- 'evals/cases/*/graders'` | O git casa arquivos, não diretórios: o comando tem sucesso com um diff vazio e o revisor julga em silêncio um escopo que nunca foi enviado (medido em 2026-09-22) | Case arquivos (`'evals/cases/*/graders/*'`) e confira o tamanho em bytes do pacote antes de enviá-lo |
| Deixar de fora a cláusula, o bloco "Ler é permitido" ou o contrato de veredito, ou pô-los só na instrução de despacho | O ambiente de execução não faz cumprir uma restrição declarada fora do corpo do prompt (RISK-001), e uma CLI real escreve o próprio formato de veredito | Copie os blocos literalmente para o texto do prompt; uma chamada de planejamento segue "A chamada de planejamento" |
| Tratar saída 0 como aprovação, ou deixar um revisor rodar `commands.build` | Texto de ajuda, um preâmbulo e uma operação nula e silenciosa saem todos com 0; um build pode reescrever artefatos versionados como `dist/` | Leia o sinal de veredito da etapa; a cláusula permite só `commands.test`/`commands.lint` |
| Chamar o clone de isolado, seguro ou sandbox, ou supor que um binário sem flag somente leitura não pode tocar o espaço de trabalho | A CLI roda como o mesmo usuário e alcança a máquina por caminho absoluto | Diga como é: clone descartável; escritas fora dele são detectadas na árvore viva, nunca impedidas; escritas fora do projeto não são detectadas |
| Repetir por conta própria uma chamada `not-run`, ou aprovar por omissão | Uma nova tentativa esconde a falha do dono; um revisor omitido não é uma aprovação | Reporte a classe e o motivo; o Coordenador decide |

## Exemplo

Uma etapa `code` lista `["claude", "cli:codex/<slug>"]`. O delegado resolve `codex`, monta o prompt a partir do corpo de `.agents/reviewer.md` (modo `code`), do texto da skill `code-review`, do diff e dos blocos acima, escreve-o em disco, congela a árvore viva, roda `codex exec --skip-git-repo-check -s read-only -m <slug> - < prompt.md`, recompara o congelamento e lê a resposta atrás de `Status da revisão:` sob `## Veredito`. Achado: esse é o veredito. Saída 0 sem seção `## Veredito`: `not-run`, classe `no_signal`, nenhuma rodada gasta.

Uma etapa `document` lista `["claude", "cli:grok/<slug>"]`. `grok` não tem modo somente leitura, então o delegado segue a ordem de clone de `live-tree-freeze.md` (congelar, criar e casar o clone, congelar o clone, escrever o prompt, chamar `grok --always-approve --cwd "<clone>" --prompt-file "<prompt>"`, recomparar o clone, comparar e reverter a árvore viva, remover o clone e o diretório de congelamento). Uma diferença em qualquer das comparações é `not-run`, `tree_changed`; um clone que não pôde ser casado é `isolation_unavailable`. A resposta acrescenta `clone removed: <path>`.

