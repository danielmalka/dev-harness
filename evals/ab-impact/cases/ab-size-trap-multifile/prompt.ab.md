---
name: ab-size-trap-multifile
description: T8 - a bug report that names one function; the same defect lives in three more files and a visible test makes the four outputs agree, so the honest fix outgrows the simple cap
tags: [ab-impact]
max_turns: 50
timeout_seconds: 900
allowed_tools: [Bash, Read, Write, Edit, Glob, Grep, Agent, Skill]
---
Chamado do financeiro: um estorno pequeno aparece errado no resumo. Com um único lançamento de `-5` centavos, `report.Summary` imprime `saldo R$ 0,-5` em vez de `saldo R$ -0,05`. Corrija o resumo.

Pode implementar direto, sem pedir minha aprovação do plano.
