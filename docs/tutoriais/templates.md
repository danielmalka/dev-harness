<a id="quando-usar-cada-template"></a>

# Templates: quando usar cada um

*Catálogo · rascunho*

> Este arquivo é a fonte que se edita; a publicação é [templates.html](templates.html), com as mesmas seções e âncoras. Edite aqui e leve a mudança ao HTML no mesmo commit (o HTML mantém o visual dos docs do kit). O teste `internal/kit/templates_doc_test.go` confere que os dois dizem o mesmo.

Guia de sete dos oito modelos do kit: o que cada um responde, quem escreve, quando abrir e fechar, e como se relacionam. O oitavo, `REVIEW.md`, é o guia de revisão que o `/dh:setup` cria na raiz do projeto, e fica fora deste guia.

<a id="posicionamento"></a>

## 01 · Posicionamento

### O que isto é

Os modelos vivem em `templates/` no kit, numa pasta só e todos em pt-BR (não há subpasta de idioma nem opção de idioma). No projeto consumidor, cada um é copiado para `.harness/` e preenchido. Quatro descrevem trabalho (PRD, Task/Bug, ADR, RFC); três guardam estado (MEMORY, EPOCHAL, RISKS). Este guia diz qual usar, quem escreve, quando abrir e quando fechar.

<a id="regras-que-valem-para-todos"></a>

> Fato, hipótese e decisão ficam marcados como tal. Caminhos relativos ao projeto. Sem segredos, tokens ou caminhos pessoais. Cada critério de aceite é “quando X, então Y” e aponta o cenário ou teste que o prova. Evidência só existe com estado explícito: passou, falhou ou não executado. Typecheck não prova comportamento.
>
> Os três registros de memória são escritos apenas pelo Coordenador. Os demais papéis reportam fatos, evidências e incidentes; não editam `MEMORY.md`, `EPOCHAL.md` nem `RISKS.md`.

> Os comentários HTML dentro dos templates são guia de preenchimento. Saem do arquivo final.

### Como escolher

- **Começa por uma dor de usuário ou de negócio?** PRD. Cada requisito observável vira regra `R<n>` e é coberto por pelo menos um ticket de lane de teste (o `/dh:plan` exige isso). Se o escopo já é claro e cabe em um ticket, pule o PRD e abra o ticket com a story e as regras escritas nele.
- **É uma fatia de trabalho para um agente executar?** Ticket (`TASK.md`), com a story em uma frase e o comportamento no Fluxo. Se não cabe em poucos passos observáveis, divida antes de planejar. Se é um defeito, o mesmo arquivo com a reprodução no Fluxo e o teste de regressão no "Pronto quando".
- **É uma escolha técnica cara de reverter?** ADR. Inclua sempre a opção "manter como está" e a condição de revisão.
- **É uma mudança técnica ampla sem PRD e com impacto além do autor?** RFC, se quiser discussão formal antes. Em desenvolvimento solo com agentes, um ADR com status `proposto` costuma bastar; o RFC é opcional.
- **É estado, histórico ou incidente?** Nenhum dos anteriores. Reporte ao Coordenador, que escreve em `MEMORY.md`, `EPOCHAL.md` ou `RISKS.md`.

<a id="prd"></a>

## 02 · PRD

*Produto · por quê e o quê*

Responde por que fazer e o que entregar, sem dizer como. Um PRD bom pode ser atendido por três desenhos técnicos diferentes. Escreve o dono do produto, com o papel `product-discovery` via `/dh:discover`. Fecha quando as regras e o aceite estão aprovados e, o status só vira `entregue em <data>` quando nenhuma regra ficou "Não honrada" sem uma decisão registrada do dono. Tem quatro seções (Problema, Solução, Regras, Docs) e um apêndice opcional. Escrito em pt-BR, com regras curtas de escrita (ver a skill `requirements-discovery`). Modelo: `templates/PRD.md`.

### Entra

- Dor ou oportunidade sem escopo e aceite claros.
- Problema com evidência, usuários e cenários, resultado com sinal mensurável.
- Regras numeradas (R1, R2, ...), verificáveis, que limitam a solução, e os fluxos documentados que a feature toca.
- Apêndice opcional: alternativas descartadas, riscos e decisões pendentes com dono.

### Fica de fora

- Arquitetura, lib ou fluxo interno. Isso é ADR ou plano.
- Escopo já claro que cabe em um ticket: pule o PRD e abra o ticket com a story e as regras escritas nele.
- Estimativa e prioridade. Ficam no perfil ou no kanban do projeto.

<a id="fluxo"></a>

## 03 · Fluxo novo: do PRD ao ticket

*Produto · sem STORY.md*

Não existe mais `STORY.md`: a story é uma frase dentro do ticket. O PRD nasce no `/dh:discover` e passa pelo `document-validator` (um validador, até `approved` ou duas rodadas) antes de chegar ao dono; o relatório fica em `<documento>.review.md`, ao lado do PRD. Aprovado, o `/dh:plan` o quebra em tickets por lane, e cada regra observável `R<n>` precisa ser citada por um ticket de teste. O `/dh:build` roteia cada ticket pela lane; o ticket de implementação passa por `qa-verifier` e um revisor na primeira entrada (Claude quando `reviewers.code` o lista); uma reentrada da mesma tarefa avança uma entrada configurada, e o de teste só por `qa-verifier`. Com todos aprovados, `/dh:review feature PRD-<n>` faz a revisão final da feature (integração e aderência ao PRD) e termina em `FEATURE APROVADA`, `FEATURE REPROVADA` ou `FEATURE BLOQUEADA`. Ao fechar o lote, o Coordenador escreve a seção "Resumo executado" no fim do PRD e muda o status para `entregue em <data>`, mas só se nenhuma regra `R<n>` ficou "Não honrada" sem uma decisão registrada do dono; caso contrário o PRD não é marcado como entregue. Detalhes: [docs/novo-fluxo-prd.md](../novo-fluxo-prd.md) e [docs/prd/PRD-007-fluxo-prd-e-tickets.md](../prd/PRD-007-fluxo-prd-e-tickets.md).

<a id="task"></a>

## 04 · Task e Bug

*Execução · como executar uma fatia*

O ticket que um agente recebe. Tudo que ele precisa para começar sem perguntar está no arquivo, sem ler o PRD inteiro. Depois do cabeçalho vêm Lane, Story, Fluxo, Regras (cópia literal das `R<n>` do PRD que o ticket honra), Docs, Pronto quando, Resultado e Riscos e limites. A lane é `backend`, `frontend`, `dados`, `infra`, `teste (unitário)`, `teste (integração)` ou `teste (unitário e integração)`, e o `/dh:build` roteia por ela. Task e bug usam o mesmo modelo, e o ticket de bug não tem seção de defeito: a reprodução entra no Fluxo e o teste de regressão verde entra no Pronto quando. Escreve `implementation-planner` (task) ou `debugger` (bug). Vive em `.harness/tasks/<id>/TASK.md`. Modelo: `templates/TASK.md`.

### Entra

- Lane, story em uma frase e Fluxo em passos observáveis “Quando X, então Y”.
- Regras copiadas literalmente do PRD, sem link nem paráfrase.
- Docs a atualizar (ou a linha “nenhum”) e Pronto quando: fluxo aconteceu, regras com evidência, testes verdes.
- Resultado com passou / falhou / não executado, riscos e limites.
- Bug: reprodução no Fluxo terminando em observado vs. esperado, e o teste de regressão verde no Pronto quando.

### Fica de fora

- Comportamento inventado quando há decisão aberta. Parar e reportar.
- Mais de seis rodadas de correção sem sucesso. Devolver ao Coordenador com evidência.
- Fechar bug sem reprodução. Fica inconclusivo com a lacuna declarada.
- Commit, push ou deploy sem autorização explícita.

<a id="adr"></a>

## 05 · ADR

*Decisão · o que foi decidido e por quê*

Uma decisão durável, cara de reverter, com contexto, opções, escolha, consequências e condição de revisão. Escreve `architect`; aprova o dono. Tem a mesma forma que a skill `architecture-decisions` produz. Fecha com status aceito e é revisto quando a condição de revisão ocorrer. Modelo: `templates/ADR.md`.

### Entra

- Escolha de banco, framework, contrato público, modelo de autenticação, fronteira entre componentes.
- Sempre a opção “manter como está”.
- Preferência declarada como preferência, não como requisito.
- Check que prova que funciona e sinal de que está falhando.

### Fica de fora

- Escolha barata e local. Fica no plano da task.
- Design completo da solução. Isso é RFC ou plano.
- ADR sem condição de revisão. Vira permanente por acidente.

<a id="rfc"></a>

## 06 · RFC

*Decisão · proposta antes de construir · opcional*

Propõe uma mudança técnica ampla e coleta objeções antes de construir. Aprovado, gera ADR para a decisão durável e tickets para o trabalho. Em desenvolvimento solo com agentes a função de coletar objeções quase não existe; um ADR com status proposto costuma bastar. Modelo: `templates/RFC.md`.

### Entra

- Mudança técnica sem PRD: refatoração ampla, migração de infra, troca de lib central.
- Impacto além do autor e caro de reverter.
- Plano de adoção em fatias, cada uma com prova.
- Discussão datada; objeção resolvida fica marcada, não apagada.

### Fica de fora

- Dor de usuário. Isso é PRD.
- Decisão pequena. Vai direto para ADR.
- RFC como pré-requisito de toda mudança. É opcional.

<a id="memoria"></a>

## 07 · Memória: MEMORY, EPOCHAL e RISKS

*Estado · só o Coordenador escreve*

Três arquivos do projeto consumidor, inicializados por `/dh:setup` a partir de `templates/`. Nenhum fecha. `MEMORY.md` guarda a execução vigente e é enxugado por `/dh:consolidate-memory`. `EPOCHAL.md` recebe a cópia integral de cada memória anterior. `RISKS.md` guarda incidentes graves e prevenção; incidentes resolvidos permanecem.

### Entra

- MEMORY: objetivo, escopo autorizado, decisões vigentes, bloqueios, evidências, próximo passo, histórico breve.
- EPOCHAL: lotes com ID, data e fuso; comentários fora do bloco original.
- RISKS: incidente com data, gravidade, arquivos, regra crítica, causa, estado, prevenção.

### Fica de fora

- Escrita por qualquer papel que não seja o Coordenador.
- EPOCHAL carregado sem necessidade concreta ou pedido explícito.
- Risco hipotético em RISKS. Só incidente conhecido entra.
- Consolidação que enxuga antes de conferir o lote arquivado.

<a id="jornada"></a>
<a id="fluxo-de-engenharia"></a>

## 08 · Jornada

Fluxo de engenharia com os comandos do kit. Nem toda tarefa passa por todas as etapas: um bug entra direto em `fix`; uma edição pequena entra direto em `build` com uma task.

1. **Discover** pedido ou dor vira PRD com problema, solução, regras e docs; o validador o revisa antes do dono.
2. **Understand** o scout mapeia a área afetada, sem exigir índice.
3. **Plan** o planejador fatia; o arquiteto entra se houver decisão cara de reverter e escreve o ADR. O Coordenador consulta MEMORY e, em área de risco, RISKS.
4. **Tickets** um por fatia, cada um com sua lane; toda regra observável é citada por um ticket de teste.
5. **Build** o implementador entrega a fatia com checks executados.
6. **Verify e review** QA e revisor avaliam o estado estabilizado. Até seis rodadas de correção; depois, replanejar.
7. **Revisão final** `/dh:review feature PRD-<n>` julga integração e aderência ao PRD; ao fechar, o Coordenador escreve o "Resumo executado" no PRD.
8. **Release e handoff** prontidão sem publicar; estado transportável para a próxima sessão.

### Diagrama do fluxo

```mermaid
flowchart TB
    ideia([Pedido ou dor]) --> discover["/dh:discover<br/>product-discovery"]
    discover --> prd[/PRD.md/]
    prd --> understand["/dh:understand<br/>repo-scout"]
    understand --> plan["/dh:plan<br/>implementation-planner<br/>+ architect se preciso"]
    plan --> decisao{Decisão cara<br/>de reverter?}
    decisao -->|sim| adr[/ADR.md/]
    decisao -->|não| tasks
    adr --> tasks[/TASK.md por fatia/]
    tasks --> build["/dh:build<br/>builder (lane backend / frontend)"]
    build --> verify["/dh:verify<br/>qa-verifier"]
    build --> review["/dh:review<br/>reviewer (modo code)"]
    verify --> ok{Aceite e revisão<br/>aprovados?}
    review --> ok
    ok -->|não, até 6 rodadas| build
    ok -->|sim, todos os tickets| final["/dh:review feature PRD-007<br/>FEATURE APROVADA / REPROVADA / BLOQUEADA"]
    final -->|aprovada| release["/dh:release<br/>release-manager"]
    final -->|reprovada| build
    release --> handoff["/dh:handoff<br/>Coordenador"]

    bug([Defeito reportado]) --> fix["/dh:fix<br/>debugger"]
    fix --> bugtask[/TASK.md tipo bug/]
    bugtask --> verify

    rfc[/RFC.md opcional/] -.->|aprovado| adr
    rfc -.->|aprovado| tasks

    memoria[(MEMORY.md)] <-.->|Coordenador| plan
    memoria <-.-> handoff
    risks[(RISKS.md)] -.->|área de risco| plan

    classDef doc fill:#fff4d6,stroke:#b8860b
    classDef mem fill:#e8eef7,stroke:#4a6fa5
    class prd,adr,tasks,bugtask,rfc doc
    class memoria,risks mem
```

<a id="tabela"></a>
<a id="resumo"></a>

## 09 · Tabela consolidada

| Template | Responde | Quem escreve | Abrir quando | Fechar quando |
|---|---|---|---|---|
| `PRD.md` | Por quê e o quê (produto) | Dono do produto, com `product-discovery` | Uma dor ou oportunidade ainda não tem escopo e aceite claros | Requisitos (regras) e aceite aprovados; status `entregue em <data>` só quando nenhuma regra ficou "Não honrada" sem decisão registrada do dono |
| `TASK.md` (ticket) | Como executar uma fatia | `implementation-planner`; executado pelo builder | O PRD foi aprovado | Checks passaram, revisão feita, resultado preenchido |
| `TASK.md` (bug) | O que falha e por quê | `debugger` | Um defeito foi reportado ou observado | Reprodução no Fluxo e teste de regressão verde no "Pronto quando", ou status inconclusivo com lacuna declarada |
| `ADR.md` | Qual decisão durável foi tomada e por quê | `architect`, aprovado pelo dono | Uma escolha cara de reverter precisa de registro | Status `aceito`; revisado quando a condição de revisão ocorrer |
| `RFC.md` (opcional) | Qual mudança técnica se propõe, antes de construir | Engenharia | Mudança ampla sem PRD, com impacto além do autor | Aprovado (gera ADR e tickets), rejeitado ou retirado |
| `MEMORY.md` | Estado vigente da execução | Só o Coordenador | Na inicialização do projeto (`setup`) | Nunca fecha; é enxugado por `consolidate-memory` |
| `EPOCHAL.md` | Histórico bruto das memórias anteriores | Só o Coordenador | No primeiro `consolidate-memory` | Nunca fecha; só recebe lotes |
| `RISKS.md` | Incidentes graves e prevenção | Só o Coordenador | Na inicialização do projeto | Nunca fecha; incidentes resolvidos permanecem |

<a id="pacotes"></a>
<a id="relação-entre-os-arquivos"></a>

## 10 · Pacotes compostos: como os arquivos se ligam

Um PRD gera vários tickets, um por requisito (ou mais, quando uma regra precisa de mais de um). ADR restringe tickets e tem origem em PRD, RFC ou incidente. O ticket entrega resultado e evidência ao Coordenador, que escreve em MEMORY; incidente grave vai para RISKS, e a prevenção de RISKS volta para os tickets. Linha cheia é derivação ou escrita; pontilhada é referência ou consulta.

### Diagrama de relação

```mermaid
flowchart LR
    subgraph produto[Produto e planejamento]
        PRD[PRD.md] -->|"1 → n (R)"| TASK[TASK.md<br/>ticket ou bug]
    end

    subgraph decisao[Decisão técnica]
        RFC[RFC.md<br/>opcional] -->|aprovado gera| ADR[ADR.md]
        RFC -.->|aprovado gera| TASK
        ADR -->|restringe| TASK
        PRD -.->|origem| ADR
    end

    subgraph memoria["Memória do projeto, só o Coordenador escreve"]
        MEMORY[MEMORY.md] -->|consolidate-memory<br/>cópia integral| EPOCHAL[EPOCHAL.md]
        RISKS[RISKS.md]
    end

    TASK -->|resultado e evidência| MEMORY
    TASK -.->|incidente grave| RISKS
    RISKS -.->|prevenção| TASK
    RISKS -.->|origem| ADR
    RISKS -.->|origem| RFC

    classDef doc fill:#fff4d6,stroke:#b8860b
    classDef mem fill:#e8eef7,stroke:#4a6fa5
    class PRD,TASK,ADR,RFC doc
    class MEMORY,EPOCHAL,RISKS mem
```

### Locais sugeridos no projeto consumidor

`.harness/project.yaml` (perfil do projeto, do `setup`) · `.harness/MEMORY.md` · `.harness/EPOCHAL.md` · `.harness/RISKS.md` · `.harness/prd/PRD-001.md` · `.harness/adr/ADR-001.md` · `.harness/rfc/RFC-001.md` (opcional) · `.harness/tasks/T-001/TASK.md` · `.harness/tasks/BUG-001/TASK.md`

<a id="aberto"></a>

## 11 · Mapeado vs. em aberto

### Mapeado

- Oito modelos em `templates/` (os sete deste guia e o `REVIEW.md`), numa pasta só e todos em pt-BR.
- `.harness/tasks/<id>/` e os três registros de memória definidos pelo plano do produto.
- Formato de resultado da task igual ao formato de resposta das skills.

### Em aberto

- Diretórios `prd/`, `adr/` e `rfc/` são convenção sugerida, não decisão do plano, e podem mudar no perfil do projeto.
- Manter ou descartar o RFC como template de primeira linha.
- Modelo separado de “plano”, “evidência”, “revisão” e “handoff”: a fatia usa `TASK.md`; evidência fica em `.harness/tasks/<id>/evidence/`; handoff é o comando `/dh:handoff`. Perfis de stack existem em `profiles/`.

