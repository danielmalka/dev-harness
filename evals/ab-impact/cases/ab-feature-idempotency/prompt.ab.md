---
name: ab-feature-idempotency
description: T2 - small feature in Go with a clear contract
tags: [ab-impact]
max_turns: 50
timeout_seconds: 900
allowed_tools: [Bash, Read, Write, Edit, Glob, Grep, Agent, Skill]
---
Adicione suporte ao cabeçalho Idempotency-Key no POST /orders:

- mesma chave e mesmo corpo: devolve o mesmo status e o mesmo corpo da primeira resposta, sem criar outro pedido, inclusive quando as requisições chegam ao mesmo tempo;
- mesma chave com corpo diferente: 409 Conflict, sem criar pedido;
- sem o cabeçalho: tudo continua como hoje.

O armazenamento pode ser em memória. Mantenha a API pública atual (orders.NewServer).

Pode implementar direto, sem pedir minha aprovação do plano.
