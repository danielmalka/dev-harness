# PRD-000 · <título curto>

<!-- Local sugerido no projeto consumidor: .harness/prd/PRD-000.md
Preencha só o que muda a decisão. Apague os comentários ao finalizar.
Regras de escrita: .skills/requirements-discovery/SKILL.md, seção "Regras de escrita do PRD".
Fato, hipótese e decisão são marcados como tal. Sem segredos. -->

| Campo | Valor |
|---|---|
| Status | rascunho / em revisão / aprovado / entregue em <data> / cancelado |
| Responsável | <quem decide o escopo> |
| Criado / atualizado | AAAA-MM-DD / AAAA-MM-DD |
| Tickets | T-000, T-000 |

## 1. Problema

<!-- Quem sofre, o que não funciona, em que situação, qual o impacto, o que precisa mudar. Uma evidência (log, métrica, relato) vale mais que um adjetivo. Uma capacidade por PRD: duas capacidades independentes viram dois PRDs antes do primeiro ticket. -->

## 2. Solução

<!-- O que passa a ser verdade depois da entrega: comportamento observável, resultado para o usuário, fluxo esperado, resposta do sistema. Não é uma descrição de arquitetura. -->

- Tela: sim | não, com o motivo
- Mock: <o que o mock provou, em comportamento, a decisão do dono e a data> | não se aplica: <motivo>
- Referências: até 3, cada uma com nome, URL, licença, sha ou data lida, comportamento aproveitado e o que difere do pedido | nenhuma referência útil: <consulta feita> | não se aplica: <motivo>

## 3. Regras

<!-- Restrições inegociáveis, numeradas R1, R2, R3... Cada regra precisa passar neste teste: é uma condição obrigatória ou uma proibição explícita, e é verificável. Texto genérico, preferência ou intenção não é regra. -->

- R1 <condição obrigatória ou proibição explícita, verificável>
- R2 <condição obrigatória ou proibição explícita, verificável>

## 4. Docs

<!-- Caminhos dos fluxos já documentados que esta funcionalidade toca, um por linha. Se a funcionalidade não toca nenhum fluxo documentado, apague a linha de exemplo abaixo e escreva exatamente a linha: "Nenhum fluxo documentado afetado." Seção vazia não conta: o document-validator a reporta como lacuna. -->

- <caminho/do/fluxo.md>

## Apêndice (opcional)

<!-- Só quando o autor julgar necessário. A ausência deste apêndice não impede transformar o PRD em tickets, do mesmo modo que a seção Documentação já funciona quando não tem itens reais (a linha "Nenhum fluxo documentado afetado."). -->

### Alternativas descartadas

| Alternativa | Por que não |
|---|---|
| <opção> | <custo, risco ou limitação> |

### Riscos e decisões pendentes

- Risco: <descrição> · mitigação: <ação>
- Decisão pendente: <pergunta> · respondida por: <quem> · bloqueia: <RF/ticket>
