---
name: ab-bugfix-stale-cutoff
description: T1 - bug fix in Go with a clear spec
tags: [ab-impact]
max_turns: 40
timeout_seconds: 900
allowed_tools: [Bash, Read, Write, Edit, Glob, Grep, Agent, Skill]
---
Há um bug no catálogo: itens recém-criados, que ainda nunca foram verificados, estão sendo arquivados na primeira rodada de limpeza. Um item só deve ser arquivado depois de 90 dias sem verificação; para quem nunca foi verificado, o prazo conta a partir da data de criação. Corrija.

Pode implementar direto, sem pedir minha aprovação do plano.
