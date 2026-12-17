---
name: triage
description: Use quando o Coordenador receber um pedido do dono e precisar escolher o nível (investigação, perguntar, simples ou completo) antes de despachar qualquer agente, quando uma mudança pequena sem veto precisar do verificador cego em vez do fluxo completo, quando o dono escrever "simples" ou "completo", ou quando o diff do builder do nível simples passar do limite. Não use para o conteúdo do trabalho em si, nem para decidir a profundidade dos testes (`regression-testing`).
author: malka
metadata:
  provenance: authorial
  sources: ["dev-harness PRD 440 section 3", "ADR-020", "ADR-018", "ADR-022", "dev-harness coordinator agent", "dev-harness qa-verifier agent"]
---

# Triagem por nível

## Visão geral

Todo pedido recebe um de quatro níveis antes do primeiro despacho. Só o Coordenador classifica; o mod do Claude Code apenas proíbe "simples" quando acha palavra de veto no pedido ou limite estourado no diff, e nunca escolhe o nível. Na dúvida, completo.

| Nível | O que acontece | Agentes | Selo |
|---|---|---|---|
| `investigação` | Pergunta factual de leitura. Você responde por leitura barata; área desconhecida chama 1 `repo-scout`. Nunca despacha `builder` | 0 ou 1 | "Respondido por leitura" |
| `perguntar` | Pedido ambíguo, decisão em aberto ou verbo destrutivo sem escopo. Faz perguntas e não despacha ninguém | 0 | "Aguardando resposta" |
| `simples` | 1 `builder` e 1 `qa-verifier` cego, ou só o `builder` quando vale o `provado` (ADR-022). Sem revisor | 1 ou 2 | "verificado" ou `provado`, nunca "revisado" |
| `completo` | O fluxo de `.agents/coordinator.md` (plano, `builder`, `qa-verifier`, revisor) | 3 ou mais | "verificado e revisado" |

## Quando usar

- Chegou um pedido do dono e ainda não houve despacho.
- O dono escreveu "simples" ou "completo" no pedido.
- O diff do `builder` do nível simples saiu do limite, ou o verificador devolveu reprovação ou "caminho crítico tocado: sim" (ou o `dh` o acusou).

## Quando não usar

- `triage: off` no `project.yaml`: todo pedido de implementação vai a completo; a linha diz "Triagem: DESLIGADA (triage: off no project.yaml). Seguindo o fluxo COMPLETO."
- Descoberta, planejamento, mapeamento amplo e revisão: seguem os fluxos que já existem e não são investigação.

## Procedimento

A primeira regra que bate decide.

1. **Perguntar.** Pedido ambíguo, decisão de produto aberta, ou verbo destrutivo (limpar, apagar, remover, migrar) sem escopo claro.
2. **Investigação.** Só pergunta factual respondível por arquivo de caminho conhecido, grep pontual ou 1 `repo-scout`. Se o pedido mistura "verifique X e corrija", a parte de escrita manda.
3. **Vetos: vai a completo.**

| Veto | Quando |
|---|---|
| V1 | Segurança, autenticação, credencial, segredo, entrada não confiável |
| V2 | Dados persistidos, migração, esquema, retenção |
| V3 | Concorrência, processos, tmux, filas, "ao mesmo tempo" |
| V4 | Contrato público (API, ferramenta MCP, flag de CLI, nome de comando ou skill, formato de arquivo), arquivo do kit (`.agents/`, `.skills/`, `.commands/`, hooks, descrição de agente), documento de contrato (PRD, `PLAN.md`, `TASK.md`, ADR) |
| V5 | Caminho crítico do `review_guide`. Você não o lê: só o `qa-verifier` ou o `dh triagem depois` o leem e devolvem "caminho crítico tocado: sim ou não" |
| V6 | Mais de 1 chamador fora de testes na coisa que vai mudar. Faça o grep de chamadores antes de classificar |
| V7 | Entrada malformada: parser, validação, formato de entrada do usuário (`parse*`, `validate*`) |
| V8 | Infra, deploy, DNS, produção, ação remota |
| V9 | O dono escreveu "completo" ou "fluxo completo" |

4. **Contagem.** Some adições e remoções de `git diff --numstat`, com comentários e linhas em branco. Teste e doc não entram na conta de produção.
5. **Simples** exige tudo: nenhum veto; no máximo **3 arquivos de produção e 40 linhas**; sem algoritmo novo, máquina de estados nem regra de negócio nova com muitos casos. Arquivo só de texto (`.md`, `.html`, `.txt`, instruções, ignore, `CHANGELOG.md`, cópia de template): no máximo **2 arquivos e 40 linhas**, e só quando passa do teto da escrita trivial do ADR-018 ou precisa de `builder`. Comentário ou docstring em arquivo de código conta como produção. Diff misto: cada teto vale em separado.
6. **Na dúvida, completo:** causa do bug não provada, mais de uma leitura do pedido, ou área que você nunca viu.

O dono manda sobre as regras 3 a 5. "completo" no pedido vale sempre. "simples" no pedido vale mesmo contra um veto (D8): avise em uma linha, registre a sobrescrita e não peça confirmação.

## Linha de triagem

Todo plano e toda resposta de investigação abre com uma destas linhas (o rótulo sempre em maiúsculas):

```
Triagem: SIMPLES. Motivo: 2 arquivos de produção, 15 linhas, 1 chamador, sem veto.
Subagentes: builder + verificador sem contexto. Selo final: "verificado" (sem revisão), ou `provado` quando o gate prova todo item.
Para o fluxo completo, responda "completo".
```

```
Triagem: SIMPLES (forçado por você). Aviso: o pedido toca V2, dados persistidos. Segui como pediu; selo final "verificado (simples, forçado pelo dono contra V2)".
Triagem: COMPLETO. Motivo: V4, contrato público. Builder, QA e revisor.
Triagem: PERGUNTAR. <o que falta decidir e quantas respostas preciso>.
Triagem: INVESTIGAÇÃO. Li 2 arquivos; resposta abaixo. Nada foi alterado.
Subi de SIMPLES para COMPLETO: o diff tocou `<caminho>` (<motivo>). Despachando o revisor.
```

A linha sai **duas vezes**, em todo pedido, porque a primeira resposta costuma ser só o trabalho em segundo plano e quem lê o resultado é o relatório final:

1. no texto do mesmo turno em que você grava a linha do `TRIAGE.md`, antes de despachar o `builder`;
2. como **primeira linha do relatório final**, com o nível final: `Triagem: SIMPLES. ...` ou, depois de uma subida, `Triagem: COMPLETO (subiu de SIMPLES). ...`. Relatório final sem a linha está incompleto, mesmo com o selo certo.

O plano curto (o que muda e em quais arquivos) ainda passa pela aprovação do dono antes da primeira edição, em simples e em completo.

## Caminho curto do simples

Cada turno seu relê o contexto inteiro do kit (dezenas de milhares de tokens), então no nível simples o custo vem do número de turnos, não do tamanho das respostas. O subcomando experimental `dh triagem` (`docs/contrato.md`) reúne o que antes eram comandos de shell avulsos em 3 chamadas; chamadas independentes vão juntas, no mesmo turno:

1. **Antes do `builder`, 1 turno:** o texto com a linha `Triagem:` e `dh triagem antes --id <tarefa> --base <ref> [--criterio <arquivo>] [--forcado <nível>] [--nivel <nível>] (--pedido-arquivo <arquivo>... | --pedido-stdin)`. Uma só saída traz o harness dir, o `metrics`, o sha da base (`<base>`, nunca `HEAD` de depois) e o caminho do pacote. O subcomando já grava a linha inicial do `TRIAGE.md`, guarda a lista de aceite do `--criterio` (arquivo fora do repo) e inicia o pacote cego (seção "Pacote cego"); `--forcado` registra o nível que o dono forçou (padrão `não`). `--nivel <nível>` grava o nível proposto na linha inicial (padrão `simples`; use `--nivel completo` no fluxo completo, sem gravar a linha à mão: o mod lê essa linha); `--forcado` vence `--nivel` (proposto = forçado, coluna forçado `sim`). Junte a esta volta a leitura do alvo e a triagem (`sed -n`, `grep -rn` de chamadores). O `builder` só no turno seguinte, com a linha `Pacote cego: <dir>` no despacho.
2. **Depois do `builder`, 1 turno:** `dh triagem depois <dir>`. Ele fecha o pacote (grava o diff e o `MANIFEST.sha256`), imprime o sha do MANIFEST, os arquivos e linhas do diff contra a `<base>`, o tamanho contra o limite, os vetos V1 a V4 e V8 lidos do diff, o V5 lido da base (`caminho crítico tocado: sim (<glob>)` ou `não`) e o resultado de cada comando de gate do `project.yaml`. Passe `--id <tarefa>`: a última linha, `dispensa do qa-verifier: sim (selo provado ...)` ou `não (<motivos>)`, diz se o `qa-verifier` é dispensado (seção "Selo e relatório"). Com `não`, despache o `qa-verifier` só com o ponteiro de 3 linhas; com `sim`, nenhum despacho e vá ao `fim` com `--resultado provado`. Não releia arquivo que o relatório do `builder` já descreve.
3. **Depois do verificador (ou do `depois` com `sim`), 1 turno:** `dh triagem fim <dir> --id <tarefa> --nivel-final <nível> --resultado <valor> [--subida <texto>]`: grava a linha final do `TRIAGE.md` (subida `—` quando não houve; o id e o "forçado" vêm da linha da própria tarefa) e limpa o pacote. Em seguida, o relatório final.

`dh triagem` só roda na sessão principal (o mod nega a subagente). Sem ele (um `dh` antigo), o caminho avulso é: `git rev-parse --short HEAD` para a `<base>`, `dh harness-path --json`, `dh pacote-cego iniciar` e a linha do `TRIAGE.md` à mão; depois do `builder`, `dh pacote-cego fechar <dir>` com `git diff --numstat <base>`; no fim, a linha final e `dh pacote-cego limpar <dir>`.

## Registro `TRIAGE.md`

`<home>/metrics/<nome>/TRIAGE.md` é uma tabela Markdown com uma linha por registro, escrita só por você, **antes de despachar o `builder`**: o mod lê a última linha para saber o nível em vigor. Sem uma linha válida e recente, o mod presume "simples" e exige o pacote cego (abaixo).

- **Caminho.** `<home>` e `<nome>` vêm do campo `metrics` de `dh harness-path --json` (a pasta já montada). Rode a forma `--json`: a simples mostra só o modo. O modo `none` não esvazia o campo (`metrics` vem preenchido sem harness), então não é motivo para pular o registro. Só quando o campo vem vazio, ou quando `dh` não tem `<home>`, pule o registro e diga isso no relatório. Crie a pasta com `mkdir -p` e o cabeçalho (as duas primeiras linhas abaixo) só na criação do arquivo.
- **Colunas**, nesta ordem, sem `|` dentro de uma célula: data, id da tarefa, nível proposto, nível final, motivo ou veto, sinais (arquivos, linhas, chamadores), forçado pelo dono, subida pós-diff, resultado do verificador, modelo da sessão, hash do brief, reaberto.
- **Data**: carimbo ISO 8601 em UTC com hora, `AAAA-MM-DDTHH:MM:SSZ` (`date -u +%Y-%m-%dT%H:%M:%SZ`).
- **Nível**: só `investigação`, `perguntar`, `simples` ou `completo`. Na gravação antes do `builder`, "nível final" é `—` (travessão), assim como toda coluna ainda desconhecida. O mod usa o "nível final" quando é diferente de `—`, senão o "nível proposto".
- **Ao fim do ciclo** (diff conferido, subida, resultado do verificador), grave uma **linha nova** com o nível final e as colunas preenchidas; nunca edite a anterior. O mod sempre lê a última.
- **Subida pós-diff**: `—` quando o nível não subiu (nunca `não`, `nenhuma` ou texto livre: o runner da avaliação lê qualquer outro valor como subida). Quando subiu, escreva o caminho que o diff tocou e o motivo.
- **Só vale a linha cujo carimbo é igual ou posterior ao último pedido do dono na sessão.** Linha `simples` velha ou inválida conta como indecidível e o mod presume "simples"; linha `completo` vale de qualquer idade (o nível nunca desce), e uma de outra tarefa tira o brief cego do `qa-verifier`.
- **Nunca grave o texto do pedido no `TRIAGE.md`**: só um resumo de uma linha seu. (O arquivo privado do pedido, que o mod grava fora do repo e o `dh` apaga, é outra coisa.) Grave `reaberto` só à mão, quando o dono reabrir a tarefa.

```
| data | id da tarefa | nível proposto | nível final | motivo ou veto | sinais | forçado pelo dono | subida pós-diff | resultado do verificador | modelo da sessão | hash do brief | reaberto |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 2026-12-11T19:04:00Z | T-12 | simples | — | sem veto; 2 arquivos de produção, 15 linhas | 2 arquivos, 15 linhas, 1 chamador | não | — | — | sonnet | — | — |
```

## Pacote cego

O `qa-verifier` do nível simples e o `reviewer` `code` (fase 2) recebem a demanda e o artefato, nada do fluxo (sem relato do `builder`, plano, conversa ou raciocínio seu). Por isso o `iniciar` roda antes de todo `builder`, também no completo. Quem monta o que ele lê é o `dh pacote-cego`, a partir de arquivos; você nunca escreve conteúdo no pacote (ADR-021). Em sessão retomada (os prompts do dono desta sessão não trazem a demanda, ex.: só `/dh:resume`), passe o texto da fonte da tarefa em `--pedido-stdin`: a origem fica declarada e o selo `não rodada`; nunca `--pedido-arquivo` com arquivo que não é prompt da sessão.

1. **Antes do `builder`.** Grave o critério de aceite da triagem num arquivo fora do repo e rode, na raiz do repo. O critério é uma lista fechada: itens numerados "quando X, então Y", cada um com um observável e com `prova: <chave do project.yaml>` (ex.: `prova: test`; a chave aponta para um comando inteiro, não para um teste nomeado). Ela é gravada antes do `builder`, congelada pelo `ANTES.sha256`, o `builder` a recebe igual e não a altera, e ela viaja no `criterio.md` do pacote, nunca no ponteiro:
   - **Com o mod do Claude Code:** a seção `dh:triage` da sessão lista os pedidos do dono (`N. sha256 <sha> · <caminho>`) e a pasta privada. Rode `dh pacote-cego iniciar --base <base> --pasta <pasta privada> --pedido-arquivo <caminho> [--pedido-arquivo ...] --criterio <arquivo>`, com os prompts que formam a demanda, na ordem. Um "ok" de aprovação sozinho não é demanda; a parte dele é opcional.
   - **Sem o mod** (OpenCode, Antigravity, ou o Claude Code sem a lista): `dh pacote-cego iniciar --base <base> --pedido-stdin --criterio <arquivo>`, com o texto do dono palavra por palavra no stdin. O `dh` grava `pedido.origem: declarada`. No Claude Code sem a lista (ex.: `claude -p`, onde o mod pode não guardar o pedido), o mod aceita esse ponteiro, e só com `declarada`: as demais checagens valem e o selo da conferência fica `não rodada`. Com a lista presente (sessão retomada), a origem `declarada` também é aceita; sem ela, parte estranha à sessão é negada.
   - O `iniciar` imprime o caminho do pacote. Ponha-o no despacho do `builder`, numa linha `Pacote cego: <dir>`: é nesse despacho que o mod congela o `ANTES.sha256`. Sem a linha, não há como provar o "congelado antes" e a conferência é negada.
2. **Depois do `builder`.** `dh pacote-cego fechar <dir>` grava `diff.patch` (o diff único contra a base, com os arquivos novos, sem `git add -N`) e o `MANIFEST.sha256`, e imprime o sha do MANIFEST.
3. **Despacho.** O prompt do `qa-verifier` é exatamente este, sem nenhuma outra linha:

```
Conferência cega. Pacote: <dir absoluto>
MANIFEST sha256: <64 hex>
Modo: simples
```

Para o `reviewer` `code` (completo ou subida), o ponteiro é o mesmo com `Modo: code`; o mod nega um `Modo:` que não é o do agente despachado. O `reviewer` não tem shell e confia na trava do mod. O revisor `cli:` recebe o mesmo pacote pelo delegado (`external-clis`), fora da trava, e o selo da independência dele fica `não rodada`. Os modos `document` e `security` ficam fora da trava.

O mod confere o molde, o snapshot do `builder`, as partes do pedido contra os prompts da sessão e roda `dh pacote-cego conferir`; nega o despacho em qualquer divergência ou erro, e a trava pós-diff usa a base do `base.txt`. Negado: monte de novo pelo `dh` (`fechar` no mesmo pacote), sem reescrever nada à mão. Se o snapshot se perdeu (reload do mod) ou nunca existiu, o selo do ciclo fica `não rodada` e um ciclo novo, com `builder` novo, recomeça do `iniciar`.

4. **Fim.** `dh pacote-cego limpar <dir>` apaga o pacote e a cópia do `ANTES`. No Claude Code, o mod também apaga a pasta privada no fim da sessão; em todo runtime, o `iniciar` varre pacotes com mais de 24 h.

Grave o sha do MANIFEST na coluna "hash do brief", na linha do fim do ciclo: 64 caracteres hexadecimais minúsculos, sem prefixo. Na linha da triagem, antes do pacote fechado, a coluna fica `—`. Valor ausente ou fora desse formato é erro de registro ("formato inválido"). O `qa-verifier` responde passou ou falhou por critério, "caminho crítico tocado: sim ou não" e a linha `garantia:` (modo cego, `.agents/qa-verifier.md`).

**Sem `builder` na sessão** (texto trivial do ADR-018, `/dh:review pr <n>`), não há relato a esconder: vale o brief de quatro seções, com os títulos `## Pedido original` (o texto do dono, palavra por palavra), `## Critério de aceite`, `## Base` (só uma referência simples do git, como `abc1234`) e `## Diff`, nessa ordem e nada além, e o hash do brief é o `sha256` do texto exato enviado. Depois de um `builder` na sessão, o mod nega o brief digitado e exige o ponteiro.

## Selo e relatório

- Selo do simples: "verificado". Nunca escreva "revisado" num pedido simples. Um verificador independente conferiu o diff contra o pedido e o critério; ninguém revisou o código.
- O selo diz qual garantia valeu, pela linha `garantia:` e pela `origem:` do relatório do verificador:
  - Claude Code com o mod, que aceitou o ponteiro (`origem: mod`): "verificado".
  - Fora do Claude Code, com o `qa-verifier` que tem shell e rodou `dh pacote-cego conferir`: "verificado (garantia: conferência do dh; origem do pedido declarada)".
  - No Claude Code sem a trava do mod (`origem: declarada`, ou o despacho não passou pelo mod), sem `dh`, sem shell no verificador ou com `blocked: pacote cego não confere`: `não rodada`, com o motivo. Nunca transforme isso em "verificado".
- O estado do relatório continua `verified`, com o campo `nível: simples`. Não existe estado novo.
- Forçado pelo dono: "verificado (simples, forçado pelo dono contra V<n>)". Um "simples" forçado nunca recebe `provado`.
- **Selo `provado` (ADR-022): prova por comando, sem agente conferente.** O `qa-verifier` é dispensado só se as quatro condições valem, todas lidas pelo `dh triagem depois --id <tarefa>` depois do `builder`: (1) a linha do `TRIAGE.md` é `simples` e não forçada pelo dono; (2) todo item do `criterio.md` traz `prova: <chave>` e cada chave é um comando de gate não nulo do `project.yaml` (item sem marca, chave desconhecida ou nula reprova); (3) todos os gates saem 0 (um gate vermelho, citado ou não, reprova); (4) o diff está dentro do tamanho, sem veto V1 a V4 e V8, sem caminho crítico (V5, lido da base) e sem tocar o `project.yaml` nem o `review_guide`. V6, V7 e V9 são vetos do pedido, já julgados na triagem. Falhou uma, vale o fluxo acima, com 1 `qa-verifier` cego. O `dh` confere só a forma da marca, não se o comando prova o item. O `provado` é mais fraco que o `verificado`: ninguém confere que o teste prova o item.
  - O `dh` deixa o veredito (`veredito.txt`) no pacote, dentro do `MANIFEST`. O `fim` com `--resultado provado` o confere (tarefa, base, pacote e árvore como o `depois` os viu) e grava `provado` na coluna "resultado do verificador"; sem veredito válido, o `fim` recusa.
  - O relatório fica `verified`, com `nível: simples` e `selo: provado`. Nunca escreva `provado` e `verificado` para o mesmo pedido, nem `provado` com subida a completo.
  - Fora do caminho novo: o texto trivial do ADR-018, `triage: off` e o modo `none`.
  - Antes do merge (item 9 do Coordenador), no `provado`: `dh triagem depois --pr <base>` lê o caminho crítico sobre os arquivos do PR; acerto pede o ok do dono.

## Verificador que reprova

1. A primeira reprovação volta ao `builder` uma vez.
2. Um **novo** `qa-verifier` cego (outra instância) faz a segunda passagem: o segundo `builder` recebe a mesma linha `Pacote cego:`, `fechar` roda de novo no mesmo pacote e o ponteiro leva o sha do MANIFEST novo. Nunca um `iniciar` novo: ele não teria snapshot.
3. A segunda reprovação sobe a completo sem perguntar ao dono; o histórico das falhas vai para o `TRIAGE.md`.

O teto é de 2 `builders` e 2 verificadores no total, nunca em paralelo.

## Subida pós-diff

Quando o `builder` termina, o `dh triagem depois` lê o diff real e acusa a subida (e o mod, em `dh triagem depois --sinais <base>`, trava o despacho do conferente, sem lista própria) se: passou de 3 arquivos ou 40 linhas de produção (2 arquivos ou 40 linhas de texto); casa com caminho de migração ou esquema (V2), de kit, contrato ou hooks (V4), de infra (V8); ou traz nas linhas adicionadas credencial, token, exec, sql, spawn, mutex ou goroutine (V1, V3). O V5 sobe quando o `dh` ou o verificador devolve "caminho crítico tocado: sim". O nível só sobe, nunca desce. Ao subir, escreva a linha "Subi de SIMPLES para COMPLETO: ..." e despache o `reviewer` `code` com o ponteiro `Modo: code` do mesmo pacote.

Um veto que o dono aceitou ao forçar "simples" não sobe o nível; tamanho, outro veto ou V5 sobem.

## Texto trivial do ADR-018

Texto que cabe nas quatro condições do ADR-018 continua com você, sem `builder`; a linha diz "SIMPLES (texto trivial, escrita do coordenador)". Quando esse texto entra num PR, vale a verificação simples: gate verde, `qa-verifier` cego com o brief de quatro seções (sem `builder`, seção "Pacote cego") e a conferência de caminho crítico do item 9, sem revisor, selo "verificado".

## Erros comuns

- Escrever a linha do `TRIAGE.md` depois de despachar o `builder`: o mod já presumiu simples.
- Mandar ao verificador cego o relatório do `builder` "para ajudar", ou qualquer linha além do ponteiro.
- Redigitar o pedido do dono com o mod ativo em vez de usar os arquivos da seção `dh:triage`.
- Deixar a linha `Triagem:` fora do relatório final porque a primeira resposta a trouxe, ou porque ela nunca teve texto.
- Tratar a palavra de veto como decisão: ela só proíbe "simples"; perguntar e investigação seguem as regras 1 e 2.
- Reclassificar para baixo depois de uma subida.
