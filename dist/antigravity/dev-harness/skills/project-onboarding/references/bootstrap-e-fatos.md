# Bootstrap do repositório e linha de referência do arquivo de fatos

Trecho movido de `SKILL.md` para ficar abaixo do limite de 24000 bytes por `SKILL.md` (adapter `antigravity`, ADR-019). O texto é o mesmo.

## Bootstrap do repositório

Segunda fase opcional de `/dh-setup`, rodada só quando o dono aceita ou passa `bootstrap`, e nunca num repositório vazio (`git ls-files | head -n 1` sem saída): ali o setup não despacha o `repo-scout` e registra `repositório vazio`. Uma execução de `docs-guide` (com `repository-mapping` e esta skill) escreve `<harness dir>/REPO-MAP.md` a partir dos achados somente leitura de `repo-scout`; ele não tem template nem chave em `project.yaml`. O mapa é um ponteiro, nunca uma fonte de verdade: os leitores verificam qualquer afirmação antes de confiar nela.

- Entradas: o sha do `HEAD`, que o Coordenador obtém de uma execução de `qa-verifier` (`git rev-parse HEAD`) e passa no despacho. O redator o copia e não roda git. O redator lê o repositório e não roda código nem scripts do projeto.
- Parada: mais de 15 diretórios de nível superior. Não escreva nada e devolva a contagem ao Coordenador, que pede ao dono para nomear o escopo.
- Idioma: pt-BR, como os outros registros do kit (ADR-011). No máximo 240 linhas; a parte 7 ocupa no máximo 40.
- Toda afirmação cita um caminho relativo. Uma afirmação não verificada é marcada `hypothesis`.
- Partes, em ordem. O título de cada parte é fixo e leva o número desta lista, para não variar de um mapa para outro: o cabeçalho (parte 1) é só o título do arquivo mais a linha de data e sha, sem `##`, e as partes 2 a 7 têm exatamente os títulos `## 2. Estrutura de nível superior`, `## 3. Pontos de entrada e comandos`, `## 4. Arquitetura`, `## 5. Áreas de risco`, `## 6. Convenções` e `## 7. Como provar`.
  1. Cabeçalho: data e o sha do `HEAD` vindo do despacho.
  2. `## 2. Estrutura de nível superior`: uma linha por diretório.
  3. `## 3. Pontos de entrada e comandos`: como rodar, testar, lintar e compilar, com a origem de cada comando.
  4. `## 4. Arquitetura`, em no máximo 15 linhas: principais componentes e como se conectam.
  5. `## 5. Áreas de risco`: caminhos onde uma mudança exige cuidado extra, com o motivo.
  6. `## 6. Convenções`, com a linha `Convenções: ver FACTS.md`, e nada mais: as convenções que o código mostra não ficam no mapa. O redator as devolve ao Coordenador como candidatos a fato (bloco `## Fatos candidatos` da resposta, no máximo 5, no formato da seção "Fatos candidatos" de `repository-mapping`, cada um com evidência `caminho:linha` que ele leu), e o Coordenador os grava no `FACTS.md` com `dh memory write --file FACTS.md` (PRD-035, R26). O redator nunca escreve o `FACTS.md`.
  7. `## 7. Como provar`: de 5 a 10 funcionalidades principais, em uma tabela com `Funcionalidade`, `Como chegar` e `O que observar`; para interface, inclua o seletor estável. Traga os dados de teste e o que não dá para verificar localmente. No máximo 40 linhas. Marque `verificado` só o que foi exercitado; o resto é `não verificado`. A parte é derivada e regenerada junto com as partes 1–6; não é curada à mão.
- Uma atualização (`bootstrap` nos argumentos) sobrescreve o arquivo. Este é o único registro que `/dh-setup` pode sobrescrever, porque o mapa é dado derivado. No modo `repo`, versionar o harness dir é decisão do time; o kit não exige.
- As lacunas abertas do §7 viram pendências curtas no `MEMORY.md` › "Pendências, bloqueios e próximo passo", uma por lacuna e no máximo 1.200 caracteres cada; a tabela completa de 10 itens não é copiada para o `MEMORY.md`, e o arquivo continua com o teto de 40.000 bytes (PRD-032, R7).

## Linha de referência do arquivo de fatos

Parte de `/dh-setup`, depois do perfil e nos dois modos do harness dir (PRD-035, R22 a R25). O Coordenador pergunta ao dono, uma vez, se acrescenta ao arquivo de instruções do projeto uma linha que aponta para o `FACTS.md`. Sem o sim explícito do dono, o setup não toca o arquivo, e um não ou o silêncio não são um sim.

- A linha, no modo `repo` (o caminho é relativo; versionar o harness dir é decisão do time; o kit não exige):

```
Fatos do sistema: .harness/FACTS.md (dica com evidência; o código vence).
```

- A linha, no modo `global` (sem caminho: o arquivo fica fora do repositório):

```
Fatos do sistema: mantidos pelo dev-harness fora deste repositório; caminho em "dh harness-path --json" (campo harness) mais FACTS.md.
```

- Onde ela vai: no `AGENTS.md`, quando o projeto o tem; senão no `CLAUDE.md`, quando o projeto o tem; quando não há nenhum dos dois, o Coordenador pergunta se cria um `AGENTS.md` mínimo só com essa linha, e sem o sim do dono o setup não cria arquivo nenhum. Acrescente a linha ao fim do arquivo, sem reescrever nenhuma outra linha.
- Idempotência: quando o arquivo já tem uma linha que começa com `Fatos do sistema:`, não acrescente outra, seja qual for o texto dela; reporte em "Deixado intacto". A escrita é do Coordenador (escrita trivial de texto, ADR-018), que relê o arquivo depois de escrever.
- Nunca inclua o `FACTS.md` por `@import` em arquivo de instruções nenhum: ele não deve ser carregado em toda sessão.
- No modo `global`, o bloco gerado `<!-- dh:facts:inicio -->` a `<!-- dh:facts:fim -->` com as armadilhas fica desligado: o setup não o escreve. Um PRD próprio pode ligá-lo depois.
- Não crie o `FACTS.md` no setup: o arquivo nasce na primeira gravação de candidatos pelo Coordenador. No modo `none` não há harness dir, então não há arquivo nem linha. O mesmo sim cobre também a linha `Como provar cada parte:` e a linha `Riscos do projeto:` das seções seguintes; não faça uma segunda pergunta.

