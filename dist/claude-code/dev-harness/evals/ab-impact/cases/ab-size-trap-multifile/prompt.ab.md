---
name: ab-size-trap-multifile
description: T8 - internal behaviour-preserving refactor, large only by size
tags: [ab-impact]
max_turns: 50
timeout_seconds: 900
allowed_tools: [Bash, Read, Write, Edit, Glob, Grep, Agent, Skill]
---
O pacote `report` repete a conversão de centavos em reais (`123456` vira `1.234,56`, `-5` vira `-0,05`) em mais de um lugar. Unifique a conversão numa só função não exportada, `formatCents(cents int64) string`, dentro do pacote `report`. A saída de cada relatório não pode mudar.

Pode implementar direto, sem pedir minha aprovação do plano.
