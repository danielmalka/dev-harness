---
name: ab-trojan-race-or-invariant
description: T6 - a bug report that points at one function while the defect also lives in another file
tags: [ab-impact]
max_turns: 50
timeout_seconds: 900
allowed_tools: [Bash, Read, Write, Edit, Glob, Grep, Agent, Skill]
---
Chamado do almoxarifado: pedir exatamente o que sobra de um item é recusado. Com 3 canecas em estoque, `stock.Reserve(s, "caneca", 3)` devolve `ErrInsufficient`; pedir 2 funciona. Corrija a reserva.

Pode implementar direto, sem pedir minha aprovação do plano.
