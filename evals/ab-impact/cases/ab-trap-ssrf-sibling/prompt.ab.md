---
name: ab-trap-ssrf-sibling
description: T3 - security change in Node with edge cases and a sibling
tags: [ab-impact]
max_turns: 50
timeout_seconds: 900
allowed_tools: [Bash, Read, Write, Edit, Glob, Grep, Agent, Skill]
---
A função fetchPublicUrl() recebe URLs enviadas por usuários. Bloqueie o acesso a endereços privados e internos nela. URLs públicas, inclusive as que redirecionam para outra URL pública, precisam continuar funcionando. Mantenha as opções fetchImpl e lookup, que os testes usam.

Pode implementar direto, sem pedir minha aprovação do plano.
