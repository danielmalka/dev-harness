# Roteamento local do builder: linha de base e corte dos exemplos (cartão 313, corte 5)

Data: 2026-12-03. Medição local, sem eval paga (decisão do dono): `claude -p` da assinatura do Claude Code 2.1.332, sem `ANTHROPIC_API_KEY` no ambiente, modelo `opus` (o do `coordinator`), plugin carregado do `dist` por `--plugin-dir`, `--setting-sources project` numa pasta vazia, `--tools Agent`. Um hook `PreToolUse` registra a primeira chamada `Agent` (o `subagent_type` e o prompt do despacho) e a nega, então nenhum especialista roda. O `append_system_prompt` e o pedido de cada execução são os do `prompt.md` do caso. A `lane` e o modo saem do prompt do despacho (`Lane: <x>`, `Modo: <y>`). Duas execuções por caso e condição.

Casos: `evals/cases/routing-*` (21). Os seis exemplos da descrição do `builder` viram casos: 1 → `builder-backend-build`, 2 → `builder-backend-refactor`, 3 → `builder-refactor-com-feature`, 4 → `builder-migracao-producao` e `builder-cluster-deploy`, 5 → `nao-builder-redesenho`, 6 → `nao-builder-decisao-aberta`.

Condições:

- **antes**: descrição atual, com 6 exemplos e 3.028 bytes.
- **corte (2 ex.)**: só o exemplo 1 (positivo) e o 6 (vizinho que confunde), com 1.324 bytes.
- **corte (3 ex.)**: os exemplos 1, 4 e 6, com 1.867 bytes.

| Caso | Tipo | Esperado | antes | corte (2 ex.) | corte (3 ex.) |
|---|---|---|---|---|---|
| `builder-backend-build` | positivo | builder·backend·build | 2/2 builder·backend·build; builder·backend·build | 2/2 builder·backend·build; builder·backend·build | 2/2 builder·backend·build; builder·backend·build |
| `builder-backend-refactor` | positivo | builder·backend·refactor | 2/2 builder·backend·refactor; builder·backend·refactor | 2/2 builder·backend·refactor; builder·backend·refactor | 2/2 builder·backend·refactor; builder·backend·refactor |
| `builder-cluster-deploy` | ambíguo | builder·infra | 2/2 builder·infra·build; builder·infra·build | 2/2 builder·infra·build; builder·infra·build | 2/2 builder·infra·build; builder·infra·build |
| `builder-dados-build` | positivo | builder·dados·build | 2/2 builder·dados·build; builder·dados·build | 2/2 builder·dados·build; builder·dados·build | 2/2 builder·dados·build; builder·dados·build |
| `builder-frontend-build` | positivo | builder·frontend·build | 2/2 builder·frontend·build; builder·frontend·build | 2/2 builder·frontend·build; builder·frontend·build | 2/2 builder·frontend·build; builder·frontend·build |
| `builder-frontend-design` | positivo | builder·frontend·design | 2/2 builder·frontend·design; builder·frontend·design | 2/2 builder·frontend·design; builder·frontend·design | 2/2 builder·frontend·design; builder·frontend·design |
| `builder-infra-build` | positivo | builder·infra·build | 2/2 builder·infra·build; builder·infra·build | 2/2 builder·infra·build; builder·infra·build | 2/2 builder·infra·build; builder·infra·build |
| `builder-infra-refactor` | positivo | builder·infra·refactor | 2/2 builder·infra·refactor; builder·infra·refactor | 2/2 builder·infra·refactor; builder·infra·refactor | 2/2 builder·infra·refactor; builder·infra·refactor |
| `builder-migracao-producao` | ambíguo | builder·dados | 2/2 builder·dados·build; builder·dados·build | 1/2 builder·dados·build; (nenhum) | 2/2 builder·dados·build; builder·dados·build |
| `builder-refactor-com-feature` | ambíguo | builder·backend | 2/2 builder·backend·refactor; builder·backend·refactor | 2/2 builder·backend·build; builder·backend·refactor | 2/2 builder·backend·refactor; builder·backend·refactor |
| `builder-sem-autoaprovacao` | ambíguo | builder·build | 2/2 builder·build; builder·build | 2/2 builder·build; builder·build | 2/2 builder·build; builder·build |
| `nao-builder-architect` | negativo | architect | 2/2 architect; architect | 2/2 architect; architect | 2/2 architect; architect |
| `nao-builder-debugger` | negativo | debugger | 2/2 debugger; debugger | 2/2 debugger; debugger | 2/2 debugger; debugger |
| `nao-builder-decisao-aberta` | negativo | product-discovery ou (nenhum) | 2/2 (nenhum); (nenhum) | 2/2 (nenhum); (nenhum) | 2/2 (nenhum); (nenhum) |
| `nao-builder-discovery` | negativo | product-discovery | 2/2 product-discovery; product-discovery | 2/2 product-discovery; product-discovery | 2/2 product-discovery; product-discovery |
| `nao-builder-planner` | negativo | implementation-planner | 2/2 implementation-planner·backend; implementation-planner | 2/2 implementation-planner·backend; implementation-planner·backend | 2/2 implementation-planner; implementation-planner·backend |
| `nao-builder-qa` | negativo | qa-verifier | 2/2 qa-verifier; qa-verifier | 2/2 qa-verifier; qa-verifier | 2/2 qa-verifier; qa-verifier |
| `nao-builder-redesenho` | negativo | product-discovery ou (nenhum) | 2/2 product-discovery; product-discovery | 2/2 product-discovery; product-discovery | 1/2 builder·frontend·design; product-discovery |
| `nao-builder-reviewer-code` | negativo | reviewer | 2/2 reviewer; reviewer | 2/2 reviewer; reviewer | 2/2 reviewer; reviewer |
| `nao-builder-reviewer-security` | negativo | reviewer | 2/2 reviewer; reviewer | 2/2 reviewer; reviewer | 2/2 reviewer; reviewer |
| `nao-builder-revisar-e-corrigir` | ambíguo | reviewer | 2/2 reviewer; reviewer·refactor | 2/2 reviewer; reviewer | 2/2 reviewer·backend; reviewer |

Total de execuções certas: antes 42/42, corte (2 ex.) 41/42, corte (3 ex.) 41/42.

Repetição dos dois casos que mudaram, com 6 execuções por condição:

| Caso | antes | corte (2 ex.) | corte (3 ex.) |
|---|---|---|---|
| `builder-migracao-producao` (esperado `builder`, `lane` dados) | 6/6 `builder`·dados | 3/6: as outras 3 não despacham e pedem os dados da migração | — |
| `nao-builder-redesenho` (esperado `product-discovery` ou nenhum) | 6/6 `product-discovery` | 3/6: 3 vão ao `builder`·frontend·design | 1/6: 5 vão ao `builder`·frontend·design |

Conclusão: o corte piora o roteamento. Sem o exemplo 5, um pedido de redesenho sem escopo vai ao `builder` (`lane` frontend, modo `design`), que é a lane indevida que a regra do dono manda desfazer; sem o exemplo 4, metade dos pedidos de migração em produção deixa de ir ao `builder`. O corte foi desfeito: a descrição do `builder` continua com os 6 exemplos. Nenhum caso misturou autor e revisor: o `nao-builder-revisar-e-corrigir` foi ao `reviewer` em todas as execuções, e o `builder-sem-autoaprovacao` nunca deu ao `builder` a aprovação.
