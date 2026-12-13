---
name: triage
description: Use quando o Coordenador receber um pedido do dono e precisar escolher o nível (investigação, perguntar, simples ou completo) antes de despachar qualquer agente, quando uma mudança pequena sem veto precisar do verificador cego em vez do fluxo completo, quando o dono escrever "simples" ou "completo", ou quando o diff do builder do nível simples passar do limite. Não use para o conteúdo do trabalho em si, nem para decidir a profundidade dos testes (`regression-testing`).
author: malka
metadata:
  provenance: authorial
  sources: ["dev-harness PRD 440 section 3", "ADR-020", "ADR-018", "dev-harness coordinator agent", "dev-harness qa-verifier agent"]
---

# Triagem por nível

## Visão geral

Todo pedido recebe um de quatro níveis antes do primeiro despacho. Só o Coordenador classifica; o mod do Claude Code apenas proíbe "simples" quando acha palavra de veto no pedido ou limite estourado no diff, e nunca escolhe o nível. Na dúvida, completo.

| Nível | O que acontece | Agentes | Selo |
|---|---|---|---|
| `investigação` | Pergunta factual de leitura. Você responde por leitura barata; área desconhecida chama 1 `repo-scout`. Nunca despacha `builder` | 0 ou 1 | "Respondido por leitura" |
| `perguntar` | Pedido ambíguo, decisão em aberto ou verbo destrutivo sem escopo. Faz perguntas e não despacha ninguém | 0 | "Aguardando resposta" |
| `simples` | 1 `builder` e 1 `qa-verifier` cego. Sem revisor | 2 | "verificado", nunca "revisado" |
| `completo` | O fluxo de `.agents/coordinator.md` (plano, `builder`, `qa-verifier`, revisor) | 3 ou mais | "verificado e revisado" |

## Quando usar

- Chegou um pedido do dono e ainda não houve despacho.
- O dono escreveu "simples" ou "completo" no pedido.
- O diff do `builder` do nível simples saiu do limite, ou o verificador devolveu reprovação ou "caminho crítico tocado: sim".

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
| V5 | Caminho crítico do `review_guide`. Você não o lê: só o `qa-verifier` o lê e devolve "caminho crítico tocado: sim ou não" |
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
Subagentes: builder + verificador sem contexto. Selo final: "verificado" (sem revisão).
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

Cada turno seu relê o contexto inteiro do kit (dezenas de milhares de tokens), então no nível simples o custo vem do número de turnos, não do tamanho das respostas. Chamadas independentes vão juntas, no mesmo turno, e um comando reúne o que couber:

1. **Leitura e triagem, 1 turno:** esta skill e um comando de shell com tudo o que a classificação pede (`sed -n` do alvo, `grep -rn` de chamadores, `dh harness-path --json`, `git rev-parse --short HEAD`), não um comando por pergunta. O `git rev-parse` dá a **base** (`<base>`) que o passo 3 usa.
2. **Registro, 1 turno:** o texto com a linha `Triagem:` e o comando de shell que grava a linha do `TRIAGE.md`; o `builder` só no turno seguinte.
3. **Depois do `builder`, 1 turno:** um comando de shell que roda `git add -N .` (arquivo novo entra no diff sem ser preparado), `git status --short`, `git diff --numstat <base>` e a montagem do brief, em que o próprio comando anexa `git diff <base> >> "$brief"` e imprime o `sha256` e o conteúdo do brief. A `<base>` é a do passo 1, nunca `HEAD` de agora: o `builder` pode ter feito commit, e `git diff` sem base ignora esse commit e subconta arquivos e linhas. Despache o `qa-verifier` com esse conteúdo. Não releia arquivo que o relatório do `builder` já descreve.
4. **Depois do verificador, 1 turno:** um comando de shell com a linha final do `TRIAGE.md` e, em seguida, o relatório final.

## Registro `TRIAGE.md`

`<home>/metrics/<nome>/TRIAGE.md` é uma tabela Markdown com uma linha por registro, escrita só por você, **antes de despachar o `builder`**: o mod lê a última linha para saber o nível em vigor. Sem uma linha válida e recente, o mod presume "simples" e exige o brief cego (abaixo).

- **Caminho.** `<home>` e `<nome>` vêm do campo `metrics` de `dh harness-path --json` (a pasta já montada). Rode a forma `--json`: a simples mostra só o modo. O modo `none` não esvazia o campo (`metrics` vem preenchido sem harness), então não é motivo para pular o registro. Só quando o campo vem vazio, ou quando `dh` não tem `<home>`, pule o registro e diga isso no relatório. Crie a pasta com `mkdir -p` e o cabeçalho (as duas primeiras linhas abaixo) só na criação do arquivo.
- **Colunas**, nesta ordem, sem `|` dentro de uma célula: data, id da tarefa, nível proposto, nível final, motivo ou veto, sinais (arquivos, linhas, chamadores), forçado pelo dono, subida pós-diff, resultado do verificador, modelo da sessão, hash do brief, reaberto.
- **Data**: carimbo ISO 8601 em UTC com hora, `AAAA-MM-DDTHH:MM:SSZ` (`date -u +%Y-%m-%dT%H:%M:%SZ`).
- **Nível**: só `investigação`, `perguntar`, `simples` ou `completo`. Na gravação antes do `builder`, "nível final" é `—` (travessão), assim como toda coluna ainda desconhecida. O mod usa o "nível final" quando é diferente de `—`, senão o "nível proposto".
- **Ao fim do ciclo** (diff conferido, subida, resultado do verificador), grave uma **linha nova** com o nível final e as colunas preenchidas; nunca edite a anterior. O mod sempre lê a última.
- **Subida pós-diff**: `—` quando o nível não subiu (nunca `não`, `nenhuma` ou texto livre: o runner da avaliação lê qualquer outro valor como subida). Quando subiu, escreva o caminho que o diff tocou e o motivo.
- **Só vale a linha cujo carimbo é igual ou posterior ao último pedido do dono na sessão.** Linha velha ou inválida conta como indecidível e o mod presume "simples".
- **Nunca grave o texto do pedido**: só um resumo de uma linha seu. Grave `reaberto` só à mão, quando o dono reabrir a tarefa.

```
| data | id da tarefa | nível proposto | nível final | motivo ou veto | sinais | forçado pelo dono | subida pós-diff | resultado do verificador | modelo da sessão | hash do brief | reaberto |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 2026-12-11T19:04:00Z | T-12 | simples | — | sem veto; 2 arquivos de produção, 15 linhas | 2 arquivos, 15 linhas, 1 chamador | não | — | — | sonnet | — | — |
```

## Brief do verificador cego

O `qa-verifier` do nível simples recebe só estas quatro seções, nesta ordem e com estes títulos, e nada além delas (sem relato do `builder`, plano, conversa ou raciocínio seu):

```
## Pedido original
<o texto do dono, palavra por palavra>
## Critério de aceite
<o critério que você escreveu na triagem>
## Base
<commit base: só uma referência simples do git, como `abc1234`, `main` ou `HEAD~1`; o mod nega o brief com texto ou opção aqui>
## Diff
<o diff e a referência do commit resultado (ex.: `abc1234`); este não é o hash do brief>
```

Grave o hash do brief na coluna "hash do brief", na linha do fim do ciclo, para auditar vazamento. O valor é **só** o `sha256` do texto exato enviado ao verificador, em 64 caracteres hexadecimais minúsculos: sem prefixo, sem comentário e nunca o hash do diff ou do commit. Para obtê-lo, grave o brief num arquivo fora do repositório, calcule o hash dele e envie ao verificador o conteúdo desse mesmo arquivo, sem retocar o texto depois:

```
brief=$(mktemp) && cat > "$brief" <<'EOF'
## Pedido original
...
EOF
sha256sum "$brief" | cut -d' ' -f1   # macOS: shasum -a 256 "$brief" | cut -d' ' -f1
```

Na linha da triagem, antes de o brief existir, a coluna fica `—`. Valor ausente ou fora desse formato é erro de registro ("formato inválido"); só um hash bem formado que não bate com o brief enviado conta como vazamento. O `qa-verifier` responde passou ou falhou por critério e "caminho crítico tocado: sim ou não" (modo cego, `.agents/qa-verifier.md`).

## Selo e relatório

- Selo do simples: "verificado". Nunca escreva "revisado" num pedido simples. Um verificador independente conferiu o diff contra o pedido e o critério; ninguém revisou o código.
- O estado do relatório continua `verified`, com o campo `nível: simples`. Não existe estado novo.
- Forçado pelo dono: "verificado (simples, forçado pelo dono contra V<n>)".

## Verificador que reprova

1. A primeira reprovação volta ao `builder` uma vez.
2. Um **novo** `qa-verifier` cego (outra instância, mesma entrada com o diff atualizado) faz a segunda passagem.
3. A segunda reprovação sobe a completo sem perguntar ao dono; o histórico das falhas vai para o `TRIAGE.md`.

O teto é de 2 `builders` e 2 verificadores no total, nunca em paralelo.

## Subida pós-diff

Quando o `builder` termina, o mod confere o diff real e trava o selo simples se: passou de 3 arquivos ou 40 linhas de produção (2 arquivos ou 40 linhas de texto); casa com caminho de migração ou esquema (V2), de kit, contrato ou hooks (V4), de infra (V8); ou traz nas linhas adicionadas credencial, token, exec, sql, spawn, mutex ou goroutine (V1, V3). O V5 sobe quando o verificador devolve "caminho crítico tocado: sim". O nível só sobe, nunca desce. Ao subir, escreva a linha "Subi de SIMPLES para COMPLETO: ..." e despache o revisor.

Um veto que o dono aceitou ao forçar "simples" não sobe o nível; tamanho, outro veto ou V5 sobem.

## Texto trivial do ADR-018

Texto que cabe nas quatro condições do ADR-018 continua com você, sem `builder`; a linha diz "SIMPLES (texto trivial, escrita do coordenador)". Quando esse texto entra num PR, vale a verificação simples: gate verde, `qa-verifier` cego com a conferência de caminho crítico do item 9, sem revisor, selo "verificado".

## Erros comuns

- Escrever a linha do `TRIAGE.md` depois de despachar o `builder`: o mod já presumiu simples.
- Mandar ao verificador cego o relatório do `builder` "para ajudar".
- Deixar a linha `Triagem:` fora do relatório final porque a primeira resposta a trouxe, ou porque ela nunca teve texto.
- Tratar a palavra de veto como decisão: ela só proíbe "simples"; perguntar e investigação seguem as regras 1 e 2.
- Reclassificar para baixo depois de uma subida.
